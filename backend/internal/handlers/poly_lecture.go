package handlers

import (
	"encoding/json"
	"net/http"

	"backend/internal/polynomial"
)

type polyOpRequest struct {
	A string `json:"a"`
	B string `json:"b,omitempty"`
	Q int    `json:"q"`
}

// PolyDegree — POST /api/polynomial/degree
func PolyDegree(w http.ResponseWriter, r *http.Request) {
	var req polyOpRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "неверный JSON")
		return
	}
	if req.Q < 2 {
		req.Q = 2
	}
	res, err := polynomial.DegreeInfo(req.A, req.Q)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// PolyAdd — POST /api/polynomial/add
func PolyAdd(w http.ResponseWriter, r *http.Request) {
	var req polyOpRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "неверный JSON")
		return
	}
	if req.Q < 2 {
		req.Q = 2
	}
	res, err := polynomial.AddPoly(req.A, req.B, req.Q)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// PolyMul — POST /api/polynomial/mul
func PolyMul(w http.ResponseWriter, r *http.Request) {
	var req polyOpRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "неверный JSON")
		return
	}
	if req.Q < 2 {
		req.Q = 2
	}
	res, err := polynomial.MulPoly(req.A, req.B, req.Q)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// PolyDiv — POST /api/polynomial/div
func PolyDiv(w http.ResponseWriter, r *http.Request) {
	var req polyOpRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "неверный JSON")
		return
	}
	if req.Q < 2 {
		req.Q = 2
	}
	res, err := polynomial.DivPoly(req.A, req.B, req.Q)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// PolyGCD — POST /api/polynomial/gcd
func PolyGCD(w http.ResponseWriter, r *http.Request) {
	var req polyOpRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "неверный JSON")
		return
	}
	if req.Q < 2 {
		req.Q = 2
	}
	res, err := polynomial.GCDPoly(req.A, req.B, req.Q)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// PolyInverse — POST /api/polynomial/inverse
func PolyInverse(w http.ResponseWriter, r *http.Request) {
	var req polyOpRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "неверный JSON")
		return
	}
	if req.Q < 2 {
		req.Q = 2
	}
	res, err := polynomial.InversePoly(req.A, req.B, req.Q)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}
