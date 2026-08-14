package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"text-processor/internal/config"
	"text-processor/internal/handler"
	"text-processor/internal/processor"
	"text-processor/internal/storage"
	"text-processor/pkg/logger"
)

type Server struct {
	cfg        *config.Config
	httpServer *http.Server
	history    *storage.HistoryStore
	transform  *processor.TransformProcessor
	statsProc  *processor.StatsProcessor
	validator  *processor.Validator
	analyzer   *processor.TextAnalyzer
	shutdown   chan struct{}
	wg         sync.WaitGroup
	mu         sync.Mutex
	running    bool
}

func NewServer(cfg *config.Config) *Server {
	historyStore := storage.NewHistoryStore(cfg.MaxHistory)
	transformProc := processor.NewTransformProcessor()
	statsProcessor := processor.NewStatsProcessor()
	val := processor.NewValidator()
	analyzer := processor.NewTextAnalyzer()

	return &Server{
		cfg:       cfg,
		history:   historyStore,
		transform: transformProc,
		statsProc: statsProcessor,
		validator: val,
		analyzer:  analyzer,
		shutdown:  make(chan struct{}),
	}
}

func (s *Server) Start() error {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return fmt.Errorf("server is already running")
	}
	s.running = true
	s.mu.Unlock()

	mux := s.setupRoutes()

	s.httpServer = &http.Server{
		Addr:         s.cfg.Address(),
		Handler:      mux,
		ReadTimeout:  s.cfg.ReadTimeout,
		WriteTimeout: s.cfg.WriteTimeout,
		IdleTimeout:  s.cfg.IdleTimeout,
	}

	logger.Info("Starting Text Processor server on %s", s.cfg.Address())
	logger.Info("Configuration: %s", s.cfg.String())

	s.wg.Add(1)
	go s.backgroundTask()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	errCh := make(chan error, 1)
	go func() {
		if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
	}()

	select {
	case sig := <-sigCh:
		logger.Info("Received signal %v, initiating graceful shutdown...", sig)
		return s.Shutdown()
	case err := <-errCh:
		logger.Error("Server error: %v", err)
		return err
	}
}

func (s *Server) Shutdown() error {
	logger.Info("Shutting down server (timeout: %v)...", s.cfg.ShutdownTimeout)

	ctx, cancel := context.WithTimeout(context.Background(), s.cfg.ShutdownTimeout)
	defer cancel()

	if s.httpServer != nil {
		if err := s.httpServer.Shutdown(ctx); err != nil {
			logger.Error("HTTP server shutdown error: %v", err)
		}
	}

	close(s.shutdown)

	done := make(chan struct{})
	go func() {
		s.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		logger.Info("All background tasks completed")
	case <-time.After(s.cfg.ShutdownTimeout):
		logger.Warn("Timeout waiting for background tasks, forcing exit")
	}

	if s.cfg.EnableSnapshot {
		if err := s.history.SaveSnapshot(s.cfg.SnapshotFile); err != nil {
			logger.Error("Failed to save snapshot: %v", err)
		} else {
			logger.Info("Snapshot saved to %s", s.cfg.SnapshotFile)
		}
	}

	s.mu.Lock()
	s.running = false
	s.mu.Unlock()

	logger.Info("Server stopped")
	return nil
}

