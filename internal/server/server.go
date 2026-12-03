package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"todo-migrate/internal/auth"
	"todo-migrate/internal/export"
	"todo-migrate/internal/graph"
	"todo-migrate/internal/server/web"
)

// SyncStatus describes the live or last completed task sync state.
type SyncStatus struct {
	JobID        string `json:"jobId,omitempty"`
	State        string `json:"state"` // idle, running, done, cancelled, error
	Phase        string `json:"phase,omitempty"`
	Message      string `json:"message,omitempty"`
	Completed    int    `json:"completed"`
	Total        int    `json:"total"`
	ListsSynced  int    `json:"listsSynced"`
	TasksSynced  int    `json:"tasksSynced"`
	WarningCount int    `json:"warningCount"`
	Error        string `json:"error,omitempty"`
}

// Server exposes the local Web UI and REST/SSE APIs.
type Server struct {
	store *auth.Store
	graph *graph.Client

	mu          sync.RWMutex
	cachedLists []graph.TodoTaskList
	snapshot    *export.ExportBundle
	syncState   SyncStatus
	syncCancel  context.CancelFunc
	subscribers map[chan SyncStatus]struct{}
	jobSeq      atomic.Uint64

	lifecycleMu   sync.Mutex
	activeTabs    int
	seenTab       bool
	autoExitDelay time.Duration
	onAutoExit    func()
	exitTimer     *time.Timer
	exitFired     bool
}

// New creates a new local Server instance.
func New(store *auth.Store, graphClient *graph.Client) *Server {
	return &Server{
		store:       store,
		graph:       graphClient,
		syncState:   SyncStatus{State: "idle", Message: "尚未同步"},
		subscribers: make(map[chan SyncStatus]struct{}),
	}
}

// SetAutoExit configures automatic process shutdown after all browser tabs close.
func (s *Server) SetAutoExit(delay time.Duration, onExit func()) {
	s.lifecycleMu.Lock()
	defer s.lifecycleMu.Unlock()
	s.autoExitDelay = delay
	s.onAutoExit = onExit
	if s.exitTimer != nil {
		s.exitTimer.Stop()
		s.exitTimer = nil
	}
}

// HasSeenTab reports whether at least one browser tab has connected to /api/lifecycle.
func (s *Server) HasSeenTab() bool {
	s.lifecycleMu.Lock()
	defer s.lifecycleMu.Unlock()
	return s.seenTab
}

// Handler returns the root HTTP handler with loopback/CSRF protection.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	staticSub, err := fs.Sub(web.Assets, ".")
	if err != nil {
		panic(err)
	}
	fileServer := http.FileServer(http.FS(staticSub))

	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		data, readErr := fs.ReadFile(staticSub, "index.html")
		if readErr != nil {
			http.Error(w, "index.html missing", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		_, _ = w.Write(data)
	})
	mux.Handle("GET /style.css", noCacheMiddleware(fileServer))
	mux.Handle("GET /app.js", noCacheMiddleware(fileServer))
	mux.HandleFunc("GET /guide.webp", func(w http.ResponseWriter, r *http.Request) {
		data, readErr := fs.ReadFile(staticSub, "guide.webp")
		if readErr != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "image/webp")
		w.Header().Set("Cache-Control", "public, max-age=3600")
		_, _ = w.Write(data)
	})

	mux.HandleFunc("GET /api/auth/status", s.handleAuthStatus)
	mux.HandleFunc("POST /api/auth/token", s.handleManualToken)
	mux.HandleFunc("POST /api/auth/logout", s.handleLogout)
	mux.HandleFunc("GET /api/lifecycle", s.handleLifecycle)

	mux.HandleFunc("GET /api/lists", s.handleGetLists)
	mux.HandleFunc("POST /api/sync", s.handleStartSync)
	mux.HandleFunc("POST /api/sync/cancel", s.handleCancelSync)
	mux.HandleFunc("GET /api/sync/status", s.handleSyncStatus)
	mux.HandleFunc("GET /api/sync/events", s.handleSyncEvents)
	mux.HandleFunc("GET /api/snapshot", s.handleGetSnapshot)

	mux.HandleFunc("GET /api/export/json", s.handleExportJSON)
	mux.HandleFunc("GET /api/export/csv", s.handleExportCSV)
	mux.HandleFunc("GET /api/export/zip", s.handleExportZIP)

	return guardLoopback(mux)
}

func noCacheMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		next.ServeHTTP(w, r)
	})
}

func guardLoopback(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqHost, reqPort := splitHostPort(r.Host)
		if !isLoopbackHost(reqHost) {
			http.Error(w, "forbidden host", http.StatusForbidden)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodOptions {
			if origin := r.Header.Get("Origin"); origin != "" {
				u, err := url.Parse(origin)
				if err != nil || u.Scheme != "http" || !isLoopbackHost(u.Hostname()) {
					http.Error(w, "forbidden origin", http.StatusForbidden)
					return
				}
				if reqPort != "" && u.Port() != "" && u.Port() != reqPort {
					http.Error(w, "forbidden origin port", http.StatusForbidden)
					return
				}
			}
		}
		next.ServeHTTP(w, r)
	})
}

func splitHostPort(hostport string) (host, port string) {
	if h, p, err := net.SplitHostPort(hostport); err == nil {
		return h, p
	}
	return strings.Trim(hostport, "[]"), ""
}

func isLoopbackHost(host string) bool {
	h := strings.ToLower(strings.Trim(host, "[]"))
	if h == "localhost" {
		return true
	}
	ip := net.ParseIP(h)
	return ip != nil && ip.IsLoopback()
}

func (s *Server) handleAuthStatus(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":   s.store.Status(),
		"timezone": export.FormatLocationLabel(time.Local, time.Now()),
	})
}

func isEnglish(r *http.Request) bool {
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(r.Header.Get("X-Lang"))), "en")
}

func msgPair(r *http.Request, zh, en string) string {
	if isEnglish(r) {
		return en
	}
	return zh
}

func (s *Server) handleManualToken(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Token    string `json:"token"`
		Remember bool   `json:"remember"`
	}
	if err := decodeJSONBody(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	cleaned := auth.CleanBearerToken(body.Token)
	if cleaned == "" {
		writeError(w, http.StatusBadRequest, msgPair(r, "请粘贴有效的 Access Token", "Please paste a valid Access token"))
		return
	}

	if err := s.store.SetSession(auth.Session{
		AccessToken: cleaned,
		Remember:    body.Remember,
	}); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	profile, err := s.graph.VerifyToken(r.Context())
	if err != nil {
		_ = s.store.Clear()
		writeError(w, http.StatusUnauthorized, fmt.Sprintf(msgPair(r, "令牌验证失败：%v", "Token verification failed: %v"), err))
		return
	}

	if isEnglish(r) && profile.ID == "" && profile.Mail == "" && profile.UserPrincipalName == "" && strings.Contains(profile.DisplayName, "Tasks.Read") {
		profile.DisplayName = "Microsoft Account (Tasks.Read only)"
	}

	email := profile.Mail
	if email == "" {
		email = profile.UserPrincipalName
	}
	if err := s.store.UpdateUser(auth.UserInfo{
		ID:          profile.ID,
		DisplayName: profile.DisplayName,
		Email:       email,
	}); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	s.resetDataCache()
	writeJSON(w, http.StatusOK, map[string]any{
		"status": s.store.Status(),
	})
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	s.cancelActiveSync()
	if err := s.store.Clear(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.resetDataCache()
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) resetDataCache() {
	s.mu.Lock()
	s.cachedLists = nil
	s.snapshot = nil
	s.syncState = SyncStatus{State: "idle", Message: "尚未同步"}
	s.mu.Unlock()
	s.broadcastSync(SyncStatus{State: "idle", Message: "尚未同步"})
}

func (s *Server) handleGetLists(w http.ResponseWriter, r *http.Request) {
	lists, deduped, err := s.graph.ListTaskListsDedup(r.Context())
	if err != nil {
		writeGraphError(w, err)
		return
	}
	s.mu.Lock()
	s.cachedLists = lists
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{
		"lists":             lists,
		"deduplicatedCount": deduped,
	})
}

