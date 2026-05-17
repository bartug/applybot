// Package runs — orchestrates job-source fetching for a profile.
package runs

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/bartug/applybot/backend/internal/db"
	"github.com/bartug/applybot/backend/internal/models"
	"github.com/bartug/applybot/backend/internal/services/jobs"
)

type Service struct {
	runRepo     *db.RunRepo
	jobRepo     *db.JobRepo
	cvRepo      *db.CVRepo
	profileRepo *db.ProfileRepo
	registry    *jobs.SourceRegistry
}

func NewService(
	runRepo *db.RunRepo,
	jobRepo *db.JobRepo,
	cvRepo *db.CVRepo,
	profileRepo *db.ProfileRepo,
	registry *jobs.SourceRegistry,
) *Service {
	return &Service{
		runRepo:     runRepo,
		jobRepo:     jobRepo,
		cvRepo:      cvRepo,
		profileRepo: profileRepo,
		registry:    registry,
	}
}

// Start creates a Run row, dispatches fetch in background, returns immediately.
// Returns the created Run (pending status).
func (s *Service) Start(ctx context.Context, profileID int64, sources []string) (*models.Run, error) {
	prof, err := s.profileRepo.FindByID(ctx, profileID)
	if err != nil {
		return nil, fmt.Errorf("profile fetch: %w", err)
	}
	if prof == nil {
		return nil, fmt.Errorf("profile %d bulunamadı", profileID)
	}

	// Eğer sources boşsa registry'deki tüm kaynakları kullan
	if len(sources) == 0 {
		sources = s.registry.Names()
	}

	run := &models.Run{
		ProfileID: profileID,
		Sources:   sources,
	}
	if err := s.runRepo.Create(ctx, run); err != nil {
		return nil, err
	}

	// Background'da fetch et — context detach (request scope'a bağlı kalmasın)
	bgCtx := detachCtx(ctx)
	go func() {
		if err := s.fetchAll(bgCtx, run.ID, prof); err != nil {
			slog.Error("run fetch failed", "run_id", run.ID, "err", err)
			_ = s.runRepo.UpdateStatus(bgCtx, run.ID, models.RunStatusFailed, err.Error())
			return
		}
		_ = s.runRepo.UpdateStatus(bgCtx, run.ID, models.RunStatusDone, "")
	}()

	return run, nil
}

