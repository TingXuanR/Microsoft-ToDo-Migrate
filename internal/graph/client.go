package graph

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	// DefaultBaseURL is the Microsoft Graph v1.0 endpoint.
	DefaultBaseURL = "https://graph.microsoft.com/v1.0"
	maxBatchSize   = 20
)

// TokenProvider supplies valid bearer tokens on demand.
type TokenProvider interface {
	GetValidToken(ctx context.Context) (string, error)
}

// APIError represents an HTTP error returned by Microsoft Graph.
type APIError struct {
	StatusCode int
	Code       string
	Message    string
	RetryAfter time.Duration
}

func (e *APIError) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("Microsoft Graph HTTP %d (%s): %s", e.StatusCode, e.Code, e.Message)
	}
	return fmt.Sprintf("Microsoft Graph HTTP %d: %s", e.StatusCode, e.Message)
}

type graphErrorEnvelope struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

type pagedEnvelope struct {
	Value    json.RawMessage `json:"value"`
	NextLink string          `json:"@odata.nextLink"`
}

type batchRequestPayload struct {
	Requests []batchRequestItem `json:"requests"`
}

type batchRequestItem struct {
	ID      string            `json:"id"`
	Method  string            `json:"method"`
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers,omitempty"`
}

type batchResponsePayload struct {
	Responses []batchResponseItem `json:"responses"`
}

type batchResponseItem struct {
	ID      string            `json:"id"`
	Status  int               `json:"status"`
	Headers map[string]string `json:"headers"`
	Body    json.RawMessage   `json:"body"`
}

type detailKind string

const (
	kindChecklist      detailKind = "checklistItems"
	kindLinkedResource detailKind = "linkedResources"
	kindAttachment     detailKind = "attachments"
)

type detailTaskJob struct {
	ID        string
	ListIdx   int
	TaskIdx   int
	ListID    string
	ListName  string
	TaskID    string
	TaskTitle string
	Kind      detailKind
	RelURL    string
}

type detailTaskResult struct {
	Job      detailTaskJob
	RawItems []json.RawMessage
	Warning  *SyncWarning
}

// Client fetches Microsoft To Do resources via Microsoft Graph v1.0.
type Client struct {
	BaseURL          string
	HTTPClient       *http.Client
	Tokens           TokenProvider
	BatchConcurrency int
	MaxRetries       int
	SleepFn          func(ctx context.Context, d time.Duration) error
}

// NewClient constructs a Graph Client with sensible defaults.
func NewClient(tokens TokenProvider) *Client {
	return &Client{
		BaseURL:          DefaultBaseURL,
		HTTPClient:       &http.Client{Timeout: 45 * time.Second},
		Tokens:           tokens,
		BatchConcurrency: 2,
		MaxRetries:       5,
		SleepFn:          defaultSleep,
	}
}

