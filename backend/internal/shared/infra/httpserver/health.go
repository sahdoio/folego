package httpserver

import "net/http"

// health — GET /api/health.
func health(w http.ResponseWriter, r *http.Request) {
	WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
