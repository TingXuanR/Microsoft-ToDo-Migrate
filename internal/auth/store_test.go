package auth

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCleanBearerToken(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"  Bearer eyJabc.123 \r\n", "eyJabc.123"},
		{"bearer   tok_xyz ", "tok_xyz"},
		{"eyJraw\n", "eyJraw"},
		{"", ""},
	}
	for _, tc := range cases {
		if got := CleanBearerToken(tc.in); got != tc.want {
			t.Errorf("CleanBearerToken(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestStorePersistenceSanitizationAndClear(t *testing.T) {
	tmpDir := t.TempDir()
	sessionPath := filepath.Join(tmpDir, "session.json")

	store := NewStore(sessionPath)
	if _, err := store.GetValidToken(context.Background()); err != ErrNotAuthenticated {
		t.Fatalf("expected ErrNotAuthenticated on empty store, got %v", err)
	}

	err := store.SetSession(Session{
		AccessToken: "secret-access-token",
		User: UserInfo{
			ID:          "u1",
			DisplayName: "Alice",
			Email:       "alice@example.com",
		},
		Remember: true,
	})
	if err != nil {
		t.Fatalf("SetSession failed: %v", err)
	}

	// PublicStatus must never expose AccessToken.
	status := store.Status()
	rawStatus, _ := json.Marshal(status)
	if strings.Contains(string(rawStatus), "secret-access-token") {
		t.Fatalf("PublicStatus leaked AccessToken in %s", string(rawStatus))
	}
	if !status.Authenticated || !status.Remember || status.User.DisplayName != "Alice" {
		t.Fatalf("unexpected status: %+v", status)
	}

	if err := store.UpdateUser(UserInfo{ID: "u1", DisplayName: "Alice Updated", Email: "alice@example.com"}); err != nil {
		t.Fatalf("UpdateUser failed: %v", err)
	}

	reloaded := NewStore(sessionPath)
	if err := reloaded.Load(); err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	tok, err := reloaded.GetValidToken(context.Background())
	if err != nil || tok != "secret-access-token" {
		t.Fatalf("reloaded GetValidToken = (%q, %v)", tok, err)
	}
	if reloaded.Status().User.DisplayName != "Alice Updated" {
		t.Fatalf("expected updated user on reload, got %+v", reloaded.Status().User)
	}

	if err := reloaded.Clear(); err != nil {
		t.Fatalf("Clear failed: %v", err)
	}
	if _, err := os.Stat(sessionPath); !os.IsNotExist(err) {
		t.Fatalf("expected session file removed on Clear, got err=%v", err)
	}
	if reloaded.Status().Authenticated {
		t.Fatalf("expected Authenticated=false after Clear")
	}
}