func defaultSleep(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// GetMe retrieves the signed-in user's basic profile.
func (c *Client) GetMe(ctx context.Context) (*UserProfile, error) {
	var profile UserProfile
	fullURL := c.baseURL() + "/me?$select=id,displayName,mail,userPrincipalName"
	if err := c.doJSON(ctx, http.MethodGet, fullURL, nil, &profile); err != nil {
		return nil, err
	}
	return &profile, nil
}

// VerifyToken checks whether the current token can access To Do lists.
// If /me fails with 403 (User.Read not granted), it falls back to /me/todo/lists?$top=1.
func (c *Client) VerifyToken(ctx context.Context) (UserProfile, error) {
	profile, err := c.GetMe(ctx)
	if err == nil && profile != nil {
		// Also verify Tasks.Read permission explicitly so a token with only User.Read fails fast.
		if _, listErr := c.checkListsAccess(ctx); listErr != nil {
			return UserProfile{}, listErr
		}
		return *profile, nil
	}

	var apiErr *APIError
	if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusForbidden {
		if _, listErr := c.checkListsAccess(ctx); listErr != nil {
			return UserProfile{}, listErr
		}
		return UserProfile{DisplayName: "Microsoft 账号（仅 Tasks.Read 权限）"}, nil
	}
	if err != nil {
		return UserProfile{}, err
	}
	return UserProfile{DisplayName: "Microsoft 账号"}, nil
}

func (c *Client) checkListsAccess(ctx context.Context) ([]TodoTaskList, error) {
	var page struct {
		Value []TodoTaskList `json:"value"`
	}
	fullURL := c.baseURL() + "/me/todo/lists?$top=1"
	if err := c.doJSON(ctx, http.MethodGet, fullURL, nil, &page); err != nil {
		var apiErr *APIError
		if errors.As(err, &apiErr) {
			switch apiErr.StatusCode {
			case http.StatusUnauthorized:
				return nil, fmt.Errorf("访问令牌无效或已过期 (401): %s", apiErr.Message)
			case http.StatusForbidden:
				return nil, fmt.Errorf("当前令牌缺少 Tasks.Read 权限 (403): %s", apiErr.Message)
			}
		}
		return nil, err
	}
	return page.Value, nil
}

// ListTaskLists retrieves all To Do task lists (with Exchange shadow-duplicate default lists removed).
func (c *Client) ListTaskLists(ctx context.Context) ([]TodoTaskList, error) {
	lists, _, err := c.ListTaskListsDedup(ctx)
	return lists, err
}

// ListTaskListsDedup retrieves all To Do task lists and removes Exchange shadow duplicates
// of the default list while preserving genuine custom lists that share a name.
func (c *Client) ListTaskListsDedup(ctx context.Context) ([]TodoTaskList, int, error) {
	rawItems, err := c.getPagedRaw(ctx, c.baseURL()+"/me/todo/lists?$top=100")
	if err != nil {
		return nil, 0, err
	}
	parsed := make([]TodoTaskList, 0, len(rawItems))
	for _, raw := range rawItems {
		var item TodoTaskList
		if err := json.Unmarshal(raw, &item); err != nil {
			return nil, 0, fmt.Errorf("解析清单失败: %w", err)
		}
		parsed = append(parsed, item)
	}

	// Step A: Deduplicate exact list IDs.
	byID := make(map[string]int, len(parsed))
	lists := make([]TodoTaskList, 0, len(parsed))
	deduped := 0
	for _, l := range parsed {
		if idx, exists := byID[l.ID]; exists {
			deduped++
			if l.WellknownListName == "defaultList" && lists[idx].WellknownListName != "defaultList" {
				lists[idx] = l
			}
			continue
		}
		byID[l.ID] = len(lists)
		lists = append(lists, l)
	}

	// Step B: Remove Exchange shadow alias of defaultList (same displayName + identical task IDs).
	var defaultList *TodoTaskList
	for i := range lists {
		if lists[i].WellknownListName == "defaultList" {
			defaultList = &lists[i]
			break
		}
	}
	if defaultList == nil {
		return lists, deduped, nil
	}

	defaultTitle := strings.TrimSpace(defaultList.DisplayName)
	var candidateIndices []int
	for i, l := range lists {
		if l.WellknownListName == "defaultList" {
			continue
		}
		if l.IsOwner && !l.IsShared && strings.EqualFold(strings.TrimSpace(l.DisplayName), defaultTitle) {
			candidateIndices = append(candidateIndices, i)
		}
	}
	if len(candidateIndices) == 0 {
		return lists, deduped, nil
	}

	defaultSample, err := c.sampleTaskIDs(ctx, defaultList.ID, 5)
	if err != nil || len(defaultSample) == 0 {
		return lists, deduped, nil
	}

	dropIdx := make(map[int]bool, len(candidateIndices))
	for _, idx := range candidateIndices {
		candSample, err := c.sampleTaskIDs(ctx, lists[idx].ID, 5)
		if err != nil {
			continue
		}
		if sameIDSet(defaultSample, candSample) {
			dropIdx[idx] = true
			deduped++
		}
	}
	if len(dropIdx) == 0 {
		return lists, deduped, nil
	}

	filtered := make([]TodoTaskList, 0, len(lists)-len(dropIdx))
	for i, l := range lists {
		if !dropIdx[i] {
			filtered = append(filtered, l)
		}
	}
	return filtered, deduped, nil
}

func (c *Client) sampleTaskIDs(ctx context.Context, listID string, top int) ([]string, error) {
	fullURL := fmt.Sprintf("%s/me/todo/lists/%s/tasks?$select=id&$top=%d", c.baseURL(), url.PathEscape(listID), top)
	var page struct {
		Value []struct {
			ID string `json:"id"`
		} `json:"value"`
	}
	if err := c.doJSON(ctx, http.MethodGet, fullURL, nil, &page); err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(page.Value))
	for _, item := range page.Value {
		if item.ID != "" {
			ids = append(ids, item.ID)
		}
	}
	return ids, nil
}

