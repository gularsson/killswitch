package web_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gularsson/killswitch/internal/killswitch"
	"github.com/gularsson/killswitch/internal/web"
)

// nopBlocker does nothing — used to create a real Service in handler tests.
type nopBlocker struct{}

func (n *nopBlocker) Enable() error  { return nil }
func (n *nopBlocker) Disable() error { return nil }

func newTestSvc() *killswitch.Service {
	return killswitch.New(&nopBlocker{}, 50*time.Millisecond)
}

func TestGET_ShowsInactiveStatus(t *testing.T) {
	svc := newTestSvc()
	h := web.NewHandler(svc)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}
	body := rr.Body.String()
	if !strings.Contains(body, "Inactive") {
		t.Errorf("expected 'Inactive' in body, got: %s", body)
	}
}

func TestGET_ShowsActiveStatus(t *testing.T) {
	svc := newTestSvc()
	svc.ActivateFor(1)
	h := web.NewHandler(svc)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	body := rr.Body.String()
	if !strings.Contains(body, "Active") {
		t.Errorf("expected 'Active' in body, got: %s", body)
	}
}

func TestPOST_Activate_ActivatesService(t *testing.T) {
	svc := newTestSvc()
	h := web.NewHandler(svc)
	req := httptest.NewRequest(http.MethodPost, "/activate?hours=2", nil)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusSeeOther {
		t.Fatalf("expected 303 redirect, got %d", rr.Code)
	}
	if !svc.IsActive() {
		t.Fatal("service should be active after POST /activate")
	}
}

func TestPOST_Deactivate_DeactivatesService(t *testing.T) {
	svc := newTestSvc()
	svc.ActivateFor(1)
	h := web.NewHandler(svc)
	req := httptest.NewRequest(http.MethodPost, "/deactivate", nil)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusSeeOther {
		t.Fatalf("expected 303 redirect, got %d", rr.Code)
	}
	if svc.IsActive() {
		t.Fatal("service should be inactive after POST /deactivate")
	}
}

func TestPOST_Activate_InvalidHours_Returns400(t *testing.T) {
	svc := newTestSvc()
	h := web.NewHandler(svc)
	req := httptest.NewRequest(http.MethodPost, "/activate?hours=abc", nil)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid hours, got %d", rr.Code)
	}
}
