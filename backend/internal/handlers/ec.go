package handlers

import (
	"backend/internal/ec"
	"encoding/json"
	"net/http"
)

// ECGenerate — POST /api/ec/generate
func ECGenerate(w http.ResponseWriter, r *http.Request) {
	result, err := ec.Generate()
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}

type ecAttackRequest struct {
	Method string         `json:"method"`
	Curve  ec.CurveParams `json:"curve"`
	PubX   string         `json:"pubX"`
	PubY   string         `json:"pubY"`
}

// ECAttack — POST /api/ec/attack
func ECAttack(w http.ResponseWriter, r *http.Request) {
	var req ecAttackRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "неверный JSON")
		return
	}
	result, err := ec.Attack(req.Method, req.Curve, req.PubX, req.PubY)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}