func (s *Server) setupRoutes() http.Handler {
	mux := http.NewServeMux()

	transformHandler := handler.NewTransformHandler(s.transform, s.history)
	statsHandler := handler.NewStatsHandler(s.statsProc, s.history)
	validateHandler := handler.NewValidateHandler(s.validator, s.history)
	historyHandler := handler.NewHistoryHandler(s.history)
	historyAdvanced := handler.NewHistoryHandlerAdvanced(s.history)
	textStatsHandler := handler.NewTextStatsHandler(s.analyzer, s.history)
	multiValHandler := handler.NewMultiValidatorHandler(s.validator, s.history)

	mux.HandleFunc("/transform", transformHandler.ServeHTTP)
	mux.HandleFunc("/stats", statsHandler.ServeHTTP)
	mux.HandleFunc("/stats/analyze", textStatsHandler.HandleAnalyze)
	mux.HandleFunc("/validate", validateHandler.ServeHTTP)
	mux.HandleFunc("/validate/all", multiValHandler.HandleValidateAll)
	mux.HandleFunc("/history", historyHandler.HandleHistory)
	mux.HandleFunc("/history/stats", historyHandler.HandleGlobalStats)
	mux.HandleFunc("/history/snapshot", historyAdvanced.HandleSnapshot)
	mux.HandleFunc("/history/load", historyAdvanced.HandleLoadSnapshot)
	mux.HandleFunc("/history/clear", historyAdvanced.HandleClearHistory)
	mux.HandleFunc("/health", s.handleHealth)
	mux.HandleFunc("/ready", s.handleReady)

	return s.withMiddleware(mux)
}

func (s *Server) withMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				logger.Error("Handler panic: %v", rec)
				panicMsg := fmt.Sprintf("%v", rec)
				if strings.Contains(panicMsg, "invalid UTF-8") {
					logger.Error("Fatal: invalid UTF-8 detected, crashing server")
					os.Exit(1)
				}
				panic(rec)
			}
		}()

		start := time.Now()
		s.mu.Lock()
		running := s.running
		s.mu.Unlock()

		if !running && r.Method != http.MethodGet {
			writeServiceUnavailable(w)
			return
		}

		next.ServeHTTP(w, r)

		duration := time.Since(start)
		logger.Debug("%s %s completed in %v", r.Method, r.URL.Path, duration)
	})
}

func (s *Server) backgroundTask() {
	defer s.wg.Done()
	logger.Info("Background task started (interval: %v)", s.cfg.BackgroundInterval)

	ticker := time.NewTicker(s.cfg.BackgroundInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			s.runBackgroundComputation()
		case <-s.shutdown:
			logger.Info("Background task stopping")
			return
		}
	}
}

func (s *Server) runBackgroundComputation() {
	stats := s.history.GetGlobalStats()
	s.history.UpdateBackgroundStats()

	avgStats := make(map[string]int64)
	for op, opStats := range stats.Operations {
		avgStats[op] = opStats.AvgMs
	}

	if logger.Default().IsDebug() {
		for op, avg := range avgStats {
			logger.Debug("Background: op=%s, avg_ms=%d", op, avg)
		}
	}

	logger.Info("Background computation completed: %d operations tracked, %d total requests",
		len(avgStats), stats.TotalRequests)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"status":  "ok",
		"service": "text-processor",
		"time":    time.Now().Format(time.RFC3339),
	})
}

func (s *Server) handleReady(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	running := s.running
	s.mu.Unlock()

	if !running {
		writeJSON(w, http.StatusServiceUnavailable, map[string]interface{}{
			"status": "not_ready",
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"status":    "ready",
		"endpoint":  s.cfg.Address(),
		"history_cnt": s.history.GetRecordCount(),
	})
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		logger.Error("Failed to write JSON: %v", err)
	}
}

func writeServiceUnavailable(w http.ResponseWriter) {
	writeJSON(w, http.StatusServiceUnavailable, map[string]interface{}{
		"error":   "service unavailable",
		"message": "server is shutting down and not accepting new requests",
	})
}

type ServerOption func(*Server)

func WithConfig(cfg *config.Config) ServerOption {
	return func(s *Server) {
		s.cfg = cfg
	}
}

func WithCustomHistory(maxSize int) ServerOption {
	return func(s *Server) {
		s.history = storage.NewHistoryStore(maxSize)
	}
}

func NewServerWithOptions(cfg *config.Config, opts ...ServerOption) *Server {
	s := NewServer(cfg)
	for _, opt := range opts {
		opt(s)
	}
	return s
}