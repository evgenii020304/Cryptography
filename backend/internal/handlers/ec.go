package handlers

import (
	"encoding/json"
	"net/http"

	"cryptography/internal/ec"
)

type ecEncryptRequest struct {
	Message string         `json:"message"`
	Curve   ec.CurveParams `json:"curve"`
	PubX    string         `json:"pubX"`
	PubY    string         `json:"pubY"`
}

type ecDecryptRequest struct {
	C1X   string         `json:"c1x"`
	C1Y   string         `json:"c1y"`
	C2X   string         `json:"c2x"`
	C2Y   string         `json:"c2y"`
	Curve ec.CurveParams `json:"curve"`
	Priv  string         `json:"priv"`
}

// ECGenerate — POST /api/ec/generate
func ECGenerate(w http.ResponseWriter, r *http.Request) {
	result, err := ec.Generate()
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// ECEncrypt — POST /api/ec/encrypt
func ECEncrypt(w http.ResponseWriter, r *http.Request) {
	var req ecEncryptRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "неверный JSON")
		return
	}
	result, err := ec.Encrypt(req.Message, req.Curve, req.PubX, req.PubY)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// ECDecrypt — POST /api/ec/decrypt
func ECDecrypt(w http.ResponseWriter, r *http.Request) {
	var req ecDecryptRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "неверный JSON")
		return
	}
	result, err := ec.Decrypt(req.C1X, req.C1Y, req.C2X, req.C2Y, req.Curve, req.Priv)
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
