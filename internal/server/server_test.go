package server

import (
	"archive/zip"
	"bufio"
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"todo-migrate/internal/auth"
	"todo-migrate/internal/export"
	"todo-migrate/internal/graph"
)

func newTestServerEnv(t *testing.T) (*httptest.Server, *httptest.Server) {
	t.Helper()

	mockGraph := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer secret-graph-token" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":{"code":"InvalidAuthenticationToken","message":"bad token"}}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/me":
			_ = json.NewEncoder(w).Encode(graph.UserProfile{
				ID:          "u-1",
				DisplayName: "测试账号",
				Mail:        "tester@example.com",
			})
		case "/me/todo/lists":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"value": []graph.TodoTaskList{
					{ID: "l1", DisplayName: "工作", IsOwner: true},
					{ID: "l2", DisplayName: "生活", IsOwner: true, WellknownListName: "defaultList"},
					{ID: "l2_shadow", DisplayName: "生活", IsOwner: true, WellknownListName: "none"},
				},
			})
		case "/me/todo/lists/l1/tasks":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"value": []graph.TodoTask{
					{
						ID:              "t1",
						Title:           "未完成工作",
						Status:          "notStarted",
						Importance:      "high",
						CreatedDateTime: "2026-12-01T08:00:00Z",
						DueDateTime:     &graph.DateTimeTimeZone{DateTime: "2026-12-05T16:00:00.0000000", TimeZone: "UTC"},
					},
					{ID: "t2", Title: "已完成工作", Status: "completed", Importance: "normal"},
				},
			})
		case "/me/todo/lists/l2/tasks", "/me/todo/lists/l2_shadow/tasks":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"value": []graph.TodoTask{
					{ID: "t3", Title: "买牛奶", Status: "notStarted"},
				},
			})
		case "/$batch":
			var req struct {
				Requests []struct {
					ID  string `json:"id"`
					URL string `json:"url"`
				} `json:"requests"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			resps := make([]map[string]any, 0, len(req.Requests))
			for _, sub := range req.Requests {
				var val any = []any{}
				if strings.Contains(sub.URL, "/t1/checklistItems") {
					val = []graph.ChecklistItem{{ID: "c1", DisplayName: "子任务A", IsChecked: true}}
				}
				resps = append(resps, map[string]any{
					"id":     sub.ID,
					"status": 200,
					"body":   map[string]any{"value": val},
				})
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"responses": resps})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(mockGraph.Close)

	store := auth.NewStore("")
	gc := graph.NewClient(store)
	gc.BaseURL = mockGraph.URL

	srv := New(store, gc)
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)

	return ts, mockGraph
}

func TestEmbeddedGuideImageServed(t *testing.T) {
	ts, _ := newTestServerEnv(t)

	resp, err := http.Get(ts.URL + "/guide.webp")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /guide.webp status = %d", resp.StatusCode)
	}
	if !strings.Contains(resp.Header.Get("Content-Type"), "image/webp") {
		t.Fatalf("unexpected Content-Type: %q", resp.Header.Get("Content-Type"))
	}
	if len(body) < 12 || string(body[:4]) != "RIFF" || string(body[8:12]) != "WEBP" {
		t.Fatalf("invalid WebP magic header")
	}
}

func TestLoopbackCSRFGuard(t *testing.T) {
	ts, _ := newTestServerEnv(t)

	// Cross-origin POST must be rejected with 403.
	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/auth/logout", nil)
	req.Header.Set("Origin", "https://evil.example")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for evil Origin, got %d", resp.StatusCode)
	}

	// Non-loopback Host must be rejected with 403.
	req2, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/auth/status", nil)
	req2.Host = "evil.example:8765"
	resp2, err := http.DefaultClient.Do(req2)
	if err != nil {
		t.Fatal(err)
	}
	resp2.Body.Close()
	if resp2.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for non-loopback Host, got %d", resp2.StatusCode)
	}

	// Same-port loopback Origin must pass.
	req3, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/auth/logout", nil)
	req3.Header.Set("Origin", ts.URL)
	resp3, err := http.DefaultClient.Do(req3)
	if err != nil {
		t.Fatal(err)
	}
	resp3.Body.Close()
	if resp3.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 for loopback Origin, got %d", resp3.StatusCode)
	}
}

func TestEndToEndTokenSyncSSEAndExports(t *testing.T) {
	ts, _ := newTestServerEnv(t)

	// 1. Authenticate via manual token
	tokBody := `{"token":"Bearer secret-graph-token","remember":false}`
	resp, err := http.Post(ts.URL+"/api/auth/token", "application/json", strings.NewReader(tokBody))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/auth/token status = %d", resp.StatusCode)
	}

	// 2. Verify /api/auth/status never leaks raw token
	stResp, err := http.Get(ts.URL + "/api/auth/status")
	if err != nil {
		t.Fatal(err)
	}
	stBytes, _ := io.ReadAll(stResp.Body)
	stResp.Body.Close()
	if strings.Contains(string(stBytes), "secret-graph-token") {
		t.Fatalf("auth status leaked raw token: %s", string(stBytes))
	}
	if !strings.Contains(string(stBytes), `"authenticated":true`) {
		t.Fatalf("expected authenticated:true, got %s", string(stBytes))
	}
	var stPayload struct {
		Timezone string `json:"timezone"`
	}
	if err := json.Unmarshal(stBytes, &stPayload); err != nil || stPayload.Timezone == "" {
		t.Fatalf("expected non-empty timezone in /api/auth/status, got %s", string(stBytes))
	}

	// 3. Get lists (verifying shadow duplicate removal)
	listsResp, err := http.Get(ts.URL + "/api/lists")
	if err != nil {
		t.Fatal(err)
	}
	var listsPayload struct {
		Lists             []graph.TodoTaskList `json:"lists"`
		DeduplicatedCount int                  `json:"deduplicatedCount"`
	}
	_ = json.NewDecoder(listsResp.Body).Decode(&listsPayload)
	listsResp.Body.Close()
	if listsResp.StatusCode != http.StatusOK || len(listsPayload.Lists) != 2 || listsPayload.DeduplicatedCount != 1 {
		t.Fatalf("unexpected /api/lists payload: status=%d %+v", listsResp.StatusCode, listsPayload)
	}

	// 4. Start sync
	syncResp, err := http.Post(ts.URL+"/api/sync", "application/json", strings.NewReader(`{"listIds":["l1","l2"]}`))
	if err != nil {
		t.Fatal(err)
	}
	syncResp.Body.Close()
	if syncResp.StatusCode != http.StatusAccepted {
		t.Fatalf("POST /api/sync status = %d", syncResp.StatusCode)
	}

	// Wait for sync to finish via /api/sync/status
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		sr, err := http.Get(ts.URL + "/api/sync/status")
		if err != nil {
			t.Fatal(err)
		}
		var st SyncStatus
		_ = json.NewDecoder(sr.Body).Decode(&st)
		sr.Body.Close()
		if st.State == "done" {
			break
		}
		if st.State == "error" {
			t.Fatalf("sync failed: %s", st.Error)
		}
		time.Sleep(20 * time.Millisecond)
	}

	// 5. Verify SSE immediately sends current done state upon connecting
	sseResp, err := http.Get(ts.URL + "/api/sync/events")
	if err != nil {
		t.Fatal(err)
	}
	reader := bufio.NewReader(sseResp.Body)
	var sseChunk strings.Builder
	for i := 0; i < 3; i++ {
		line, err := reader.ReadString('\n')
		if err != nil {
			break
		}
		sseChunk.WriteString(line)
		if line == "\n" {
			break
		}
	}
	sseResp.Body.Close()
	if !strings.Contains(sseChunk.String(), `"state":"done"`) {
		t.Fatalf("expected SSE initial done state, got %q", sseChunk.String())
	}

	// 6. Verify /api/snapshot
	snapResp, err := http.Get(ts.URL + "/api/snapshot")
	if err != nil {
		t.Fatal(err)
	}
	var snapPayload struct {
		Synced bool                `json:"synced"`
		Bundle export.ExportBundle `json:"bundle"`
	}
	_ = json.NewDecoder(snapResp.Body).Decode(&snapPayload)
	snapResp.Body.Close()
	if !snapPayload.Synced || snapPayload.Bundle.Summary.TaskCount != 3 {
		t.Fatalf("unexpected snapshot: %+v", snapPayload)
	}

	// 7. Export JSON filtered by list & includeCompleted=false
	jsonResp, err := http.Get(ts.URL + "/api/export/json?lists=l1&includeCompleted=false")
	if err != nil {
		t.Fatal(err)
	}
	var exported export.ExportBundle
	_ = json.NewDecoder(jsonResp.Body).Decode(&exported)
	jsonResp.Body.Close()
	if exported.Summary.ListCount != 1 || exported.Summary.TaskCount != 1 || exported.Lists[0].Tasks[0].ID != "t1" {
		t.Fatalf("filtered JSON export mismatch: %+v", exported.Summary)
	}

	// 8. Export CSV
	csvResp, err := http.Get(ts.URL + "/api/export/csv?lists=l1")
	if err != nil {
		t.Fatal(err)
	}
	csvBytes, _ := io.ReadAll(csvResp.Body)
	csvResp.Body.Close()
	if len(csvBytes) < 3 || csvBytes[0] != 0xEF || csvBytes[1] != 0xBB || csvBytes[2] != 0xBF {
		t.Fatalf("expected UTF-8 BOM in CSV response")
	}
	rows, err := csv.NewReader(bytes.NewReader(csvBytes[3:])).ReadAll()
	if err != nil || len(rows) != 3 { // header + 2 tasks in l1
		t.Fatalf("unexpected CSV rows: len=%d err=%v", len(rows), err)
	}
	// Verify clean local datetime formatting without (UTC) or Z markers
	if strings.Contains(rows[1][6], "(UTC)") || strings.HasSuffix(rows[1][14], "Z") {
		t.Fatalf("expected clean local datetime in CSV, got due=%q created=%q", rows[1][6], rows[1][14])
	}

	// 9. Export ZIP
	zipResp, err := http.Get(ts.URL + "/api/export/zip")
	if err != nil {
		t.Fatal(err)
	}
	zipBytes, _ := io.ReadAll(zipResp.Body)
	zipResp.Body.Close()
	zr, err := zip.NewReader(bytes.NewReader(zipBytes), int64(len(zipBytes)))
	if err != nil || len(zr.File) != 4 { // todo-full.json, todo-all-tasks.csv, lists/工作.csv, lists/生活.csv
		t.Fatalf("unexpected ZIP contents: err=%v files=%d", err, len(zr.File))
	}
}

func TestBackendXLangErrors(t *testing.T) {
	ts, _ := newTestServerEnv(t)

	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/auth/token", strings.NewReader(`{"token":""}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Lang", "en")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	bodyBytes, _ := io.ReadAll(resp.Body)
	resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest || !strings.Contains(string(bodyBytes), "Please paste a valid Access token") {
		t.Fatalf("expected English validation error, got status=%d body=%s", resp.StatusCode, string(bodyBytes))
	}
}

