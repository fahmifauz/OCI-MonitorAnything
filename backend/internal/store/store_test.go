package store

import (
	"path/filepath"
	"testing"
	"time"
)

func TestSessionTokenHashedAtRest(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "hub.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	const token = "super-secret-session-token"
	if err := st.CreateSession(token, "admin", "127.0.0.1", "test", time.Now().Add(time.Hour).Unix()); err != nil {
		t.Fatal(err)
	}
	var stored string
	if err := st.db.QueryRow(`SELECT token FROM sessions`).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if stored == token {
		t.Fatal("session token must not be stored in plaintext")
	}
	if user, ok := st.ValidateSession(token); !ok || user != "admin" {
		t.Fatalf("valid session must validate, got %q %v", user, ok)
	}
	if _, ok := st.ValidateSession(stored); ok {
		t.Fatal("stored hash itself must not work as a session token")
	}
}
