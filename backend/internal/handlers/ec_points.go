package handlers

import (
	"encoding/json"
	"net/http"

	"backend/internal/ec"
)

type pointsRequest struct {
	Curve ec.CurveParams `json:"curve"`
}

// ECPoints — POST /api/ec/points
func ECPoints(w http.ResponseWriter, r *http.Request) {
	var req pointsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "неверный JSON")
		return
	}
	if req.Curve.P == "" {
		req.Curve = ec.CurveParams{P: "23", A: "1", B: "1", Gx: "1", Gy: "7", N: "28"}
	}
	res, err := ec.FindPoints(req.Curve)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}
