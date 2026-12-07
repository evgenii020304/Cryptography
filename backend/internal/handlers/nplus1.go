package handlers

import (
	"encoding/json"
	"net/http"

	"backend/internal/nplus1"
)

type pollardPlusRequest struct {
	N string `json:"n"`
	B int    `json:"b"`
}

type lucasRequest struct {
	N       string `json:"n"`
	Factors string `json:"factors"` // простые делители n+1 через запятую
}

// NPlus1Pollard — POST /api/nplus1/pollard  { "n": "...", "b": 100 }
func NPlus1Pollard(w http.ResponseWriter, r *http.Request) {
	var req pollardPlusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "неверный JSON")
		return
	}
	if req.B == 0 {
		req.B = 100
	}
	result, err := nplus1.PollardPPlus1(req.N, req.B)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// NPlus1Lucas — POST /api/nplus1/lucas  { "n": "...", "factors": "2,3" }
func NPlus1Lucas(w http.ResponseWriter, r *http.Request) {
	var req lucasRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "неверный JSON")
		return
	}
	result, err := nplus1.LucasTest(req.N, req.Factors)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}