func (s *Server) handleStartSync(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ListIDs []string `json:"listIds"`
	}
	if r.ContentLength > 0 {
		if err := decodeJSONBody(r, &body); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
	}

	if !s.store.Status().Authenticated {
		writeError(w, http.StatusUnauthorized, msgPair(r, auth.ErrNotAuthenticated.Error(), "Please connect with a valid Access token first"))
		return
	}

	s.mu.RLock()
	cached := make([]graph.TodoTaskList, len(s.cachedLists))
	copy(cached, s.cachedLists)
	s.mu.RUnlock()

	if len(cached) == 0 {
		var err error
		cached, err = s.graph.ListTaskLists(r.Context())
		if err != nil {
			writeGraphError(w, err)
			return
		}
		s.mu.Lock()
		s.cachedLists = cached
		s.mu.Unlock()
	}

	selected := cached
	if len(body.ListIDs) > 0 {
		wanted := make(map[string]bool, len(body.ListIDs))
		for _, id := range body.ListIDs {
			wanted[id] = true
		}
		selected = make([]graph.TodoTaskList, 0, len(body.ListIDs))
		for _, l := range cached {
			if wanted[l.ID] {
				selected = append(selected, l)
			}
		}
	}
	if len(selected) == 0 {
		writeError(w, http.StatusBadRequest, msgPair(r, "请至少选择一个任务清单", "Please select at least one task list"))
		return
	}

	s.cancelActiveSync()

	jobID := strconv.FormatUint(s.jobSeq.Add(1), 10)
	syncCtx, cancel := context.WithCancel(context.Background())
	initial := SyncStatus{
		JobID:   jobID,
		State:   "running",
		Phase:   "tasks",
		Message: fmt.Sprintf("准备同步 %d 个清单...", len(selected)),
		Total:   len(selected),
	}

	s.mu.Lock()
	s.syncCancel = cancel
	s.syncState = initial
	s.mu.Unlock()
	s.broadcastSync(initial)

	go s.runSyncJob(syncCtx, jobID, selected)

	writeJSON(w, http.StatusAccepted, initial)
}

func (s *Server) runSyncJob(ctx context.Context, jobID string, lists []graph.TodoTaskList) {
	defer s.clearSyncCancel(jobID)

	exported, warnings, err := s.graph.FetchAll(ctx, lists, func(ev graph.ProgressEvent) {
		st := SyncStatus{
			JobID:       jobID,
			State:       "running",
			Phase:       ev.Phase,
			Message:     ev.Message,
			Completed:   ev.Completed,
			Total:       ev.Total,
			ListsSynced: ev.ListsSynced,
			TasksSynced: ev.TasksSynced,
		}
		s.setSyncStateIfJob(jobID, st)
	})

	if err != nil {
		if errors.Is(err, context.Canceled) {
			s.setSyncStateIfJob(jobID, SyncStatus{
				JobID:   jobID,
				State:   "cancelled",
				Message: "同步已取消",
			})
			return
		}
		s.setSyncStateIfJob(jobID, SyncStatus{
			JobID:   jobID,
			State:   "error",
			Message: "同步失败",
			Error:   err.Error(),
		})
		return
	}

	account := s.store.Status().User
	bundle := export.BuildBundle(account, exported, warnings, time.Now())

	s.mu.Lock()
	if s.syncState.JobID == jobID {
		s.snapshot = &bundle
	}
	s.mu.Unlock()

	s.setSyncStateIfJob(jobID, SyncStatus{
		JobID:        jobID,
		State:        "done",
		Phase:        "done",
		Message:      fmt.Sprintf("同步完成：%d 个清单，%d 条任务", bundle.Summary.ListCount, bundle.Summary.TaskCount),
		Completed:    bundle.Summary.TaskCount,
		Total:        bundle.Summary.TaskCount,
		ListsSynced:  bundle.Summary.ListCount,
		TasksSynced:  bundle.Summary.TaskCount,
		WarningCount: bundle.Summary.WarningCount,
	})
}