func sameIDSet(a, b []string) bool {
	if len(a) == 0 || len(a) != len(b) {
		return false
	}
	seen := make(map[string]int, len(a))
	for _, id := range a {
		seen[id]++
	}
	for _, id := range b {
		if seen[id] == 0 {
			return false
		}
		seen[id]--
	}
	return true
}

// ListTasks retrieves all tasks in a given list, following @odata.nextLink pagination.
func (c *Client) ListTasks(ctx context.Context, listID string) ([]TodoTask, error) {
	fullURL := fmt.Sprintf("%s/me/todo/lists/%s/tasks?$top=100", c.baseURL(), url.PathEscape(listID))
	rawItems, err := c.getPagedRaw(ctx, fullURL)
	if err != nil {
		return nil, err
	}
	tasks := make([]TodoTask, 0, len(rawItems))
	for _, raw := range rawItems {
		var item TodoTask
		if err := json.Unmarshal(raw, &item); err != nil {
			return nil, fmt.Errorf("解析任务失败: %w", err)
		}
		tasks = append(tasks, item)
	}
	return tasks, nil
}

// FetchAll fetches tasks for the selected lists and enriches checklistItems, linkedResources,
// and attachment metadata using Graph $batch requests.
func (c *Client) FetchAll(ctx context.Context, lists []TodoTaskList, progress func(ProgressEvent)) ([]ExportedList, []SyncWarning, error) {
	emit := func(ev ProgressEvent) {
		if progress != nil {
			progress(ev)
		}
	}

	result := make([]ExportedList, len(lists))
	totalTasks := 0
	for i, l := range lists {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		emit(ProgressEvent{
			Phase:       "tasks",
			Message:     fmt.Sprintf("正在拉取清单「%s」的任务 (%d/%d)...", l.DisplayName, i+1, len(lists)),
			Completed:   i,
			Total:       len(lists),
			ListsSynced: i,
			TasksSynced: totalTasks,
		})
		tasks, err := c.ListTasks(ctx, l.ID)
		if err != nil {
			return nil, nil, fmt.Errorf("拉取清单「%s」任务失败: %w", l.DisplayName, err)
		}
		result[i] = ExportedList{
			TodoTaskList: l,
			Tasks:        tasks,
		}
		totalTasks += len(tasks)
	}

	// Defense-in-depth: drop any non-default shadow list whose tasks are a subset of defaultList.
	result = dropShadowDuplicateLists(result)
	totalTasks = 0
	for _, l := range result {
		totalTasks += len(l.Tasks)
	}

	emit(ProgressEvent{
		Phase:       "tasks",
		Message:     fmt.Sprintf("任务基础信息拉取完成（共 %d 个清单，%d 条任务）", len(result), totalTasks),
		Completed:   len(lists),
		Total:       len(lists),
		ListsSynced: len(result),
		TasksSynced: totalTasks,
	})

	jobs := make([]detailTaskJob, 0, totalTasks*2)
	nextJobID := 1
	for li, l := range result {
		escapedList := url.PathEscape(l.ID)
		for ti, t := range l.Tasks {
			escapedTask := url.PathEscape(t.ID)
			baseRel := fmt.Sprintf("/me/todo/lists/%s/tasks/%s", escapedList, escapedTask)

			jobs = append(jobs, detailTaskJob{
				ID:        strconv.Itoa(nextJobID),
				ListIdx:   li,
				TaskIdx:   ti,
				ListID:    l.ID,
				ListName:  l.DisplayName,
				TaskID:    t.ID,
				TaskTitle: t.Title,
				Kind:      kindChecklist,
				RelURL:    baseRel + "/checklistItems?$top=100",
			})
			nextJobID++

			jobs = append(jobs, detailTaskJob{
				ID:        strconv.Itoa(nextJobID),
				ListIdx:   li,
				TaskIdx:   ti,
				ListID:    l.ID,
				ListName:  l.DisplayName,
				TaskID:    t.ID,
				TaskTitle: t.Title,
				Kind:      kindLinkedResource,
				RelURL:    baseRel + "/linkedResources?$top=100",
			})
			nextJobID++

			if t.HasAttachments {
				jobs = append(jobs, detailTaskJob{
					ID:        strconv.Itoa(nextJobID),
					ListIdx:   li,
					TaskIdx:   ti,
					ListID:    l.ID,
					ListName:  l.DisplayName,
					TaskID:    t.ID,
					TaskTitle: t.Title,
					Kind:      kindAttachment,
					RelURL:    baseRel + "/attachments?$select=id,name,contentType,size,lastModifiedDateTime&$top=100",
				})
				nextJobID++
			}
		}
	}

	if len(jobs) == 0 {
		emit(ProgressEvent{
			Phase:       "done",
			Message:     "拉取完成（所选清单暂无任务）",
			Completed:   1,
			Total:       1,
			ListsSynced: len(lists),
			TasksSynced: 0,
		})
		return result, nil, nil
	}

	var batches [][]detailTaskJob
	for start := 0; start < len(jobs); start += maxBatchSize {
		end := start + maxBatchSize
		if end > len(jobs) {
			end = len(jobs)
		}
		batches = append(batches, jobs[start:end])
	}

	concurrency := c.BatchConcurrency
	if concurrency <= 0 {
		concurrency = 2
	}

	batchCh := make(chan []detailTaskJob)
	var wg sync.WaitGroup
	var mu sync.Mutex
	var completedJobs int
	var warnings []SyncWarning
	var firstErr error

	workerCtx, cancelWorkers := context.WithCancel(ctx)
	defer cancelWorkers()

	for w := 0; w < concurrency; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for batch := range batchCh {
				if workerCtx.Err() != nil {
					return
				}
				results, err := c.executeBatchWithRetry(workerCtx, batch)
				if err != nil {
					mu.Lock()
					if firstErr == nil {
						firstErr = err
						cancelWorkers()
					}
					mu.Unlock()
					return
				}

				mu.Lock()
				for _, res := range results {
					if res.Warning != nil {
						warnings = append(warnings, *res.Warning)
						continue
					}
					taskPtr := &result[res.Job.ListIdx].Tasks[res.Job.TaskIdx]
					switch res.Job.Kind {
					case kindChecklist:
						for _, raw := range res.RawItems {
							var item ChecklistItem
							if uErr := json.Unmarshal(raw, &item); uErr == nil {
								taskPtr.ChecklistItems = append(taskPtr.ChecklistItems, item)
							}
						}
					case kindLinkedResource:
						for _, raw := range res.RawItems {
							var item LinkedResource
							if uErr := json.Unmarshal(raw, &item); uErr == nil {
								taskPtr.LinkedResources = append(taskPtr.LinkedResources, item)
							}
						}
					case kindAttachment:
						for _, raw := range res.RawItems {
							var item AttachmentMeta
							if uErr := json.Unmarshal(raw, &item); uErr == nil {
								taskPtr.Attachments = append(taskPtr.Attachments, item)
							}
						}
					}
				}
				completedJobs += len(batch)
				done := completedJobs
				mu.Unlock()

				emit(ProgressEvent{
					Phase:       "details",
					Message:     fmt.Sprintf("正在批量拉取子步骤与关联详情 (%d/%d)...", done, len(jobs)),
					Completed:   done,
					Total:       len(jobs),
					ListsSynced: len(lists),
					TasksSynced: totalTasks,
				})
			}
		}()
	}

