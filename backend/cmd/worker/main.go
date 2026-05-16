// applybot — Background worker
//
// Faz B-B1 iskeleti: sadece ayakta kalır + periyodik heartbeat loglar.
// Sonraki fazlarda:
//   - Redis queue tüket (run.create işlerini)
//   - Job source'larından ilan çek
//   - LLM ile match skoru hesapla
//   - Cover letter + CV uyarlama
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/bartug/applybot/backend/internal/config"
)

func main() {
	cfg := config.Load()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: cfg.LogLevel(),
	}))
	slog.SetDefault(logger)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigint := make(chan os.Signal, 1)
	signal.Notify(sigint, syscall.SIGINT, syscall.SIGTERM)

	slog.Info("worker started", "interval", "10s")

	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	heartbeats := 0
	for {
		select {
		case <-sigint:
			slog.Info("worker shutdown signal received")
			cancel()
			return
		case <-ticker.C:
			heartbeats++
			slog.Info("worker heartbeat", "count", heartbeats)
			// TODO B3+: poll Redis queue, dispatch jobs
		case <-ctx.Done():
			return
		}
	}
}