func (s *Server) setSyncStateIfJob(jobID string, st SyncStatus) {
	s.mu.Lock()
	if s.syncState.JobID != jobID {
		s.mu.Unlock()
		return
	}
	s.syncState = st
	s.mu.Unlock()
	s.broadcastSync(st)
}

func (s *Server) clearSyncCancel(jobID string) {
	s.mu.Lock()
	if s.syncState.JobID == jobID {
		s.syncCancel = nil
	}
	s.mu.Unlock()
}

func (s *Server) cancelActiveSync() {
	s.mu.Lock()
	cancel := s.syncCancel
	s.syncCancel = nil
	s.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func (s *Server) handleCancelSync(w http.ResponseWriter, r *http.Request) {
	s.cancelActiveSync()
	s.mu.RLock()
	st := s.syncState
	s.mu.RUnlock()
	writeJSON(w, http.StatusOK, st)
}

func (s *Server) handleSyncStatus(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	st := s.syncState
	s.mu.RUnlock()
	writeJSON(w, http.StatusOK, st)
}

func (s *Server) handleLifecycle(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	s.tabConnected()
	defer s.tabDisconnected()

	if _, err := fmt.Fprint(w, ": connected\n\n"); err != nil {
		return
	}
	flusher.Flush()

	heartbeat := time.NewTicker(20 * time.Second)
	defer heartbeat.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case <-heartbeat.C:
			if _, err := fmt.Fprint(w, ": ping\n\n"); err != nil {
				return
			}
			flusher.Flush()
		}
	}
}

func (s *Server) tabConnected() {
	s.lifecycleMu.Lock()
	defer s.lifecycleMu.Unlock()
	s.activeTabs++
	s.seenTab = true
	if s.exitTimer != nil {
		s.exitTimer.Stop()
		s.exitTimer = nil
	}
}

func (s *Server) tabDisconnected() {
	s.lifecycleMu.Lock()
	defer s.lifecycleMu.Unlock()
	if s.activeTabs > 0 {
		s.activeTabs--
	}
	if s.activeTabs == 0 && s.seenTab && s.autoExitDelay > 0 && s.onAutoExit != nil && !s.exitFired {
		if s.exitTimer != nil {
			s.exitTimer.Stop()
		}
		delay := s.autoExitDelay
		s.exitTimer = time.AfterFunc(delay, func() {
			s.lifecycleMu.Lock()
			if s.activeTabs != 0 || s.exitFired || s.onAutoExit == nil {
				s.lifecycleMu.Unlock()
				return
			}
			s.exitFired = true
			cb := s.onAutoExit
			s.lifecycleMu.Unlock()
			cb()
		})
	}
}

func (s *Server) handleSyncEvents(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	ch := make(chan SyncStatus, 16)
	s.mu.Lock()
	s.subscribers[ch] = struct{}{}
	initial := s.syncState
	s.mu.Unlock()

	defer func() {
		s.mu.Lock()
		delete(s.subscribers, ch)
		s.mu.Unlock()
	}()

	// Send current state immediately so fast sync completions are never missed.
	if err := writeSSEEvent(w, initial); err != nil {
		return
	}
	flusher.Flush()

	heartbeat := time.NewTicker(15 * time.Second)
	defer heartbeat.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case st := <-ch:
			if err := writeSSEEvent(w, st); err != nil {
				return
			}
			flusher.Flush()
		case <-heartbeat.C:
			if _, err := fmt.Fprint(w, ": ping\n\n"); err != nil {
				return
			}
			flusher.Flush()
		}
	}
}

func (s *Server) broadcastSync(st SyncStatus) {
	s.mu.RLock()
	for ch := range s.subscribers {
		select {
		case ch <- st:
		default:
			// Drop oldest queued state if consumer is slow and push latest.
			select {
			case <-ch:
			default:
			}
			select {
			case ch <- st:
			default:
			}
		}
	}
	s.mu.RUnlock()
}

