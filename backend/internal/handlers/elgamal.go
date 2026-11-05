package handlers

import (
	"encoding/json"
	"net/http"

	"cryptography/internal/elgamal"
)

type elgamalGenerateRequest struct {
	Bits int `json:"bits"`
}

type elgamalEncryptRequest struct {
	Message string `json:"message"`
	P       string `json:"p"`
	G       string `json:"g"`
	Y       string `json:"y"`
}

type elgamalDecryptRequest struct {
	A string `json:"a"`
	B string `json:"b"`
	P string `json:"p"`
	X string `json:"x"`
}

// ElGamalGenerate — POST /api/elgamal/generate
func ElGamalGenerate(w http.ResponseWriter, r *http.Request) {
	var req elgamalGenerateRequest
	_ = json.NewDecoder(r.Body).Decode(&req)
	if req.Bits == 0 {
		req.Bits = 32
	}
	result, err := elgamal.Generate(req.Bits)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// ElGamalEncrypt — POST /api/elgamal/encrypt
func ElGamalEncrypt(w http.ResponseWriter, r *http.Request) {
	var req elgamalEncryptRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "неверный JSON")
		return
	}
	result, err := elgamal.Encrypt(req.Message, req.P, req.G, req.Y)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// ElGamalDecrypt — POST /api/elgamal/decrypt
func ElGamalDecrypt(w http.ResponseWriter, r *http.Request) {
	var req elgamalDecryptRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "неверный JSON")
		return
	}
	result, err := elgamal.Decrypt(req.A, req.B, req.P, req.X)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}

type elgamalAttackRequest struct {
	Method string `json:"method"`
	P      string `json:"p"`
	G      string `json:"g"`
	Y      string `json:"y"`
	A      string `json:"a"`
	B      string `json:"b"`
	A2     string `json:"a2"`
	B2     string `json:"b2"`
}

// ElGamalAttack — POST /api/elgamal/attack
func ElGamalAttack(w http.ResponseWriter, r *http.Request) {
	var req elgamalAttackRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "неверный JSON")
		return
	}
	result, err := elgamal.Attack(req.Method, req.P, req.G, req.Y, req.A, req.B, req.A2, req.B2)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}
