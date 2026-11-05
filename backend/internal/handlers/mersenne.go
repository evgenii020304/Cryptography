package handlers

import (
	"encoding/json"
	"net/http"

	"cryptography/internal/mersenne"
)

type mersennePRequest struct {
	P int `json:"p"`
}

// MersenneCompute — POST /api/mersenne/compute  { "p": 13 }
func MersenneCompute(w http.ResponseWriter, r *http.Request) {
	var req mersennePRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "неверный JSON")
		return
	}
	result, err := mersenne.Compute(req.P)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// MersenneLucasLehmer — POST /api/mersenne/lucas-lehmer  { "p": 13 }
func MersenneLucasLehmer(w http.ResponseWriter, r *http.Request) {
	var req mersennePRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "неверный JSON")
		return
	}
	result, err := mersenne.LucasLehmer(req.P)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// MersenneKnown — GET /api/mersenne/known
func MersenneKnown(w http.ResponseWriter, r *http.Request) {
	result, err := mersenne.KnownExponents()
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}
