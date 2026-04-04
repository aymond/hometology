package main

import (
	"context"
	"html/template"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/aymond/hometology/internal/db"
	"github.com/aymond/hometology/internal/handlers"
)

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

	// Initialize schema and BaseOntology.
	if err := driver.InitSchema(context.Background()); err != nil {
		log.Fatalf("schema initialization failed: %v", err)
	}

	// Parse all templates.
	tmpl, err := template.ParseGlob(filepath.Join("templates", "*.html"))
	if err != nil {
		log.Fatalf("cannot parse templates: %v", err)
	}
	// Also parse partials.
	if _, err := tmpl.ParseGlob(filepath.Join("templates", "partials", "*.html")); err != nil {
		log.Fatalf("cannot parse partial templates: %v", err)
	}

	h := handlers.New(driver, tmpl)

	mux := http.NewServeMux()
	mux.HandleFunc("/", h.Index)
	mux.HandleFunc("/items", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			h.ListItems(w, r)
		case http.MethodPost:
			h.CreateItem(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("Hometology listening on :%s", port)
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
