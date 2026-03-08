package web

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gularsson/killswitch/internal/killswitch"
)

type Handler struct {
	svc *killswitch.Service
	mux *http.ServeMux
}

func NewHandler(svc *killswitch.Service) *Handler {
	h := &Handler{svc: svc, mux: http.NewServeMux()}
	h.mux.HandleFunc("GET /", h.handleIndex)
	h.mux.HandleFunc("POST /activate", h.handleActivate)
	h.mux.HandleFunc("POST /deactivate", h.handleDeactivate)
	return h
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.mux.ServeHTTP(w, r)
}

func (h *Handler) handleIndex(w http.ResponseWriter, r *http.Request) {
	active := h.svc.IsActive()
	remaining := h.svc.RemainingTime()

	status := "Inactive"
	statusColor := "#28a745"
	remainingStr := ""
	if active {
		status = "Active"
		statusColor = "#dc3545"
		remainingStr = fmt.Sprintf("Disables in: %s", formatDuration(remaining))
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <meta http-equiv="refresh" content="10">
  <title>Killswitch</title>
  <style>
    body { font-family: sans-serif; max-width: 480px; margin: 2rem auto; padding: 1rem; }
    h1 { font-size: 1.8rem; }
    .status { font-size: 1.4rem; font-weight: bold; color: %s; margin: 1rem 0; }
    .remaining { color: #555; margin-bottom: 1.5rem; }
    button { font-size: 1rem; padding: 0.6rem 1.2rem; margin: 0.3rem; cursor: pointer; border: none; border-radius: 4px; }
    .btn-activate { background: #dc3545; color: white; }
    .btn-deactivate { background: #6c757d; color: white; }
    form { display: inline; }
  </style>
</head>
<body>
  <h1>Killswitch</h1>
  <div class="status">%s</div>
  <div class="remaining">%s</div>

  <div>
    <form method="POST" action="/activate?hours=1"><button class="btn-activate">1 hour</button></form>
    <form method="POST" action="/activate?hours=2"><button class="btn-activate">2 hours</button></form>
    <form method="POST" action="/activate?hours=3"><button class="btn-activate">3 hours</button></form>
  </div>
  <div style="margin-top:1rem">
    <form method="POST" action="/deactivate"><button class="btn-deactivate">Disable now</button></form>
  </div>
</body>
</html>`, statusColor, status, remainingStr)
}

func (h *Handler) handleActivate(w http.ResponseWriter, r *http.Request) {
	hoursStr := r.URL.Query().Get("hours")
	hours, err := strconv.Atoi(hoursStr)
	if err != nil || hours < 1 || hours > 24 {
		http.Error(w, "invalid hours parameter (1-24)", http.StatusBadRequest)
		return
	}
	h.svc.ActivateFor(hours)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *Handler) handleDeactivate(w http.ResponseWriter, r *http.Request) {
	h.svc.OnOff()
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func formatDuration(d time.Duration) string {
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	if h > 0 {
		return fmt.Sprintf("%dh %dm", h, m)
	}
	return fmt.Sprintf("%dm", m)
}
