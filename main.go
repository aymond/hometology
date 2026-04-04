package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/aymond/hometology/internal/auth"
	"github.com/aymond/hometology/internal/db"
	"github.com/aymond/hometology/internal/handlers"
)

// enableCORS adds CORS headers to the response
func enableCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Tenant-ID")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	neo4jURI := getEnv("NEO4J_URI", "bolt://localhost:7687")
	neo4jUser := getEnv("NEO4J_USER", "neo4j")
	neo4jPass := getEnv("NEO4J_PASSWORD", "hometology")
	port := getEnv("PORT", "8080")

	// Connect to Neo4j.
	driver, err := db.New(neo4jURI, neo4jUser, neo4jPass)
	if err != nil {
		log.Fatalf("cannot connect to Neo4j: %v", err)
	}
	defer func() {
		if err := driver.Close(context.Background()); err != nil {
			log.Printf("error closing Neo4j driver: %v", err)
		}
	}()

	// Initialize schema capabilities.
	if err := driver.InitSchema(context.Background()); err != nil {
		log.Fatalf("schema initialization failed: %v", err)
	}

	h := handlers.New(driver)

	mux := http.NewServeMux()
	
	// Public API Endpoints
	mux.HandleFunc("/api/v1/auth/register", h.Register)
	mux.HandleFunc("/api/v1/auth/login", h.Login)

	// Protected Endpoints
	mux.Handle("/api/v1/profile", auth.RequireAuth(http.HandlerFunc(h.GetProfile)))
	mux.Handle("/api/v1/properties", auth.RequireAuth(http.HandlerFunc(h.Properties)))
	mux.Handle("/api/v1/locations", auth.RequireAuth(http.HandlerFunc(h.Locations)))
	mux.Handle("/api/v1/items", auth.RequireAuth(http.HandlerFunc(h.Items)))

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      enableCORS(mux),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("Hometology API listening on :%s", port)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
