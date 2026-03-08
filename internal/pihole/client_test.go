package pihole_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gularsson/killswitch/internal/pihole"
)

func fakeServer(t *testing.T, wantEnabled bool) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/auth", func(w http.ResponseWriter, r *http.Request) {
		var body map[string]string
		json.NewDecoder(r.Body).Decode(&body)
		if body["password"] != "secret" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"session": map[string]any{"sid": "sid123", "csrf": "csrf456", "valid": true},
		})
	})

	mux.HandleFunc("PATCH /api/groups/killswitch", func(w http.ResponseWriter, r *http.Request) {
		if c, err := r.Cookie("SID"); err != nil || c.Value != "sid123" {
			t.Errorf("wrong SID cookie: %v", err)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if r.Header.Get("X-FTL-SID") != "csrf456" {
			t.Errorf("wrong X-FTL-SID: %q", r.Header.Get("X-FTL-SID"))
			w.WriteHeader(http.StatusForbidden)
			return
		}
		var body map[string]bool
		json.NewDecoder(r.Body).Decode(&body)
		if body["enabled"] != wantEnabled {
			t.Errorf("expected enabled=%v, got %v", wantEnabled, body["enabled"])
		}
		w.WriteHeader(http.StatusNoContent)
	})

	mux.HandleFunc("DELETE /api/auth/sid123", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	return httptest.NewServer(mux)
}

func TestClient_Enable(t *testing.T) {
	srv := fakeServer(t, true)
	defer srv.Close()
	if err := pihole.New(srv.URL, "secret", "killswitch").Enable(); err != nil {
		t.Fatalf("Enable() error: %v", err)
	}
}

func TestClient_Disable(t *testing.T) {
	srv := fakeServer(t, false)
	defer srv.Close()
	if err := pihole.New(srv.URL, "secret", "killswitch").Disable(); err != nil {
		t.Fatalf("Disable() error: %v", err)
	}
}

func TestClient_WrongPassword(t *testing.T) {
	srv := fakeServer(t, true)
	defer srv.Close()
	if err := pihole.New(srv.URL, "wrongpass", "killswitch").Enable(); err == nil {
		t.Fatal("expected error with wrong password")
	}
}

func TestClient_ServerDown(t *testing.T) {
	if err := pihole.New("http://localhost:19999", "secret", "killswitch").Enable(); err == nil {
		t.Fatal("expected error when server is down")
	}
}
