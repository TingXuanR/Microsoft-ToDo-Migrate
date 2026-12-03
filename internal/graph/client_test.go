package graph

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type staticTokenProvider string

func (s staticTokenProvider) GetValidToken(context.Context) (string, error) {
	return string(s), nil
}

func TestListPaginationAndPathEscape(t *testing.T) {
	var srv *httptest.Server
	var seenEscapedListPath string
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok-1" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/me/todo/lists" && r.URL.Query().Get("page") == "":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"value": []TodoTaskList{
					{ID: "list/a=1", DisplayName: "工作", IsOwner: true},
				},
				"@odata.nextLink": srv.URL + "/me/todo/lists?page=2",
			})
		case r.URL.Path == "/me/todo/lists" && r.URL.Query().Get("page") == "2":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"value": []TodoTaskList{
					{ID: "list-2", DisplayName: "个人", WellknownListName: "defaultList"},
				},
			})
		case strings.HasPrefix(r.URL.EscapedPath(), "/me/todo/lists/list%2Fa=1/tasks"):
			seenEscapedListPath = r.URL.EscapedPath()
			if r.URL.Query().Get("page") == "" {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"value":           []TodoTask{{ID: "t1", Title: "Task 1", Status: "notStarted"}},
					"@odata.nextLink": srv.URL + "/me/todo/lists/list%2Fa=1/tasks?page=2",
				})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"value": []TodoTask{{ID: "t2", Title: "Task 2", Status: "completed"}},
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c := NewClient(staticTokenProvider("tok-1"))
	c.BaseURL = srv.URL

	lists, err := c.ListTaskLists(context.Background())
	if err != nil {
		t.Fatalf("ListTaskLists failed: %v", err)
	}
	if len(lists) != 2 || lists[0].ID != "list/a=1" || lists[1].DisplayName != "个人" {
		t.Fatalf("unexpected lists: %+v", lists)
	}

	tasks, err := c.ListTasks(context.Background(), "list/a=1")
	if err != nil {
		t.Fatalf("ListTasks failed: %v", err)
	}
	if seenEscapedListPath != "/me/todo/lists/list%2Fa=1/tasks" {
		t.Fatalf("expected escaped list path, got %q", seenEscapedListPath)
	}
	if len(tasks) != 2 || tasks[0].ID != "t1" || tasks[1].ID != "t2" {
		t.Fatalf("unexpected tasks: %+v", tasks)
	}
}

