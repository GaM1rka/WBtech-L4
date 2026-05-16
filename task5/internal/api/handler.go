package api

import (
	"encoding/json"
	"net/http"
)

type Handler struct{}

type sumRequest struct {
	Numbers []int `json:"numbers"`
}

type sumResponse struct {
	Result int `json:"result"`
	Count  int `json:"count"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func (h Handler) Health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h Handler) Sum(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, errorResponse{Error: "method not allowed"})
		return
	}

	var req sumRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid json"})
		return
	}

	result := 0
	for _, number := range req.Numbers {
		result += number
	}

	writeJSON(w, http.StatusOK, sumResponse{
		Result: result,
		Count:  len(req.Numbers),
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
