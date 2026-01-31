package main

import (
	"net/http"
	"time"
	"encoding/json"

	"github.com/startup/fetcher/internal/api"
	"github.com/startup/fetcher/internal/config"
	"github.com/startup/fetcher/internal/fetcher"
	"github.com/startup/fetcher/internal/metrics"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func main() {
	// 1. Config
	cfg := config.LoadFromEnv()
	
	// Zerolog Setup
	// log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr}) // JSON is preferred for production
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix

	// 2. Session Manager
	sm, err := fetcher.NewSessionManager(cfg)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to initialize session manager")
	}
	defer sm.Close()

	// 3. Service & Handler
	svc := &fetcher.Service{Sessions: sm}
	handler := &api.FetchHandler{
		Service:          svc,
		Config:           cfg,
		ConcurrencyLimit: make(chan struct{}, cfg.MaxConcurrency),
	}

	mux := http.NewServeMux()
	mux.Handle("/fetch", handler)
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})
	
	mux.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(metrics.Snapshot())
	})

	// 4. Server
	server := &http.Server{
		Addr:         cfg.ListenPort,
		Handler:      mux,
		ReadTimeout:  5 * time.Second, // Request read timeout (upload)
		WriteTimeout: 0,               // Infinite write timeout to allow long streaming downloads
		IdleTimeout:  cfg.IdleConnTimeout,
	}

	log.Info().Str("addr", cfg.ListenPort).Msg("Starting Production Go Fetcher")
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal().Err(err).Msg("Server failed")
	}
}