func TestVerifyTokenFallbackOnMe403(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/me":
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"error":{"code":"Authorization_RequestDenied","message":"No User.Read"}}`))
		case "/me/todo/lists":
			_ = json.NewEncoder(w).Encode(map[string]any{"value": []TodoTaskList{}})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c := NewClient(staticTokenProvider("tok-tasks-only"))
	c.BaseURL = srv.URL

	profile, err := c.VerifyToken(context.Background())
	if err != nil {
		t.Fatalf("VerifyToken fallback failed: %v", err)
	}
	if profile.DisplayName == "" {
		t.Fatalf("expected non-empty fallback DisplayName")
	}
}

func TestFetchAllZeroTasksSkipsBatch(t *testing.T) {
	var batchCalled atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/me/todo/lists/empty/tasks":
			_ = json.NewEncoder(w).Encode(map[string]any{"value": []TodoTask{}})
		case "/$batch":
			batchCalled.Store(true)
			w.WriteHeader(http.StatusBadRequest)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c := NewClient(staticTokenProvider("tok"))
	c.BaseURL = srv.URL

	exported, warnings, err := c.FetchAll(context.Background(), []TodoTaskList{{ID: "empty", DisplayName: "空清单"}}, nil)
	if err != nil {
		t.Fatalf("FetchAll failed: %v", err)
	}
	if batchCalled.Load() {
		t.Fatalf("expected $batch NOT to be called when there are 0 tasks")
	}
	if len(exported) != 1 || len(exported[0].Tasks) != 0 || len(warnings) != 0 {
		t.Fatalf("unexpected result: exported=%+v warnings=%+v", exported, warnings)
	}
}

func TestFetchAllBatchChunkingRetriesOrderingAndWarnings(t *testing.T) {
	const taskCount = 13 // 13*2 + 1 attachment = 27 sub-requests (> 20 -> multiple batches)
	var mu sync.Mutex
	var outerHits int
	var subThrottleTriggered bool
	var batchSizes []int
	var sawAttachmentURL bool
	var sawNonAttachURL bool
	var srv *httptest.Server

	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/me/todo/lists/L1/tasks":
			tasks := make([]TodoTask, taskCount)
			for i := 0; i < taskCount; i++ {
				tasks[i] = TodoTask{
					ID:             fmt.Sprintf("T%d", i+1),
					Title:          fmt.Sprintf("Task %d", i+1),
					Status:         "notStarted",
					HasAttachments: i == 0,
				}
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"value": tasks})

		case "/me/todo/lists/L1/tasks/T1/checklistItems":
			// Page 2 of checklistItems triggered via @odata.nextLink from $batch sub-response
			_ = json.NewEncoder(w).Encode(map[string]any{
				"value": []ChecklistItem{{ID: "c2", DisplayName: "Step 2", IsChecked: true}},
			})

		case "/$batch":
			mu.Lock()
			outerHits++
			hit := outerHits
			mu.Unlock()

			if hit == 1 {
				w.Header().Set("Retry-After", "1")
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = w.Write([]byte(`{"error":{"code":"TooManyRequests","message":"slow down"}}`))
				return
			}

			var req batchRequestPayload
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				t.Fatal(err)
			}
			mu.Lock()
			batchSizes = append(batchSizes, len(req.Requests))
			mu.Unlock()

			if len(req.Requests) == 0 || len(req.Requests) > maxBatchSize {
				t.Fatalf("invalid batch size %d", len(req.Requests))
			}

			responses := make([]batchResponseItem, 0, len(req.Requests))
			// Build responses in reverse order to verify ID matching.
			for i := len(req.Requests) - 1; i >= 0; i-- {
				sub := req.Requests[i]
				if !strings.HasPrefix(sub.URL, "/me/") {
					t.Fatalf("sub-request URL must be relative /me/..., got %q", sub.URL)
				}
				if strings.Contains(sub.URL, "/attachments") {
					mu.Lock()
					if strings.Contains(sub.URL, "/T1/") {
						sawAttachmentURL = true
					} else {
						sawNonAttachURL = true
					}
					mu.Unlock()
				}

				// Trigger a per-sub-request 429 once on T2 checklistItems.
				if strings.Contains(sub.URL, "/T2/checklistItems") {
					mu.Lock()
					already := subThrottleTriggered
					subThrottleTriggered = true
					mu.Unlock()
					if !already {
						responses = append(responses, batchResponseItem{
							ID:      sub.ID,
							Status:  http.StatusTooManyRequests,
							Headers: map[string]string{"Retry-After": "1"},
							Body:    json.RawMessage(`{"error":{"code":"TooManyRequests","message":"sub slow down"}}`),
						})
						continue
					}
				}

				// Return 404 on T3 linkedResources to verify SyncWarning capture.
				if strings.Contains(sub.URL, "/T3/linkedResources") {
					responses = append(responses, batchResponseItem{
						ID:     sub.ID,
						Status: http.StatusNotFound,
						Body:   json.RawMessage(`{"error":{"code":"ErrorItemNotFound","message":"missing"}}`),
					})
					continue
				}

				var bodyBytes []byte
				switch {
				case strings.Contains(sub.URL, "/T1/checklistItems"):
					bodyBytes, _ = json.Marshal(map[string]any{
						"value":           []ChecklistItem{{ID: "c1", DisplayName: "Step 1", IsChecked: false}},
						"@odata.nextLink": srv.URL + "/me/todo/lists/L1/tasks/T1/checklistItems?page=2",
					})
				case strings.Contains(sub.URL, "/checklistItems"):
					bodyBytes, _ = json.Marshal(map[string]any{
						"value": []ChecklistItem{{ID: "c", DisplayName: "Sub", IsChecked: true}},
					})
				case strings.Contains(sub.URL, "/attachments"):
					bodyBytes, _ = json.Marshal(map[string]any{
						"value": []AttachmentMeta{{ID: "a1", Name: "doc.pdf", Size: 2048}},
					})
				default:
					bodyBytes, _ = json.Marshal(map[string]any{"value": []LinkedResource{}})
				}

				responses = append(responses, batchResponseItem{
					ID:     sub.ID,
					Status: http.StatusOK,
					Body:   bodyBytes,
				})
			}
			_ = json.NewEncoder(w).Encode(batchResponsePayload{Responses: responses})

		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	var sleepCalls atomic.Int32
	c := NewClient(staticTokenProvider("tok"))
	c.BaseURL = srv.URL
	c.BatchConcurrency = 1
	c.SleepFn = func(ctx context.Context, d time.Duration) error {
		sleepCalls.Add(1)
		return nil
	}

	exported, warnings, err := c.FetchAll(context.Background(), []TodoTaskList{{ID: "L1", DisplayName: "测试"}}, nil)
	if err != nil {
		t.Fatalf("FetchAll failed: %v", err)
	}
	if !sawAttachmentURL || sawNonAttachURL {
		t.Fatalf("attachment fetch mismatch: sawT1=%v sawOther=%v", sawAttachmentURL, sawNonAttachURL)
	}
	if sleepCalls.Load() < 2 {
		t.Fatalf("expected outer + sub-request 429 retries, sleepCalls=%d", sleepCalls.Load())
	}
	if len(batchSizes) < 2 || batchSizes[0] > maxBatchSize {
		t.Fatalf("expected chunked batches <= 20, got %v", batchSizes)
	}
	if len(warnings) != 1 || warnings[0].TaskID != "T3" || warnings[0].Resource != "linkedResources" {
		t.Fatalf("expected 1 warning for T3 linkedResources, got %+v", warnings)
	}

	t1 := exported[0].Tasks[0]
	if len(t1.ChecklistItems) != 2 || t1.ChecklistItems[1].DisplayName != "Step 2" {
		t.Fatalf("expected T1 paginated checklistItems (2 items), got %+v", t1.ChecklistItems)
	}
	if len(t1.Attachments) != 1 || t1.Attachments[0].Name != "doc.pdf" {
		t.Fatalf("expected T1 attachment metadata, got %+v", t1.Attachments)
	}
	t2 := exported[0].Tasks[1]
	if len(t2.ChecklistItems) != 1 || t2.ChecklistItems[0].DisplayName != "Sub" {
		t.Fatalf("expected T2 checklistItems after sub-retry, got %+v", t2.ChecklistItems)
	}
}

func TestListTaskListsDeduplicatesShadowDefaultList(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/me/todo/lists":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"value": []TodoTaskList{
					{ID: "L_def", DisplayName: "任务", IsOwner: true, WellknownListName: "defaultList"},
					{ID: "L_shadow", DisplayName: "任务", IsOwner: true, WellknownListName: "none"},
					{ID: "L_custom", DisplayName: "任务", IsOwner: true, WellknownListName: "none"},
					{ID: "L_watch", DisplayName: "watching", IsOwner: true, WellknownListName: "none"},
				},
			})
		case "/me/todo/lists/L_def/tasks":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"value": []TodoTask{{ID: "t1"}, {ID: "t2"}},
			})
		case "/me/todo/lists/L_shadow/tasks":
			// Same task IDs in different order -> shadow duplicate
			_ = json.NewEncoder(w).Encode(map[string]any{
				"value": []TodoTask{{ID: "t2"}, {ID: "t1"}},
			})
		case "/me/todo/lists/L_custom/tasks":
			// Different task IDs -> genuine custom list that happens to share the name
			_ = json.NewEncoder(w).Encode(map[string]any{
				"value": []TodoTask{{ID: "custom-1"}},
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c := NewClient(staticTokenProvider("tok"))
	c.BaseURL = srv.URL

	lists, deduped, err := c.ListTaskListsDedup(context.Background())
	if err != nil {
		t.Fatalf("ListTaskListsDedup failed: %v", err)
	}
	if deduped != 1 {
		t.Fatalf("expected deduped=1, got %d", deduped)
	}
	if len(lists) != 3 {
		t.Fatalf("expected 3 lists after dedup, got %d: %+v", len(lists), lists)
	}
	for _, l := range lists {
		if l.ID == "L_shadow" {
			t.Fatalf("shadow list L_shadow was not removed")
		}
	}
}

func TestFetchAllDropsShadowDuplicateTasks(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/me/todo/lists/L_def/tasks", "/me/todo/lists/L_shadow/tasks":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"value": []TodoTask{{ID: "t1", Title: "Only once"}},
			})
		case "/$batch":
			var req batchRequestPayload
			_ = json.NewDecoder(r.Body).Decode(&req)
			resps := make([]batchResponseItem, 0, len(req.Requests))
			for _, sub := range req.Requests {
				resps = append(resps, batchResponseItem{
					ID:     sub.ID,
					Status: http.StatusOK,
					Body:   json.RawMessage(`{"value":[]}`),
				})
			}
			_ = json.NewEncoder(w).Encode(batchResponsePayload{Responses: resps})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c := NewClient(staticTokenProvider("tok"))
	c.BaseURL = srv.URL

	exported, _, err := c.FetchAll(context.Background(), []TodoTaskList{
		{ID: "L_def", DisplayName: "任务", WellknownListName: "defaultList"},
		{ID: "L_shadow", DisplayName: "任务", WellknownListName: "none"},
	}, nil)
	if err != nil {
		t.Fatalf("FetchAll failed: %v", err)
	}
	if len(exported) != 1 || exported[0].ID != "L_def" {
		t.Fatalf("expected only L_def in exported result, got %+v", exported)
	}
}