func writeSSEEvent(w http.ResponseWriter, st SyncStatus) error {
	data, err := json.Marshal(st)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "event: progress\ndata: %s\n\n", data)
	return err
}

func (s *Server) handleGetSnapshot(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	snap := s.snapshot
	s.mu.RUnlock()
	if snap == nil {
		writeJSON(w, http.StatusOK, map[string]any{"synced": false})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"synced": true,
		"bundle": snap,
	})
}

func (s *Server) handleExportJSON(w http.ResponseWriter, r *http.Request) {
	bundle, ok := s.filteredSnapshotForRequest(w, r)
	if !ok {
		return
	}
	var buf bytes.Buffer
	if err := export.WriteJSON(&buf, bundle); err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("生成 JSON 失败: %v", err))
		return
	}
	sendAttachment(w, "application/json; charset=utf-8", exportFilename("json"), buf.Bytes())
}

func (s *Server) handleExportCSV(w http.ResponseWriter, r *http.Request) {
	bundle, ok := s.filteredSnapshotForRequest(w, r)
	if !ok {
		return
	}
	var buf bytes.Buffer
	if err := export.WriteCSV(&buf, bundle); err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("生成 CSV 失败: %v", err))
		return
	}
	sendAttachment(w, "text/csv; charset=utf-8", exportFilename("csv"), buf.Bytes())
}

func (s *Server) handleExportZIP(w http.ResponseWriter, r *http.Request) {
	bundle, ok := s.filteredSnapshotForRequest(w, r)
	if !ok {
		return
	}
	var buf bytes.Buffer
	if err := export.WriteZIP(&buf, bundle); err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("生成 ZIP 失败: %v", err))
		return
	}
	sendAttachment(w, "application/zip", exportFilename("zip"), buf.Bytes())
}

func (s *Server) filteredSnapshotForRequest(w http.ResponseWriter, r *http.Request) (export.ExportBundle, bool) {
	s.mu.RLock()
	snap := s.snapshot
	s.mu.RUnlock()
	if snap == nil {
		writeError(w, http.StatusBadRequest, msgPair(r, "请先同步任务数据后再导出", "Please fetch your tasks before exporting"))
		return export.ExportBundle{}, false
	}

	opts := export.FilterOptions{
		IncludeCompleted: true,
	}
	if raw := r.URL.Query().Get("includeCompleted"); raw != "" {
		if parsed, err := strconv.ParseBool(raw); err == nil {
			opts.IncludeCompleted = parsed
		}
	}
	if rawLists := strings.TrimSpace(r.URL.Query().Get("lists")); rawLists != "" {
		opts.ListIDs = make(map[string]bool)
		for _, part := range strings.Split(rawLists, ",") {
			if id := strings.TrimSpace(part); id != "" {
				opts.ListIDs[id] = true
			}
		}
	}
	return export.FilterBundle(*snap, opts), true
}

func exportFilename(ext string) string {
	return fmt.Sprintf("microsoft-todo-%s.%s", time.Now().Format("20060102-150405"), ext)
}

func sendAttachment(w http.ResponseWriter, contentType, filename string, payload []byte) {
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	w.Header().Set("Content-Length", strconv.Itoa(len(payload)))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(payload)
}

func decodeJSONBody(r *http.Request, dst any) error {
	defer r.Body.Close()
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20))
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("请求体 JSON 格式错误: %w", err)
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func writeGraphError(w http.ResponseWriter, err error) {
	var apiErr *graph.APIError
	if errors.As(err, &apiErr) {
		writeError(w, apiErr.StatusCode, apiErr.Error())
		return
	}
	if errors.Is(err, auth.ErrNotAuthenticated) || errors.Is(err, auth.ErrTokenExpired) {
		writeError(w, http.StatusUnauthorized, err.Error())
		return
	}
	writeError(w, http.StatusBadGateway, err.Error())
}
