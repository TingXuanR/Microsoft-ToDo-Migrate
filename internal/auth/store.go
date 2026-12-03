package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

var (
	// ErrNotAuthenticated indicates no active session token exists.
	ErrNotAuthenticated = errors.New("尚未提供有效 Access Token")
	// ErrTokenExpired indicates the bearer token expired.
	ErrTokenExpired = errors.New("访问令牌已过期，请从 Graph Explorer 重新复制")
)

// UserInfo holds basic signed-in Microsoft account profile fields.
type UserInfo struct {
	ID          string `json:"id,omitempty"`
	DisplayName string `json:"displayName,omitempty"`
	Email       string `json:"email,omitempty"`
}

// Session stores the active Graph Explorer bearer token in memory and optionally on disk.
type Session struct {
	AccessToken string    `json:"accessToken,omitempty"`
	User        UserInfo  `json:"user,omitempty"`
	Remember    bool      `json:"remember,omitempty"`
	UpdatedAt   time.Time `json:"updatedAt,omitempty"`
}

// PublicStatus is the sanitized authentication state returned by HTTP endpoints.
// It never exposes raw AccessToken values.
type PublicStatus struct {
	Authenticated bool     `json:"authenticated"`
	User          UserInfo `json:"user"`
	Remember      bool     `json:"remember"`
}

// Store manages the active Graph Explorer token session safely across goroutines.
type Store struct {
	mu       sync.RWMutex
	session  Session
	filePath string
}

// DefaultSessionPath returns the default per-user session file path.
func DefaultSessionPath() string {
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		return ""
	}
	return filepath.Join(dir, "todo-migrate", "session.json")
}

// NewStore creates a new session store backed by filePath (empty disables disk persistence).
func NewStore(filePath string) *Store {
	return &Store{
		filePath: filePath,
	}
}

// CleanBearerToken normalizes a manually pasted access token by stripping whitespace
// and an optional leading "Bearer " prefix.
func CleanBearerToken(raw string) string {
	cleaned := strings.TrimSpace(raw)
	if len(cleaned) >= 7 && strings.EqualFold(cleaned[:7], "Bearer ") {
		cleaned = strings.TrimSpace(cleaned[7:])
	}
	cleaned = strings.ReplaceAll(cleaned, "\r", "")
	cleaned = strings.ReplaceAll(cleaned, "\n", "")
	return strings.TrimSpace(cleaned)
}

// Load restores a previously remembered session from disk if available.
func (s *Store) Load() error {
	if s.filePath == "" {
		return nil
	}
	data, err := os.ReadFile(s.filePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("读取会话文件失败: %w", err)
	}
	var loaded Session
	if err := json.Unmarshal(data, &loaded); err != nil {
		return fmt.Errorf("解析会话文件失败: %w", err)
	}
	if loaded.AccessToken == "" {
		return nil
	}
	s.mu.Lock()
	s.session = loaded
	s.mu.Unlock()
	return nil
}

// SetSession stores a new session in memory and persists it if Remember is true.
func (s *Store) SetSession(sess Session) error {
	sess.UpdatedAt = time.Now().UTC()
	s.mu.Lock()
	s.session = sess
	filePath := s.filePath
	s.mu.Unlock()

	if filePath == "" {
		return nil
	}
	if !sess.Remember {
		return removeFileIfExists(filePath)
	}
	return writeSessionFile(filePath, sess)
}

// UpdateUser updates the signed-in user profile on the current session.
func (s *Store) UpdateUser(u UserInfo) error {
	s.mu.Lock()
	s.session.User = u
	s.session.UpdatedAt = time.Now().UTC()
	sess := s.session
	filePath := s.filePath
	s.mu.Unlock()

	if filePath != "" && sess.Remember {
		return writeSessionFile(filePath, sess)
	}
	return nil
}

// Clear resets the in-memory session and deletes any persisted session file.
func (s *Store) Clear() error {
	s.mu.Lock()
	s.session = Session{}
	filePath := s.filePath
	s.mu.Unlock()

	if filePath != "" {
		return removeFileIfExists(filePath)
	}
	return nil
}

// Status returns a sanitized snapshot of the current authentication state.
func (s *Store) Status() PublicStatus {
	s.mu.RLock()
	sess := s.session
	s.mu.RUnlock()

	return PublicStatus{
		Authenticated: sess.AccessToken != "",
		User:          sess.User,
		Remember:      sess.Remember,
	}
}

// GetValidToken returns the active bearer token or ErrNotAuthenticated.
func (s *Store) GetValidToken(ctx context.Context) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	s.mu.RLock()
	tok := s.session.AccessToken
	s.mu.RUnlock()
	if tok == "" {
		return "", ErrNotAuthenticated
	}
	return tok, nil
}

func writeSessionFile(filePath string, sess Session) error {
	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("创建会话目录失败: %w", err)
	}
	data, err := json.MarshalIndent(sess, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化会话失败: %w", err)
	}
	if err := os.WriteFile(filePath, data, 0o600); err != nil {
		return fmt.Errorf("写入会话文件失败: %w", err)
	}
	return nil
}

func removeFileIfExists(filePath string) error {
	if err := os.Remove(filePath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("清理会话文件失败: %w", err)
	}
	return nil
}