feedLoop:
	for _, b := range batches {
		select {
		case <-workerCtx.Done():
			break feedLoop
		case batchCh <- b:
		}
	}
	close(batchCh)
	wg.Wait()

	if firstErr != nil {
		return nil, nil, firstErr
	}
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}

	emit(ProgressEvent{
		Phase:       "done",
		Message:     fmt.Sprintf("同步完成：%d 个清单，%d 条任务", len(result), totalTasks),
		Completed:   len(jobs),
		Total:       len(jobs),
		ListsSynced: len(result),
		TasksSynced: totalTasks,
	})
	return result, warnings, nil
}

func dropShadowDuplicateLists(lists []ExportedList) []ExportedList {
	defaultTaskIDs := make(map[string]bool)
	for _, l := range lists {
		if l.WellknownListName == "defaultList" {
			for _, t := range l.Tasks {
				defaultTaskIDs[t.ID] = true
			}
			break
		}
	}
	if len(defaultTaskIDs) == 0 {
		return lists
	}

	out := make([]ExportedList, 0, len(lists))
	for _, l := range lists {
		if l.WellknownListName != "defaultList" && len(l.Tasks) > 0 {
			allInDefault := true
			for _, t := range l.Tasks {
				if !defaultTaskIDs[t.ID] {
					allInDefault = false
					break
				}
			}
			if allInDefault {
				continue
			}
		}
		out = append(out, l)
	}
	return out
}

