package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"modbaselib/internal/api"
	"modbaselib/internal/config"
	"modbaselib/internal/db"
	"modbaselib/internal/repository"
	"modbaselib/internal/seed"
)

func main() {
	cfg := config.Load()

	conn, err := db.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("[FATAL] Failed to initialize SQLite database at %s: %v", cfg.DBPath, err)
	}
	defer conn.Close()

	repo := repository.New(conn)
	if err := seed.EnsureSeedData(repo); err != nil {
		log.Fatalf("[FATAL] Failed to seed baseline library: %v", err)
	}

	mux := http.NewServeMux()
	h := api.NewHandler(repo)
	h.RegisterRoutes(mux)

	// Serve pure HTML + Vue 3 frontend from cfg.WebDir
	fs := http.FileServer(http.Dir(cfg.WebDir))
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.ServeFile(w, r, filepath.Join(cfg.WebDir, "index.html"))
			return
		}
		target := filepath.Join(cfg.WebDir, filepath.Clean(r.URL.Path))
		if _, err := os.Stat(target); err == nil {
			fs.ServeHTTP(w, r)
			return
		}
		http.ServeFile(w, r, filepath.Join(cfg.WebDir, "index.html"))
	})

	logged := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		if len(r.URL.Path) >= 5 && r.URL.Path[:5] == "/api/" {
			w.Header().Set("Cache-Control", "no-store")
		} else {
			w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		mux.ServeHTTP(w, r)
		log.Printf("[HTTP] %s %s (%s)", r.Method, r.URL.Path, time.Since(start).Round(time.Millisecond))
	})

	srv := &http.Server{
		Addr:              cfg.ListenAddr,
		Handler:           logged,
		ReadHeaderTimeout: 10 * time.Second,
	}

	log.Printf("[INFO] ModBaseLib Ascend Inference Baseline System listening on http://localhost%s (db=%s, web=%s)",
		cfg.ListenAddr, cfg.DBPath, cfg.WebDir)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("[FATAL] HTTP server terminated: %v", err)
	}
}
