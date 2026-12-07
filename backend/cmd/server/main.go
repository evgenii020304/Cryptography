package main

import (
	"backend/internal/handlers"
	"log"
	"net/http"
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

	// Эллиптические кривые (арифметика точек + ECDH)
	mux.HandleFunc("POST /api/ec/generate", handlers.ECGenerate)
	mux.HandleFunc("POST /api/ec/add", handlers.ECPointAdd)
	mux.HandleFunc("POST /api/ec/scalar", handlers.ECScalarMul)
	mux.HandleFunc("POST /api/ec/ecdh", handlers.ECECDH)
	mux.HandleFunc("POST /api/ec/points", handlers.ECPoints)
	mux.HandleFunc("POST /api/ec/attack", handlers.ECAttack)

	// Многочлены
	mux.HandleFunc("POST /api/polynomial/degree", handlers.PolyDegree)
	mux.HandleFunc("POST /api/polynomial/add", handlers.PolyAdd)
	mux.HandleFunc("POST /api/polynomial/mul", handlers.PolyMul)
	mux.HandleFunc("POST /api/polynomial/div", handlers.PolyDiv)
	mux.HandleFunc("POST /api/polynomial/gcd", handlers.PolyGCD)
	mux.HandleFunc("POST /api/polynomial/inverse", handlers.PolyInverse)
	mux.HandleFunc("POST /api/polynomial/generate", handlers.PolyGenerate)
	mux.HandleFunc("POST /api/polynomial/encrypt", handlers.PolyEncrypt)
	mux.HandleFunc("POST /api/polynomial/decrypt", handlers.PolyDecrypt)
	mux.HandleFunc("POST /api/polynomial/attack", handlers.PolyAttack)

	// Числа Мерсена
	mux.HandleFunc("POST /api/mersenne/compute", handlers.MersenneCompute)
	mux.HandleFunc("POST /api/mersenne/lucas-lehmer", handlers.MersenneLucasLehmer)
	mux.HandleFunc("GET /api/mersenne/known", handlers.MersenneKnown)

	// (n+1)-методы (последовательности Люка)
	mux.HandleFunc("POST /api/nplus1/pollard", handlers.NPlus1Pollard)
	mux.HandleFunc("POST /api/nplus1/lucas", handlers.NPlus1Lucas)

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
