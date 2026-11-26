package handlers

import (
	"encoding/json"
	"net/http"

	"cryptography/internal/rsa"
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

type generateRequest struct {
	Bits int `json:"bits"`
	E    int `json:"e"` // опционально: 3 для атаки Хостада
}

type encryptRequest struct {
	Message string `json:"message"`
	N       string `json:"n"`
	E       string `json:"e"`
}

type decryptRequest struct {
	Ciphertext string `json:"ciphertext"`
	N          string `json:"n"`
	D          string `json:"d"`
}

type attackRequest struct {
	N          string `json:"n"`
	E          string `json:"e"`
	Ciphertext string `json:"ciphertext"`
	Method     string `json:"method"`
	// Для атаки Хостада (hastad):
	Moduli      []string `json:"moduli"`
	Ciphertexts []string `json:"ciphertexts"`
}

func RSAGenerate(w http.ResponseWriter, r *http.Request) {
	var req generateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		req.Bits = 64
	}
	if req.Bits == 0 {
		req.Bits = 64
	}

	var (
		result *rsa.KeyPair
		err    error
	)
	if req.E > 0 {
		result, err = rsa.GenerateWithE(req.Bits, req.E)
	} else {
		result, err = rsa.Generate(req.Bits)
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func RSAEncrypt(w http.ResponseWriter, r *http.Request) {
	var req encryptRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "неверный JSON")
		return
	}
	if req.Message == "" || req.N == "" || req.E == "" {
		writeError(w, http.StatusBadRequest, "нужны поля message, n, e")
		return
	}

	result, err := rsa.Encrypt(req.Message, req.N, req.E)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func RSADecrypt(w http.ResponseWriter, r *http.Request) {
	var req decryptRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "неверный JSON")
		return
	}
	if req.Ciphertext == "" || req.N == "" || req.D == "" {
		writeError(w, http.StatusBadRequest, "нужны поля ciphertext, n, d")
		return
	}

	result, err := rsa.Decrypt(req.Ciphertext, req.N, req.D)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func RSAAttack(w http.ResponseWriter, r *http.Request) {
	var req attackRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "неверный JSON")
		return
	}

	var (
		result *rsa.AttackResult
		err    error
	)

	switch req.Method {
	case "factor":
		result, err = rsa.AttackFactor(req.N, req.E, req.Ciphertext)
	case "fermat":
		result, err = rsa.AttackFermat(req.N, req.E, req.Ciphertext)
	case "hastad":
		if len(req.Moduli) == 0 || len(req.Ciphertexts) == 0 {
			writeError(w, http.StatusBadRequest,
				"для метода hastad нужны поля moduli[] и ciphertexts[] (и e)")
			return
		}
		result, err = rsa.AttackHastad(req.E, req.Moduli, req.Ciphertexts)
	default:
		writeError(w, http.StatusBadRequest, "method: factor | fermat | hastad")
		return
	}

	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}
