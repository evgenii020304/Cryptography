package handlers

import (
	"encoding/json"
	"net/http"

	"cryptography/internal/polynomial"
)

type polyGenerateRequest struct {
	N int `json:"n"`
	Q int `json:"q"`
}

type polyEncryptRequest struct {
	Message string `json:"message"`
	N       int    `json:"n"`
	Q       int    `json:"q"`
	H       []int  `json:"h"`
}

type polyDecryptRequest struct {
	Cipher []int `json:"cipher"`
	N      int   `json:"n"`
	Q      int   `json:"q"`
	F      []int `json:"f"`
}

// PolyGenerate — POST /api/polynomial/generate
func PolyGenerate(w http.ResponseWriter, r *http.Request) {
	var req polyGenerateRequest
	_ = json.NewDecoder(r.Body).Decode(&req)
	// Учебные параметры: n=11 даёт ёмкость ~17 бит (короткие сообщения),
	// q=257 > 18·11+4 — шум при расшифровании не заворачивается.
	if req.N == 0 {
		req.N = 11
	}
	if req.Q == 0 {
		req.Q = 257
	}
	result, err := polynomial.Generate(req.N, req.Q)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// PolyEncrypt — POST /api/polynomial/encrypt
func PolyEncrypt(w http.ResponseWriter, r *http.Request) {
	var req polyEncryptRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "неверный JSON")
		return
	}
	result, err := polynomial.Encrypt(req.Message, req.N, req.Q, req.H)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// PolyDecrypt — POST /api/polynomial/decrypt
func PolyDecrypt(w http.ResponseWriter, r *http.Request) {
	var req polyDecryptRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "неверный JSON")
		return
	}
	result, err := polynomial.Decrypt(req.Cipher, req.N, req.Q, req.F)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}

type polyAttackRequest struct {
	Method string `json:"method"`
	N      int    `json:"n"`
	Q      int    `json:"q"`
	H      []int  `json:"h"`
	Cipher []int  `json:"cipher"`
	F      []int  `json:"f"`
}

// PolyAttack — POST /api/polynomial/attack
func PolyAttack(w http.ResponseWriter, r *http.Request) {
	var req polyAttackRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "неверный JSON")
		return
	}
	result, err := polynomial.Attack(req.Method, req.N, req.Q, req.H, req.Cipher, req.F, "")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}
