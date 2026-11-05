package main

import (
	"log"
	"net/http"

	"cryptography/internal/handlers"
)

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func main() {
	mux := http.NewServeMux()

	// RSA
	mux.HandleFunc("POST /api/rsa/generate", handlers.RSAGenerate)
	mux.HandleFunc("POST /api/rsa/encrypt", handlers.RSAEncrypt)
	mux.HandleFunc("POST /api/rsa/decrypt", handlers.RSADecrypt)
	mux.HandleFunc("POST /api/rsa/attack", handlers.RSAAttack)

	// Эль-Гамаль
	mux.HandleFunc("POST /api/elgamal/generate", handlers.ElGamalGenerate)
	mux.HandleFunc("POST /api/elgamal/encrypt", handlers.ElGamalEncrypt)
	mux.HandleFunc("POST /api/elgamal/decrypt", handlers.ElGamalDecrypt)
	mux.HandleFunc("POST /api/elgamal/attack", handlers.ElGamalAttack)

	// Эллиптические кривые
	mux.HandleFunc("POST /api/ec/generate", handlers.ECGenerate)
	mux.HandleFunc("POST /api/ec/encrypt", handlers.ECEncrypt)
	mux.HandleFunc("POST /api/ec/decrypt", handlers.ECDecrypt)
	mux.HandleFunc("POST /api/ec/attack", handlers.ECAttack)

	// Многочлены
	mux.HandleFunc("POST /api/polynomial/generate", handlers.PolyGenerate)
	mux.HandleFunc("POST /api/polynomial/encrypt", handlers.PolyEncrypt)
	mux.HandleFunc("POST /api/polynomial/decrypt", handlers.PolyDecrypt)
	mux.HandleFunc("POST /api/polynomial/attack", handlers.PolyAttack)

	// Числа Мерсена
	mux.HandleFunc("POST /api/mersenne/compute", handlers.MersenneCompute)
	mux.HandleFunc("POST /api/mersenne/lucas-lehmer", handlers.MersenneLucasLehmer)
	mux.HandleFunc("GET /api/mersenne/known", handlers.MersenneKnown)

	// (n−1)-методы
	mux.HandleFunc("POST /api/nminus1/pollard", handlers.NMinus1Pollard)
	mux.HandleFunc("POST /api/nminus1/fermat", handlers.NMinus1Fermat)
	mux.HandleFunc("POST /api/nminus1/pocklington", handlers.NMinus1Pocklington)

	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})

	addr := ":8080"
	log.Printf("Crypto Lab backend listening on %s", addr)
	if err := http.ListenAndServe(addr, corsMiddleware(mux)); err != nil {
		log.Fatal(err)
	}
}