func (c *Client) executeBatchWithRetry(ctx context.Context, jobs []detailTaskJob) ([]detailTaskResult, error) {
	pending := make([]detailTaskJob, len(jobs))
	copy(pending, jobs)
	results := make([]detailTaskResult, 0, len(jobs))
	maxRetries := c.maxRetries()

	for attempt := 0; len(pending) > 0; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		reqPayload := batchRequestPayload{
			Requests: make([]batchRequestItem, len(pending)),
		}
		byID := make(map[string]detailTaskJob, len(pending))
		for i, job := range pending {
			reqPayload.Requests[i] = batchRequestItem{
				ID:     job.ID,
				Method: http.MethodGet,
				URL:    job.RelURL,
			}
			byID[job.ID] = job
		}

		var respPayload batchResponsePayload
		if err := c.doJSON(ctx, http.MethodPost, c.baseURL()+"/$batch", reqPayload, &respPayload); err != nil {
			return nil, err
		}

		respByID := make(map[string]batchResponseItem, len(respPayload.Responses))
		for _, item := range respPayload.Responses {
			respByID[item.ID] = item
		}

		var nextPending []detailTaskJob
		var maxWait time.Duration

		for _, job := range pending {
			item, ok := respByID[job.ID]
			if !ok {
				if attempt < maxRetries {
					nextPending = append(nextPending, job)
					continue
				}
				results = append(results, detailTaskResult{
					Job: job,
					Warning: &SyncWarning{
						ListID:    job.ListID,
						ListName:  job.ListName,
						TaskID:    job.TaskID,
						TaskTitle: job.TaskTitle,
						Resource:  string(job.Kind),
						Message:   "Graph $batch 未返回对应子响应",
					},
				})
				continue
			}

			if isRetryableStatus(item.Status) && attempt < maxRetries {
				nextPending = append(nextPending, job)
				if wait := parseRetryAfterMap(item.Headers); wait > maxWait {
					maxWait = wait
				}
				continue
			}

			if item.Status >= 200 && item.Status < 300 {
				var page pagedEnvelope
				if err := json.Unmarshal(item.Body, &page); err != nil {
					results = append(results, detailTaskResult{
						Job: job,
						Warning: &SyncWarning{
							ListID:    job.ListID,
							ListName:  job.ListName,
							TaskID:    job.TaskID,
							TaskTitle: job.TaskTitle,
							Resource:  string(job.Kind),
							Message:   fmt.Sprintf("解析子响应失败: %v", err),
						},
					})
					continue
				}
				rawItems, err := unmarshalRawSlice(page.Value)
				if err != nil {
					results = append(results, detailTaskResult{
						Job: job,
						Warning: &SyncWarning{
							ListID:    job.ListID,
							ListName:  job.ListName,
							TaskID:    job.TaskID,
							TaskTitle: job.TaskTitle,
							Resource:  string(job.Kind),
							Message:   fmt.Sprintf("解析列表数据失败: %v", err),
						},
					})
					continue
				}
				if page.NextLink != "" {
					more, pageErr := c.getPagedRaw(ctx, page.NextLink)
					if pageErr != nil {
						results = append(results, detailTaskResult{
							Job:      job,
							RawItems: rawItems,
							Warning: &SyncWarning{
								ListID:    job.ListID,
								ListName:  job.ListName,
								TaskID:    job.TaskID,
								TaskTitle: job.TaskTitle,
								Resource:  string(job.Kind),
								Message:   fmt.Sprintf("后续分页拉取失败（仅保留第一页）: %v", pageErr),
							},
						})
						continue
					}
					rawItems = append(rawItems, more...)
				}
				results = append(results, detailTaskResult{
					Job:      job,
					RawItems: rawItems,
				})
				continue
			}

			// Non-2xx and not retried (either 4xx like 403/404 or retries exhausted).
			msg := extractGraphErrorMessage(item.Status, item.Body)
			if item.Status == http.StatusUnauthorized {
				return nil, &APIError{StatusCode: item.Status, Message: msg}
			}
			results = append(results, detailTaskResult{
				Job: job,
				Warning: &SyncWarning{
					ListID:    job.ListID,
					ListName:  job.ListName,
					TaskID:    job.TaskID,
					TaskTitle: job.TaskTitle,
					Resource:  string(job.Kind),
					Message:   msg,
				},
			})
		}

		pending = nextPending
		if len(pending) > 0 {
			if maxWait <= 0 {
				maxWait = backoffDuration(attempt)
			}
			if err := c.sleep(ctx, maxWait); err != nil {
				return nil, err
			}
		}
	}

	return results, nil
}

