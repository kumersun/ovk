package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"ovk-test/internal/db"
	"ovk-test/internal/handler"
	"ovk-test/internal/middleware"
	"ovk-test/internal/repository"
	"ovk-test/internal/service"
)

func main() {
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	corsOrigin := os.Getenv("CORS_ORIGIN")
	if corsOrigin == "" {
		corsOrigin = "http://localhost:3000"
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Fatal("JWT_SECRET is required")
	}

	ctx := context.Background()
	pool, err := db.Connect(ctx, databaseURL)
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer pool.Close()

	userRepo := repository.NewUserRepository(pool)
	guestRepo := repository.NewGuestRepository(pool)

	tokens := service.NewTokenManager(jwtSecret, 24*time.Hour)
	authService := service.NewAuthService(userRepo, tokens)
	guestService := service.NewGuestService(guestRepo)

	authHandler := handler.NewAuthHandler(authService)
	guestHandler := handler.NewGuestHandler(guestService)
	requireAuth := middleware.Auth(tokens)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	mux.HandleFunc("POST /auth/register", authHandler.Register)
	mux.HandleFunc("POST /auth/login", authHandler.Login)
	mux.Handle("GET /me", requireAuth(http.HandlerFunc(authHandler.Me)))

	mux.Handle("GET /guests", requireAuth(http.HandlerFunc(guestHandler.List)))
	mux.Handle("POST /guests", requireAuth(http.HandlerFunc(guestHandler.Create)))
	mux.Handle("GET /guests/{id}", requireAuth(http.HandlerFunc(guestHandler.Get)))
	mux.Handle("PUT /guests/{id}", requireAuth(http.HandlerFunc(guestHandler.Update)))
	mux.Handle("DELETE /guests/{id}", requireAuth(http.HandlerFunc(guestHandler.Delete)))

	root := withCORS(corsOrigin, mux)

	addr := ":" + port
	log.Printf("api listening on %s", addr)
	if err := http.ListenAndServe(addr, root); err != nil {
		log.Fatal(err)
	}
}

func withCORS(origin string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
