package handlers

import (
	"encoding/json"
	"net/http"

	"cryptography/internal/nminus1"
)

type pollardRequest struct {
	N string `json:"n"`
	B int    `json:"b"`
}

type fermatRequest struct {
	N string `json:"n"`
	A string `json:"a"` // база, по умолчанию "2"
}

type pocklingtonRequest struct {
	N       string `json:"n"`
	Factors string `json:"factors"` // например "2,3,7" — простые делители n-1
}

// NMinus1Pollard — POST /api/nminus1/pollard  { "n": "...", "b": 100 }
func NMinus1Pollard(w http.ResponseWriter, r *http.Request) {
	var req pollardRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "неверный JSON")
		return
	}
	if req.B == 0 {
		req.B = 100
	}
	result, err := nminus1.PollardPMinus1(req.N, req.B)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// NMinus1Fermat — POST /api/nminus1/fermat  { "n": "...", "a": "2" }
func NMinus1Fermat(w http.ResponseWriter, r *http.Request) {
	var req fermatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "неверный JSON")
		return
	}
	if req.A == "" {
		req.A = "2"
	}
	result, err := nminus1.FermatTest(req.N, req.A)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// NMinus1Pocklington — POST /api/nminus1/pocklington  { "n": "...", "factors": "2,3" }
func NMinus1Pocklington(w http.ResponseWriter, r *http.Request) {
	var req pocklingtonRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "неверный JSON")
		return
	}
	result, err := nminus1.PocklingtonTest(req.N, req.Factors)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}
