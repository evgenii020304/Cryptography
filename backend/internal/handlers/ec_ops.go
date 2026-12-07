package handlers

import (
	"encoding/json"
	"net/http"

	"backend/internal/ec"
)

type pointOpRequest struct {
	Curve ec.CurveParams `json:"curve"`
	X1    string         `json:"x1"`
	Y1    string         `json:"y1"`
	X2    string         `json:"x2,omitempty"`
	Y2    string         `json:"y2,omitempty"`
	K     string         `json:"k,omitempty"`
}

// ECPointAdd — POST /api/ec/add
func ECPointAdd(w http.ResponseWriter, r *http.Request) {
	var req pointOpRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "неверный JSON")
		return
	}
	result, err := ec.PointAddWithSteps(req.Curve, req.X1, req.Y1, req.X2, req.Y2)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// ECScalarMul — POST /api/ec/scalar
func ECScalarMul(w http.ResponseWriter, r *http.Request) {
	var req pointOpRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "неверный JSON")
		return
	}
	result, err := ec.ScalarMulWithSteps(req.Curve, req.K, req.X1, req.Y1)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}

type ecdhRequest struct {
	Curve ec.CurveParams `json:"curve"`
}

// ECECDH — POST /api/ec/ecdh
func ECECDH(w http.ResponseWriter, r *http.Request) {
	var req ecdhRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "неверный JSON")
		return
	}
	// Если кривая не передана — используем параметры по умолчанию
	if req.Curve.P == "" {
		req.Curve = ec.CurveParams{
			P: "23", A: "1", B: "1",
			Gx: "1", Gy: "7", N: "28",
		}
	}
	result, err := ec.ECDH(req.Curve)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}