func (c *Client) getPagedRaw(ctx context.Context, initialURL string) ([]json.RawMessage, error) {
	var all []json.RawMessage
	nextURL := initialURL
	for nextURL != "" {
		var page pagedEnvelope
		if err := c.doJSON(ctx, http.MethodGet, nextURL, nil, &page); err != nil {
			return nil, err
		}
		items, err := unmarshalRawSlice(page.Value)
		if err != nil {
			return nil, err
		}
		all = append(all, items...)
		nextURL = page.NextLink
	}
	return all, nil
}

func unmarshalRawSlice(raw json.RawMessage) ([]json.RawMessage, error) {
	if len(bytes.TrimSpace(raw)) == 0 || string(bytes.TrimSpace(raw)) == "null" {
		return nil, nil
	}
	var items []json.RawMessage
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, err
	}
	return items, nil
}

func (c *Client) doJSON(ctx context.Context, method, fullURL string, reqBody any, out any) error {
	var bodyBytes []byte
	if reqBody != nil {
		var err error
		bodyBytes, err = json.Marshal(reqBody)
		if err != nil {
			return err
		}
	}

	maxRetries := c.maxRetries()
	for attempt := 0; ; attempt++ {
		token, err := c.Tokens.GetValidToken(ctx)
		if err != nil {
			return err
		}

		var bodyReader io.Reader
		if bodyBytes != nil {
			bodyReader = bytes.NewReader(bodyBytes)
		}
		req, err := http.NewRequestWithContext(ctx, method, fullURL, bodyReader)
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Accept", "application/json")
		if bodyBytes != nil {
			req.Header.Set("Content-Type", "application/json")
		}

		resp, err := c.httpClient().Do(req)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if attempt < maxRetries {
				if sleepErr := c.sleep(ctx, backoffDuration(attempt)); sleepErr != nil {
					return sleepErr
				}
				continue
			}
			return fmt.Errorf("请求 Microsoft Graph 失败: %w", err)
		}

		respBytes, readErr := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
		resp.Body.Close()
		if readErr != nil {
			if attempt < maxRetries {
				if sleepErr := c.sleep(ctx, backoffDuration(attempt)); sleepErr != nil {
					return sleepErr
				}
				continue
			}
			return fmt.Errorf("读取 Microsoft Graph 响应失败: %w", readErr)
		}

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			if out == nil || len(bytes.TrimSpace(respBytes)) == 0 {
				return nil
			}
			if err := json.Unmarshal(respBytes, out); err != nil {
				return fmt.Errorf("解析 Microsoft Graph 响应失败: %w", err)
			}
			return nil
		}

		retryAfter := parseRetryAfterHeader(resp.Header.Get("Retry-After"))
		if isRetryableStatus(resp.StatusCode) && attempt < maxRetries {
			wait := retryAfter
			if wait <= 0 {
				wait = backoffDuration(attempt)
			}
			if sleepErr := c.sleep(ctx, wait); sleepErr != nil {
				return sleepErr
			}
			continue
		}

		apiErr := &APIError{
			StatusCode: resp.StatusCode,
			RetryAfter: retryAfter,
		}
		var env graphErrorEnvelope
		if json.Unmarshal(respBytes, &env) == nil && (env.Error.Code != "" || env.Error.Message != "") {
			apiErr.Code = env.Error.Code
			apiErr.Message = env.Error.Message
		} else {
			apiErr.Message = strings.TrimSpace(string(respBytes))
		}
		return apiErr
	}
}

