// applybot — Background worker
//
// Faz B-B1+ iskelet: ayakta kalır + periyodik heartbeat loglar.
// Başlangıçta claude CLI health check yapar.
//
// Sonraki fazlarda:
//   - Redis queue tüket (run.fetch, match.score, materials.generate)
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
	"github.com/bartug/applybot/backend/internal/llm"
)

func main() {
	cfg := config.Load()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: cfg.LogLevel(),
	}))
	slog.SetDefault(logger)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Claude CLI health check — varsa logla, yoksa uyar ama crash etme
	llmClient := llm.NewClient(
		llm.WithThrottle(llm.NewThrottle(10, time.Minute)),
		llm.WithTimeout(120*time.Second),
	)
	if err := llmClient.HealthCheck(ctx); err != nil {
		slog.Warn("claude CLI unavailable — LLM features will be disabled", "err", err)
	} else {
		slog.Info("claude CLI ready", "throttle", "10/min")
	}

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