func openLifecycleStream(t *testing.T, baseURL string) context.CancelFunc {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/api/lifecycle", nil)
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	reader := bufio.NewReader(resp.Body)
	line, err := reader.ReadString('\n')
	if err != nil || !strings.Contains(line, ": connected") {
		resp.Body.Close()
		cancel()
		t.Fatalf("expected ': connected', got %q err=%v", line, err)
	}
	go func() {
		<-ctx.Done()
		resp.Body.Close()
	}()
	return cancel
}

func TestLifecycleAutoExitAndRefreshCancellation(t *testing.T) {
	store := auth.NewStore("")
	gc := graph.NewClient(store)
	srv := New(store, gc)

	exitCh := make(chan struct{}, 1)
	srv.SetAutoExit(80*time.Millisecond, func() {
		select {
		case exitCh <- struct{}{}:
		default:
		}
	})

	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	// 1. Connect Tab 1, close Tab 1, reconnect Tab 2 within 20ms (F5 refresh simulation)
	cancel1 := openLifecycleStream(t, ts.URL)
	if !srv.HasSeenTab() {
		t.Fatalf("expected HasSeenTab() true after connection")
	}
	cancel1()
	time.Sleep(20 * time.Millisecond)
	cancel2 := openLifecycleStream(t, ts.URL)
	defer cancel2()

	select {
	case <-exitCh:
		t.Fatalf("auto-exit should NOT fire when Tab 2 reconnected before grace window")
	case <-time.After(150 * time.Millisecond):
	}

	// 2. Connect Tab 3 concurrently, close Tab 2 -> still 1 active tab, should NOT exit
	cancel3 := openLifecycleStream(t, ts.URL)
	cancel2()
	select {
	case <-exitCh:
		t.Fatalf("auto-exit should NOT fire while Tab 3 is still connected")
	case <-time.After(150 * time.Millisecond):
	}

	// 3. Close last tab (Tab 3) -> auto-exit MUST fire promptly
	cancel3()
	select {
	case <-exitCh:
	case <-time.After(500 * time.Millisecond):
		t.Fatalf("expected auto-exit callback to fire after all tabs closed")
	}
}
