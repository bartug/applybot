// Package llm — Claude Code CLI subprocess wrapper.
//
// Why CLI instead of Anthropic API:
//   - Kullanıcının Claude Max planından "yer" — sıfır ek maliyet
//   - API key gerektirmez (OAuth via ~/.claude config)
//   - Subprocess çağrısı = stabil, dependency yok
//
// Constraint: Bu paket içeren binary, CLAUDECODE env var'ı SET edilmemiş
// bir terminal'den çalıştırılmalı (yoksa nested session koruması bloke eder).
package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"time"
)

// Client wraps the `claude` CLI invocation.
type Client struct {
	binary   string         // çoğunlukla "claude"
	model    string         // opsiyonel: "--model claude-sonnet-4-5"
	throttle *Throttle      // rate limit (default 10/min)
	timeout  time.Duration  // default 120s
	systemPrompt string     // opsiyonel: her çağrıda eklenecek
}

// Option configures Client at construction time.
type Option func(*Client)

func WithModel(m string) Option       { return func(c *Client) { c.model = m } }
func WithThrottle(t *Throttle) Option { return func(c *Client) { c.throttle = t } }
func WithTimeout(d time.Duration) Option {
	return func(c *Client) { c.timeout = d }
}
func WithSystemPrompt(s string) Option {
	return func(c *Client) { c.systemPrompt = s }
}

// NewClient builds a Client. Throttle defaults to 10 req/min, timeout 120s.
func NewClient(opts ...Option) *Client {
	c := &Client{
		binary:   "claude",
		throttle: NewThrottle(10, time.Minute),
		timeout:  120 * time.Second,
	}
	for _, o := range opts {
		o(c)
	}
	return c
}

// claudeJSONResult mirrors the shape of `claude -p --output-format=json` output.
// (Best-effort — Claude Code CLI'ın resmî şeması versiyonlar arası değişebilir.)
type claudeJSONResult struct {
	Type        string  `json:"type"`
	Subtype     string  `json:"subtype"`
	Result      string  `json:"result"`
	IsError     bool    `json:"is_error"`
	NumTurns    int     `json:"num_turns"`
	SessionID   string  `json:"session_id"`
	TotalCostUSD float64 `json:"total_cost_usd,omitempty"`
	DurationMS  int     `json:"duration_ms"`
}

// Prompt sends `prompt` to Claude and returns the textual result.
// Honors context cancellation, throttle, and timeout.
func (c *Client) Prompt(ctx context.Context, prompt string) (string, error) {
	if err := c.throttle.Wait(ctx); err != nil {
		return "", fmt.Errorf("throttle: %w", err)
	}

	cctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	args := []string{"-p", "--output-format", "json"}
	if c.model != "" {
		args = append(args, "--model", c.model)
	}
	if c.systemPrompt != "" {
		args = append(args, "--append-system-prompt", c.systemPrompt)
	}

	cmd := exec.CommandContext(cctx, c.binary, args...)

	// Prompt'u stdin'den ver (uzun prompt'lar shell escaping sorunu yaratmasın)
	cmd.Stdin = bytes.NewBufferString(prompt)

	// CLAUDECODE env varsa filtrele — nested session bloke etmesin
	cmd.Env = filterClaudeCodeEnv(os.Environ())

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	start := time.Now()
	err := cmd.Run()
	dur := time.Since(start)

	if err != nil {
		slog.Error("claude CLI failed",
			"err", err,
			"stderr", truncate(stderr.String(), 500),
			"duration", dur,
		)
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return "", fmt.Errorf("claude exit %d: %s", exitErr.ExitCode(), truncate(stderr.String(), 200))
		}
		return "", fmt.Errorf("claude exec: %w", err)
	}

	out := stdout.Bytes()
	if len(out) == 0 {
		return "", errors.New("claude returned empty output")
	}

	var r claudeJSONResult
	if jerr := json.Unmarshal(out, &r); jerr != nil {
		// Bazı sürümler düz text dönebilir — fallback
		return string(bytes.TrimSpace(out)), nil
	}
	if r.IsError {
		return "", fmt.Errorf("claude reported error: %s", r.Result)
	}

	slog.Debug("claude call",
		"duration_ms", r.DurationMS,
		"turns", r.NumTurns,
		"cost_usd", r.TotalCostUSD,
		"session", r.SessionID,
	)
	return r.Result, nil
}

// PromptJSON sends a prompt and unmarshals the result into v.
// Useful when prompt instructs Claude to output JSON.
func (c *Client) PromptJSON(ctx context.Context, prompt string, v any) error {
	out, err := c.Prompt(ctx, prompt)
	if err != nil {
		return err
	}
	// Claude bazen markdown code fence içine sarar — extract et
	out = extractJSON(out)
	return json.Unmarshal([]byte(out), v)
}

// HealthCheck verifies the CLI is available and responds.
// Returns nil on success.
func (c *Client) HealthCheck(ctx context.Context) error {
	// "which claude" benzeri kontrol
	_, err := exec.LookPath(c.binary)
	if err != nil {
		return fmt.Errorf("claude binary not found in PATH: %w", err)
	}

	// version sorgulamak çok hızlı (LLM çağrısı değil)
	cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(cctx, c.binary, "--version")
	cmd.Env = filterClaudeCodeEnv(os.Environ())
	out, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("claude --version: %w", err)
	}
	_ = io.Discard // placeholder
	slog.Info("claude CLI ok", "version", truncate(string(bytes.TrimSpace(out)), 80))
	return nil
}

// filterClaudeCodeEnv removes CLAUDECODE* env vars to avoid nested-session block.
func filterClaudeCodeEnv(env []string) []string {
	out := make([]string, 0, len(env))
	for _, kv := range env {
		if len(kv) >= 11 && kv[:11] == "CLAUDECODE=" {
			continue
		}
		if len(kv) >= 16 && kv[:16] == "CLAUDE_CODE_SSE=" {
			continue
		}
		out = append(out, kv)
	}
	return out
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

// extractJSON pulls JSON out of a string that may contain markdown code fences.
func extractJSON(s string) string {
	s = string(bytes.TrimSpace([]byte(s)))
	// find first { and last }
	start := -1
	end := -1
	for i, r := range s {
		if r == '{' {
			start = i
			break
		}
	}
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] == '}' {
			end = i
			break
		}
	}
	if start >= 0 && end > start {
		return s[start : end+1]
	}
	return s
}