// fetchAll runs all source clients in parallel, normalizes, scores, persists.
func (s *Service) fetchAll(ctx context.Context, runID int64, prof *models.Profile) error {
	if err := s.runRepo.UpdateStatus(ctx, runID, models.RunStatusFetching, ""); err != nil {
		return err
	}

	// Profile → Query map
	keywords := append([]string{}, prof.MustHaveSkills...)
	keywords = append(keywords, prof.TargetRoles...)
	q := jobs.Query{
		Keywords:   keywords,
		Roles:      prof.TargetRoles,
		Locations:  prof.Locations,
		Languages:  prof.Languages,
		RemoteOnly: containsRemote(prof.Locations),
		Page:       1,
		PageSize:   50,
	}
	if prof.SalaryMin != nil {
		q.SalaryMin = *prof.SalaryMin
	}
	if prof.SalaryMax != nil {
		q.SalaryMax = *prof.SalaryMax
	}

	// CV skill'lerini al (pre-score için)
	var cvSkills []string
	if prof.CVID != nil {
		cv, err := s.cvRepo.FindByID(ctx, *prof.CVID)
		if err == nil && cv != nil && len(cv.ParsedJSON) > 0 {
			var parsed models.ParsedCV
			if json.Unmarshal(cv.ParsedJSON, &parsed) == nil {
				cvSkills = parsed.Skills
			}
		}
	}

	// Tüm source'ları paralel fetch et
	var wg sync.WaitGroup
	resultCh := make(chan []*models.Job, len(s.registry.Names()))
	errCh := make(chan error, len(s.registry.Names()))

	srcsToRun := pickSources(s.registry, runSources(s, runID, ctx))
	for _, src := range srcsToRun {
		wg.Add(1)
		go func(src jobs.Source) {
			defer wg.Done()
			start := time.Now()
			raw, err := src.Fetch(ctx, q)
			elapsed := time.Since(start)
			if err != nil {
				slog.Warn("source fetch failed", "source", src.Name(), "err", err)
				errCh <- fmt.Errorf("%s: %w", src.Name(), err)
				return
			}
			slog.Info("source fetched", "source", src.Name(), "count", len(raw), "elapsed", elapsed)

			converted := make([]*models.Job, 0, len(raw))
			for _, r := range raw {
				j := convertRawToModel(runID, r)
				score, matched := jobs.PreScore(r.Title+" "+r.Description, cvSkills, prof.MustHaveSkills, prof.NiceToHave)
				j.PreScore = &score
				j.Keywords = matched
				converted = append(converted, j)
			}
			resultCh <- converted
		}(src)
	}

	wg.Wait()
	close(resultCh)
	close(errCh)

	totalInserted := 0
	for batch := range resultCh {
		ins, err := s.jobRepo.BatchInsert(ctx, batch)
		if err != nil {
			slog.Error("job insert failed", "run_id", runID, "err", err)
			continue
		}
		totalInserted += ins
	}
	if err := s.runRepo.IncFetched(ctx, runID, totalInserted); err != nil {
		slog.Error("run inc fetched", "err", err)
	}

	// Tüm source'lar hata verdiyse run'ı failed yap
	errs := drainErrors(errCh)
	if totalInserted == 0 && len(errs) > 0 {
		return fmt.Errorf("all sources failed: %v", errs)
	}

	slog.Info("run fetch complete", "run_id", runID, "inserted", totalInserted, "errors", len(errs))
	return nil
}

// runSources reads the sources list saved on the run row.
func runSources(s *Service, runID int64, ctx context.Context) []string {
	r, err := s.runRepo.FindByID(ctx, runID)
	if err != nil || r == nil {
		return nil
	}
	return r.Sources
}

func pickSources(reg *jobs.SourceRegistry, names []string) []jobs.Source {
	if len(names) == 0 {
		// Tüm registered source'ları kullan
		out := make([]jobs.Source, 0)
		for _, n := range reg.Names() {
			if s, ok := reg.Get(n); ok {
				out = append(out, s)
			}
		}
		return out
	}
	out := make([]jobs.Source, 0, len(names))
	for _, n := range names {
		if s, ok := reg.Get(n); ok {
			out = append(out, s)
		}
	}
	return out
}

func convertRawToModel(runID int64, r jobs.RawJob) *models.Job {
	return &models.Job{
		RunID:        runID,
		Source:       r.Source,
		ExternalID:   r.ExternalID,
		Title:        r.Title,
		Company:      r.Company,
		Location:     r.Location,
		Remote:       r.Remote,
		Salary:       r.Salary,
		Language:     r.Language,
		Description:  r.Description,
		URL:          r.URL,
		ContactEmail: r.ContactEmail,
		PostedAt:     r.PostedAt,
		Raw:          r.Raw,
	}
}

func containsRemote(locations []string) bool {
	for _, l := range locations {
		l = stringFold(l)
		if l == "remote" || l == "anywhere" || l == "worldwide" {
			return true
		}
	}
	return false
}

func stringFold(s string) string {
	// minimal lowercase + trim
	out := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == ' ' && (i == 0 || i == len(s)-1) {
			continue
		}
		if c >= 'A' && c <= 'Z' {
			c = c + 32
		}
		out = append(out, c)
	}
	return string(out)
}

func drainErrors(ch <-chan error) []error {
	var out []error
	for e := range ch {
		out = append(out, e)
	}
	return out
}

// detachCtx — request context'ten ayrılmış background context.
// Request bittiği zaman fetch durmasın diye.
func detachCtx(_ context.Context) context.Context {
	// Daha sonra timeout eklenebilir
	return context.Background()
}
