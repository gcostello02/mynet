package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

// Concurrent logins and a password change touch the same admin record; run
// with -race to catch unsynchronized access.
func TestAdminLoginConcurrentWithPasswordChange(t *testing.T) {
	srv, _ := testServerDB(t, "")
	adminSetup(t, srv)
	ac := adminLogin(t, srv)

	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			body, _ := json.Marshal(adminLoginRequest{Username: "adminuser", Password: "longpassword12"})
			req := httptest.NewRequest(http.MethodPost, "/v1/admin/login", bytes.NewReader(body))
			srv.handleAdminLogin(httptest.NewRecorder(), req)
		}()
	}
	rec := adminPasswordChange(t, srv, ac, "longpassword12", "anotherpassword12")
	wg.Wait()
	if rec.Code != http.StatusNoContent {
		t.Fatalf("change %d %s", rec.Code, rec.Body.String())
	}
}

func TestAdminLoginUnknownUser(t *testing.T) {
	srv, _ := testServerDB(t, "")
	adminSetup(t, srv)
	body, _ := json.Marshal(adminLoginRequest{Username: "nobody", Password: "longpassword12"})
	req := httptest.NewRequest(http.MethodPost, "/v1/admin/login", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	srv.handleAdminLogin(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("unknown user: got %d, want 401", rec.Code)
	}
}

func TestIsLoopbackRejectsProxiedRequests(t *testing.T) {
	for _, h := range []string{"X-Forwarded-For", "Forwarded", "X-Real-Ip"} {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.RemoteAddr = "127.0.0.1:5555"
		req.Header.Set(h, "203.0.113.9")
		if isLoopback(req) {
			t.Fatalf("request with %s should not be treated as loopback", h)
		}
	}
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "127.0.0.1:5555"
	if !isLoopback(req) {
		t.Fatal("direct loopback request should be trusted")
	}
}

func TestAdminSessionTablePrunesExpired(t *testing.T) {
	tbl := newAdminSessionTable()
	old, err := tbl.create("a")
	if err != nil {
		t.Fatal(err)
	}
	old.ExpiresAt = old.ExpiresAt.Add(-2 * adminSessionTTL)
	if _, err := tbl.create("a"); err != nil {
		t.Fatal(err)
	}
	tbl.mu.RLock()
	_, stillThere := tbl.sessions[old.ID]
	n := len(tbl.sessions)
	tbl.mu.RUnlock()
	if stillThere || n != 1 {
		t.Fatalf("expired session not pruned (present=%v, count=%d)", stillThere, n)
	}
}
