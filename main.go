package main

import (
	"fmt"
	"log"
	"manjo-payment/config"
	"manjo-payment/handlers"
	"manjo-payment/middlewares"
	"net/http"
)

func enableCors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*") // Semua origin
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func main() {
	config.ConnectDB()

	http.Handle("/api/v1/register", enableCors(handlers.RegisterHandler(config.DB)))
	http.Handle("/api/v1/login", enableCors(handlers.LoginHandler(config.DB)))

	protected := func(h http.HandlerFunc) http.Handler {
		return enableCors(middlewares.JWTAuthMiddleware(http.HandlerFunc(h)))
	}

	http.Handle("/api/v1/qr/generate", protected(handlers.GenerateQRHandler))
	http.Handle("/api/v1/qr/payment", protected(handlers.QRPaymentHandler))
	http.Handle("/api/v1/transactions", protected(handlers.GetAllTransactionsHandler))

	fmt.Println("🚀 Server running at :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
