package httpapi

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"radioscheduler/internal/service"
)

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleRegisterStation(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	st, err := s.svc.RegisterStation(req.Name)
	if err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusCreated, st)
}

func (s *Server) handleListStations(w http.ResponseWriter, r *http.Request) {
	stations := s.svc.ListStations()
	writeJSON(w, http.StatusOK, stations)
}

func (s *Server) handleRegisterCallsign(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	cs, err := s.svc.RegisterCallsign(req.Name)
	if err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusCreated, cs)
}

func (s *Server) handleListCallsigns(w http.ResponseWriter, r *http.Request) {
	callsigns := s.svc.ListCallsigns()
	writeJSON(w, http.StatusOK, callsigns)
}

func (s *Server) handleCreateShift(w http.ResponseWriter, r *http.Request) {
	var req struct {
		StationID  string `json:"station_id"`
		CallsignID string `json:"callsign_id"`
		Start      string `json:"start"`
		End        string `json:"end"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	start, err := time.Parse(time.RFC3339, req.Start)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	end, err := time.Parse(time.RFC3339, req.End)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	sh, err := s.svc.CreateShift(req.StationID, req.CallsignID, start, end)
	if err != nil {
		status := http.StatusInternalServerError
		switch err {
		case service.ErrOverlap:
			status = http.StatusConflict
		case service.ErrStationNotFound, service.ErrCallsignNotFound:
			status = http.StatusNotFound
		case service.ErrInvalidTimeRange:
			status = http.StatusBadRequest
		}
		writeError(w, status, err)
		return
	}
	writeJSON(w, http.StatusCreated, sh)
}

func (s *Server) handleCheckIn(w http.ResponseWriter, r *http.Request) {
	idStr := extractShiftID(r.URL.Path, "/checkin")
	if idStr == "" {
		writeError(w, http.StatusBadRequest, service.ErrShiftNotFound)
		return
	}
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var req struct {
		Time string `json:"time"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	checkTime := time.Now()
	if req.Time != "" {
		checkTime, err = time.Parse(time.RFC3339, req.Time)
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
	}
	sh, err := s.svc.CheckIn(id, checkTime)
	if err != nil {
		status := http.StatusInternalServerError
		switch err {
		case service.ErrShiftNotFound:
			status = http.StatusNotFound
		case service.ErrCheckInNotAllowed, service.ErrShiftEnded:
			status = http.StatusBadRequest
		}
		writeError(w, status, err)
		return
	}
	writeJSON(w, http.StatusOK, sh)
}

func (s *Server) handleEndShift(w http.ResponseWriter, r *http.Request) {
	idStr := extractShiftID(r.URL.Path, "/end")
	if idStr == "" {
		writeError(w, http.StatusBadRequest, service.ErrShiftNotFound)
		return
	}
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var req struct {
		Time string `json:"time"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	endTime := time.Now()
	if req.Time != "" {
		endTime, err = time.Parse(time.RFC3339, req.Time)
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
	}
	sh, err := s.svc.EndShift(id, endTime)
	if err != nil {
		status := http.StatusInternalServerError
		switch err {
		case service.ErrShiftNotFound:
			status = http.StatusNotFound
		case service.ErrEndTimeInvalid, service.ErrShiftEnded:
			status = http.StatusBadRequest
		}
		writeError(w, status, err)
		return
	}
	writeJSON(w, http.StatusOK, sh)
}

func (s *Server) handleGetOccupancy(w http.ResponseWriter, r *http.Request) {
	callsignID := r.URL.Query().Get("callsign_id")
	if callsignID == "" {
		writeError(w, http.StatusBadRequest, service.ErrCallsignNotFound)
		return
	}
	fromStr := r.URL.Query().Get("from")
	toStr := r.URL.Query().Get("to")
	var fromPtr, toPtr *time.Time
	var err error
	if fromStr != "" {
		from, err := time.Parse(time.RFC3339, fromStr)
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		fromPtr = &from
	}
	if toStr != "" {
		to, err := time.Parse(time.RFC3339, toStr)
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		toPtr = &to
	}
	shifts, err := s.svc.GetOccupancy(callsignID, fromPtr, toPtr)
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	writeJSON(w, http.StatusOK, shifts)
}

func extractShiftID(path, suffix string) string {
	trimmed := strings.TrimSuffix(path, suffix)
	parts := strings.Split(trimmed, "/")
	if len(parts) < 2 {
		return ""
	}
	return parts[len(parts)-1]
}
