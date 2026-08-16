package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"

	"radioscheduler/internal/service"
)

// Server HTTP API 服务器。
type Server struct {
	svc *service.Scheduler
}

// NewServer 创建新的 HTTP 服务器实例。
func NewServer(svc *service.Scheduler) *Server {
	return &Server{svc: svc}
}

// ServeHTTP 实现 http.Handler 接口。
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	switch {
	case r.Method == http.MethodGet && r.URL.Path == "/health":
		s.handleHealth(w, r)
	case r.Method == http.MethodPost && r.URL.Path == "/stations":
		s.handleRegisterStation(w, r)
	case r.Method == http.MethodGet && r.URL.Path == "/stations":
		s.handleListStations(w, r)
	case r.Method == http.MethodPost && r.URL.Path == "/callsigns":
		s.handleRegisterCallsign(w, r)
	case r.Method == http.MethodGet && r.URL.Path == "/callsigns":
		s.handleListCallsigns(w, r)
	case r.Method == http.MethodPost && r.URL.Path == "/shifts":
		s.handleCreateShift(w, r)
	case r.Method == http.MethodGet && r.URL.Path == "/occupancy":
		s.handleGetOccupancy(w, r)
	case strings.HasPrefix(r.URL.Path, "/shifts/") && r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/checkin"):
		s.handleCheckIn(w, r)
	case strings.HasPrefix(r.URL.Path, "/shifts/") && r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/end"):
		s.handleEndShift(w, r)
	default:
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "接口不存在"})
	}
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}
