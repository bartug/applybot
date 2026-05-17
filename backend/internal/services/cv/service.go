// Package cv handles resume file storage and parsing via Claude CLI.
package cv

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"

	"github.com/bartug/applybot/backend/internal/db"
	"github.com/bartug/applybot/backend/internal/llm"
	"github.com/bartug/applybot/backend/internal/models"
)

// MaxSize — yüklenebilecek max CV dosya boyutu (10MB).
const MaxSize = 10 << 20

// AllowedExtensions — kabul edilen uzantılar.
var AllowedExtensions = map[string]string{
	".pdf":  "application/pdf",
	".docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	".txt":  "text/plain",
	".md":   "text/markdown",
}

type Service struct {
	repo    *db.CVRepo
	llm     *llm.Client
	storage string // ./storage/cvs by default
}

func NewService(repo *db.CVRepo, llmClient *llm.Client, storageDir string) *Service {
	if storageDir == "" {
		storageDir = "./storage/cvs"
	}
	_ = os.MkdirAll(storageDir, 0o755)
	return &Service{repo: repo, llm: llmClient, storage: storageDir}
}

// SaveUpload persists the uploaded file and creates a pending CV row.
// Returns the CV (with id) or an existing one if a same-hash CV exists.
func (s *Service) SaveUpload(ctx context.Context, header *multipart.FileHeader) (*models.CV, error) {
	if header == nil {
		return nil, errors.New("file header nil")
	}
	if header.Size > MaxSize {
		return nil, fmt.Errorf("dosya çok büyük (%d bytes, max %d)", header.Size, MaxSize)
	}
	ext := strings.ToLower(filepath.Ext(header.Filename))
	mime, ok := AllowedExtensions[ext]
	if !ok {
		return nil, fmt.Errorf("desteklenmeyen uzantı: %s (allowed: pdf, docx, txt, md)", ext)
	}

	src, err := header.Open()
	if err != nil {
		return nil, fmt.Errorf("open upload: %w", err)
	}
	defer src.Close()

	// Hash + bytes
	hasher := sha256.New()
	buf, err := io.ReadAll(io.TeeReader(src, hasher))
	if err != nil {
		return nil, fmt.Errorf("read upload: %w", err)
	}
	hash := hex.EncodeToString(hasher.Sum(nil))

	// Aynı hash varsa dön
	if existing, err := s.repo.FindByHash(ctx, hash); err == nil && existing != nil {
		slog.Info("duplicate cv upload — returning existing", "id", existing.ID, "hash", hash[:12])
		return existing, nil
	}

	// Disk'e yaz: <storage>/<hash>.<ext>
	destName := hash + ext
	destPath := filepath.Join(s.storage, destName)
	if err := os.WriteFile(destPath, buf, 0o644); err != nil {
		return nil, fmt.Errorf("write file: %w", err)
	}

	cv := &models.CV{
		FileName: header.Filename,
		FilePath: destPath,
		FileHash: hash,
		FileSize: header.Size,
		MimeType: mime,
	}
	if err := s.repo.Insert(ctx, cv); err != nil {
		_ = os.Remove(destPath) // rollback
		return nil, fmt.Errorf("db insert: %w", err)
	}
	return cv, nil
}

// IngestFromDisk creates a CV row from a file already on disk (folder watcher path).
func (s *Service) IngestFromDisk(ctx context.Context, path string) (*models.CV, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if fi.Size() > MaxSize {
		return nil, fmt.Errorf("dosya çok büyük: %d", fi.Size())
	}

	ext := strings.ToLower(filepath.Ext(path))
	mime, ok := AllowedExtensions[ext]
	if !ok {
		return nil, fmt.Errorf("desteklenmeyen uzantı: %s", ext)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	hasher := sha256.New()
	hasher.Write(data)
	hash := hex.EncodeToString(hasher.Sum(nil))

	if existing, err := s.repo.FindByHash(ctx, hash); err == nil && existing != nil {
		return existing, nil
	}

	// Kopyala storage'a (idempotent yapı için)
	destPath := filepath.Join(s.storage, hash+ext)
	if destPath != path {
		if err := os.WriteFile(destPath, data, 0o644); err != nil {
			return nil, err
		}
	}

	cv := &models.CV{
		FileName: filepath.Base(path),
		FilePath: destPath,
		FileHash: hash,
		FileSize: fi.Size(),
		MimeType: mime,
	}
	if err := s.repo.Insert(ctx, cv); err != nil {
		return nil, err
	}
	return cv, nil
}

// Parse calls Claude to extract structured CV data from the saved file.
// Updates the cv row with parsed_json or parse_error.
func (s *Service) Parse(ctx context.Context, cvID int64) (*models.ParsedCV, error) {
	c, err := s.repo.FindByID(ctx, cvID)
	if err != nil {
		return nil, err
	}
	if c == nil {
		return nil, errors.New("cv not found")
	}

	prompt, err := buildParsePrompt(c.FilePath)
	if err != nil {
		_ = s.repo.UpdateParseFailed(ctx, cvID, err.Error())
		return nil, fmt.Errorf("build prompt: %w", err)
	}

	var parsed models.ParsedCV
	if err := s.llm.PromptJSON(ctx, prompt, &parsed); err != nil {
		_ = s.repo.UpdateParseFailed(ctx, cvID, err.Error())
		return nil, fmt.Errorf("claude parse: %w", err)
	}

	if err := s.repo.UpdateParsed(ctx, cvID, &parsed); err != nil {
		return nil, err
	}
	return &parsed, nil
}

// buildParsePrompt creates the Claude prompt for CV extraction.
// For PDF files, Claude Code can read the file via @-mention; we use absolute path.
func buildParsePrompt(filePath string) (string, error) {
	abs, err := filepath.Abs(filePath)
	if err != nil {
		return "", err
	}

	// Claude Code CLI'da `@path` syntax dosyayı okur (Claude'un kendi Read tool'u ile)
	var b strings.Builder
	b.WriteString("Read the resume file at this path: @" + abs + "\n\n")
	b.WriteString("Extract structured CV data from it. Output ONLY a valid JSON object (no markdown, no prose) matching this schema:\n")
	b.WriteString(`{
  "name": "Full Name",
  "email": "...",
  "phone": "...",
  "location": "City, Country",
  "summary": "1-2 sentences",
  "skills": ["skill1", "skill2", ...],
  "experience": [
    {
      "company": "...",
      "role": "...",
      "start_date": "YYYY-MM",
      "end_date": "YYYY-MM or present",
      "location": "...",
      "description": "1-3 sentences",
      "highlights": ["bullet1", "bullet2"]
    }
  ],
  "education": [
    {"school":"...", "degree":"...", "field":"...", "start_date":"YYYY", "end_date":"YYYY"}
  ],
  "languages": [{"name":"English", "level":"C1"}],
  "links": [{"type":"linkedin","url":"..."}]
}` + "\n\n")
	b.WriteString("Rules:\n")
	b.WriteString("- Use the EXACT key names from the schema above.\n")
	b.WriteString("- If a field is unknown, omit it (don't invent data).\n")
	b.WriteString("- Output a SINGLE JSON object only. No code fences, no commentary.\n")
	b.WriteString("- Skills should be specific (e.g. 'Go', 'PostgreSQL'), not categories.\n")

	return b.String(), nil
}