func (c *Client) baseURL() string {
	if c.BaseURL != "" {
		return strings.TrimRight(c.BaseURL, "/")
	}
	return DefaultBaseURL
}

func (c *Client) httpClient() *http.Client {
	if c.HTTPClient != nil {
		return c.HTTPClient
	}
	return http.DefaultClient
}

func (c *Client) maxRetries() int {
	if c.MaxRetries > 0 {
		return c.MaxRetries
	}
	return 5
}

func (c *Client) sleep(ctx context.Context, d time.Duration) error {
	if c.SleepFn != nil {
		return c.SleepFn(ctx, d)
	}
	return defaultSleep(ctx, d)
}

func isRetryableStatus(code int) bool {
	return code == http.StatusTooManyRequests ||
		code == http.StatusBadGateway ||
		code == http.StatusServiceUnavailable ||
		code == http.StatusGatewayTimeout
}

func backoffDuration(attempt int) time.Duration {
	if attempt < 0 {
		attempt = 0
	}
	if attempt > 4 {
		attempt = 4
	}
	return time.Second * time.Duration(1<<attempt)
}

func parseRetryAfterMap(headers map[string]string) time.Duration {
	for k, v := range headers {
		if strings.EqualFold(k, "Retry-After") {
			return parseRetryAfterHeader(v)
		}
	}
	return 0
}

func parseRetryAfterHeader(val string) time.Duration {
	val = strings.TrimSpace(val)
	if val == "" {
		return 0
	}
	if secs, err := strconv.Atoi(val); err == nil && secs > 0 {
		return time.Duration(secs) * time.Second
	}
	if t, err := http.ParseTime(val); err == nil {
		if d := time.Until(t); d > 0 {
			return d
		}
	}
	return 0
}

func extractGraphErrorMessage(status int, body []byte) string {
	var env graphErrorEnvelope
	if json.Unmarshal(body, &env) == nil && (env.Error.Code != "" || env.Error.Message != "") {
		if env.Error.Code != "" {
			return fmt.Sprintf("HTTP %d (%s): %s", status, env.Error.Code, env.Error.Message)
		}
		return fmt.Sprintf("HTTP %d: %s", status, env.Error.Message)
	}
	return fmt.Sprintf("HTTP %d: %s", status, strings.TrimSpace(string(body)))
}
