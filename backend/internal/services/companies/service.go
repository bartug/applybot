// Package companies — Claude-powered company discovery + cold outreach.
package companies

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/bartug/applybot/backend/internal/db"
	"github.com/bartug/applybot/backend/internal/llm"
	"github.com/bartug/applybot/backend/internal/models"
)

type Service struct {
	disc     *db.DiscoveryRunRepo
	companies *db.CompanyRepo
	outreach *db.OutreachRepo
	profiles *db.ProfileRepo
	cvs      *db.CVRepo
	llm      *llm.Client
}

func NewService(
	disc *db.DiscoveryRunRepo,
	companies *db.CompanyRepo,
	outreach *db.OutreachRepo,
	profiles *db.ProfileRepo,
	cvs *db.CVRepo,
	llmClient *llm.Client,
) *Service {
	return &Service{
		disc:      disc,
		companies: companies,
		outreach:  outreach,
		profiles:  profiles,
		cvs:       cvs,
		llm:       llmClient,
	}
}

// StartDiscovery creates a DiscoveryRun and dispatches Claude in background.
func (s *Service) StartDiscovery(ctx context.Context, profileID int64, countries, sectors []string, targetCount int) (*models.DiscoveryRun, error) {
	prof, err := s.profiles.FindByID(ctx, profileID)
	if err != nil {
		return nil, err
	}
	if prof == nil {
		return nil, fmt.Errorf("profile %d bulunamadı", profileID)
	}
	if len(countries) == 0 {
		return nil, fmt.Errorf("en az 1 ülke seç")
	}
	if len(sectors) == 0 {
		sectors = []string{"software"}
	}
	if targetCount <= 0 || targetCount > 100 {
		targetCount = 30
	}

	dr := &models.DiscoveryRun{
		ProfileID:   profileID,
		Countries:   countries,
		Sectors:     sectors,
		TargetCount: targetCount,
	}
	if err := s.disc.Create(ctx, dr); err != nil {
		return nil, err
	}

	go func() {
		bg := context.Background()
		if err := s.disc.UpdateStatus(bg, dr.ID, models.DiscoveryStatusRunning, ""); err != nil {
			slog.Error("discovery status update", "err", err)
		}
		count, err := s.runDiscovery(bg, dr, prof)
		if err != nil {
			slog.Error("discovery failed", "id", dr.ID, "err", err)
			_ = s.disc.UpdateStatus(bg, dr.ID, models.DiscoveryStatusFailed, err.Error())
			return
		}
		_ = s.disc.SetCount(bg, dr.ID, count)
		_ = s.disc.UpdateStatus(bg, dr.ID, models.DiscoveryStatusDone, "")
		slog.Info("discovery done", "id", dr.ID, "count", count)
	}()

	return dr, nil
}

// runDiscovery calls Claude in batches until target_count is reached.
// Claude can list maybe 30-50 companies per response reliably; we batch.
func (s *Service) runDiscovery(ctx context.Context, dr *models.DiscoveryRun, prof *models.Profile) (int, error) {
	// Birden fazla batch yapacaksak, Claude'a "şu şirketler hariç ekle" desin diye
	// önceki batch'lerin isimlerini tutalım.
	collected := make(map[string]struct{})
	totalInserted := 0

	batchSize := 30
	if dr.TargetCount < batchSize {
		batchSize = dr.TargetCount
	}

	maxBatches := (dr.TargetCount + batchSize - 1) / batchSize
	if maxBatches > 4 {
		maxBatches = 4
	}

	for batch := 0; batch < maxBatches && totalInserted < dr.TargetCount; batch++ {
		prompt := buildDiscoveryPrompt(prof, dr, batchSize, collected)

		// Bu prompt uzun, timeout artır
		cctx, cancel := context.WithTimeout(ctx, 180*time.Second)
		raw, err := s.llm.Prompt(cctx, prompt)
		cancel()
		if err != nil {
			if totalInserted > 0 {
				slog.Warn("discovery batch failed, returning partial", "batch", batch, "err", err)
				break
			}
			return 0, err
		}

		companies, perr := parseCompanyJSON(raw)
		if perr != nil {
			slog.Error("discovery parse failed", "batch", batch, "raw_len", len(raw))
			if totalInserted == 0 {
				return 0, fmt.Errorf("parse: %w", perr)
			}
			break
		}

		newCount := 0
		for _, raw := range companies {
			c := mapRawToCompany(prof, dr, raw)
			// dedupe in-memory
			key := strings.ToLower(c.Name) + "|" + strings.ToLower(c.Country)
			if _, exists := collected[key]; exists {
				continue
			}
			collected[key] = struct{}{}

			inserted, err := s.companies.Upsert(ctx, c)
			if err != nil {
				slog.Warn("company upsert failed", "name", c.Name, "err", err)
				continue
			}
			if inserted {
				newCount++
			}
			totalInserted++
		}
		slog.Info("discovery batch ok", "batch", batch+1, "got", len(companies), "new", newCount, "total", totalInserted)
		if newCount == 0 {
			// Claude duplicate döndürüyor, dur
			break
		}
	}

	return totalInserted, nil
}

func buildDiscoveryPrompt(prof *models.Profile, dr *models.DiscoveryRun, batchSize int, exclude map[string]struct{}) string {
	var b strings.Builder
	b.WriteString("You are a job search assistant helping a candidate identify companies for cold outreach.\n\n")

	b.WriteString("CANDIDATE PROFILE:\n")
	b.WriteString(fmt.Sprintf("- Name: %s\n", prof.Name))
	b.WriteString(fmt.Sprintf("- Category: %s\n", prof.Category))
	if len(prof.TargetRoles) > 0 {
		b.WriteString(fmt.Sprintf("- Target roles: %s\n", strings.Join(prof.TargetRoles, ", ")))
	}
	if len(prof.MustHaveSkills) > 0 {
		b.WriteString(fmt.Sprintf("- Must-have skills: %s\n", strings.Join(prof.MustHaveSkills, ", ")))
	}
	if len(prof.NiceToHave) > 0 {
		b.WriteString(fmt.Sprintf("- Nice-to-have: %s\n", strings.Join(prof.NiceToHave, ", ")))
	}
	if len(prof.Languages) > 0 {
		b.WriteString(fmt.Sprintf("- Languages spoken: %s\n", strings.Join(prof.Languages, ", ")))
	}
	if prof.ImmigrationFriendly {
		b.WriteString("- Looking for visa/work permit sponsorship friendly companies.\n")
	}
	b.WriteString("\n")

	b.WriteString("TARGET COUNTRIES: " + strings.Join(dr.Countries, ", ") + "\n")
	b.WriteString("TARGET SECTORS: " + strings.Join(dr.Sectors, ", ") + "\n\n")

	b.WriteString(fmt.Sprintf("Find %d REAL companies that:\n", batchSize))
	b.WriteString("1. Are based or have major operations in the target countries\n")
	b.WriteString("2. Operate in the target sectors\n")
	b.WriteString("3. Are a good fit for this candidate's skills and target roles\n")
	b.WriteString("4. Are companies that might hire this kind of role (avoid extremely tiny startups unless very relevant)\n")
	if prof.ImmigrationFriendly {
		b.WriteString("5. Prefer companies known to sponsor visas / hire internationally\n")
	}
	b.WriteString("\n")

	if len(exclude) > 0 {
		b.WriteString("ALREADY KNOWN (do NOT repeat these):\n")
		count := 0
		for k := range exclude {
			if count > 60 {
				break
			}
			parts := strings.Split(k, "|")
			if len(parts) >= 1 {
				b.WriteString("- " + parts[0] + "\n")
			}
			count++
		}
		b.WriteString("\n")
	}

	b.WriteString("For each company output a JSON object with these fields:\n")
	b.WriteString(`{
  "name": "Company Name",
  "domain": "company.com",
  "country": "Denmark",          // full country name
  "city": "Copenhagen",
  "sector": "software",
  "description": "One-sentence description of what they do",
  "size_estimate": "small|medium|large|enterprise",
  "relevance_score": 80,         // 0-100 fit for this candidate
  "linkedin_url": "https://linkedin.com/company/<slug>",
  "careers_url": "https://company.com/careers",
  "probable_contact_email": "careers@company.com"
}` + "\n\n")
	b.WriteString("Rules:\n")
	b.WriteString("- Output a JSON ARRAY of objects. No prose, no markdown fences.\n")
	b.WriteString("- Use REAL companies only — never invent.\n")
	b.WriteString("- For email, use the most likely format (careers@, jobs@, hr@, info@) — best guess.\n")
	b.WriteString("- LinkedIn URL must be the canonical /company/<slug> form.\n")
	b.WriteString("- Order by relevance_score descending.\n")
	b.WriteString("- Include diversity (mix of sizes/sectors).\n")
	b.WriteString("- Output ONLY the JSON array — no leading text, no trailing text.\n")
	return b.String()
}

// rawCompanyDTO — Claude'un döndürdüğü raw JSON şekli.
type rawCompanyDTO struct {
	Name                 string `json:"name"`
	Domain               string `json:"domain"`
	Country              string `json:"country"`
	City                 string `json:"city"`
	Sector               string `json:"sector"`
	Description          string `json:"description"`
	SizeEstimate         string `json:"size_estimate"`
	RelevanceScore       int    `json:"relevance_score"`
	LinkedinURL          string `json:"linkedin_url"`
	CareersURL           string `json:"careers_url"`
	ProbableContactEmail string `json:"probable_contact_email"`
}

func parseCompanyJSON(s string) ([]rawCompanyDTO, error) {
	s = strings.TrimSpace(s)
	// markdown fence varsa kaldır
	if strings.HasPrefix(s, "```") {
		s = strings.TrimPrefix(s, "```json")
		s = strings.TrimPrefix(s, "```")
		s = strings.TrimSuffix(s, "```")
		s = strings.TrimSpace(s)
	}
	// Bazen "[ ... ]" prose etrafında dönebilir; find first [ to last ]
	if !strings.HasPrefix(s, "[") {
		i := strings.Index(s, "[")
		j := strings.LastIndex(s, "]")
		if i >= 0 && j > i {
			s = s[i : j+1]
		}
	}

	var arr []rawCompanyDTO
	if err := json.Unmarshal([]byte(s), &arr); err != nil {
		return nil, err
	}
	return arr, nil
}

func mapRawToCompany(prof *models.Profile, dr *models.DiscoveryRun, raw rawCompanyDTO) *models.Company {
	score := raw.RelevanceScore
	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}
	rawJSON, _ := json.Marshal(raw)

	website := ""
	if raw.Domain != "" {
		website = "https://" + strings.TrimPrefix(strings.TrimPrefix(raw.Domain, "https://"), "http://")
	}

	return &models.Company{
		ProfileID:      prof.ID,
		DiscoveryRunID: &dr.ID,
		Name:           strings.TrimSpace(raw.Name),
		Domain:         strings.TrimSpace(raw.Domain),
		Website:        website,
		Country:        strings.TrimSpace(raw.Country),
		City:           strings.TrimSpace(raw.City),
		Sector:         strings.TrimSpace(raw.Sector),
		Description:    strings.TrimSpace(raw.Description),
		SizeEstimate:   strings.TrimSpace(raw.SizeEstimate),
		RelevanceScore: &score,
		ContactEmail:   strings.TrimSpace(raw.ProbableContactEmail),
		LinkedinURL:    strings.TrimSpace(raw.LinkedinURL),
		CareersURL:     strings.TrimSpace(raw.CareersURL),
		Status:         models.CompanyStatusDiscovered,
		Raw:            rawJSON,
	}
}

// GenerateOutreach asks Claude to compose a cold outreach for a company.
// Updates or creates an outreach row in 'draft' status.
func (s *Service) GenerateOutreach(ctx context.Context, companyID int64) (*models.Outreach, error) {
	c, err := s.companies.FindByID(ctx, companyID)
	if err != nil {
		return nil, err
	}
	if c == nil {
		return nil, fmt.Errorf("company %d bulunamadı", companyID)
	}
	prof, err := s.profiles.FindByID(ctx, c.ProfileID)
	if err != nil {
		return nil, err
	}
	if prof == nil {
		return nil, fmt.Errorf("profile %d bulunamadı", c.ProfileID)
	}

	// CV varsa parsed'ı kullan
	var parsed *models.ParsedCV
	var cvID *int64
	if prof.CVID != nil {
		cv, err := s.cvs.FindByID(ctx, *prof.CVID)
		if err == nil && cv != nil && len(cv.ParsedJSON) > 0 {
			var p models.ParsedCV
			if json.Unmarshal(cv.ParsedJSON, &p) == nil {
				parsed = &p
				id := cv.ID
				cvID = &id
			}
		}
	}

	prompt := buildOutreachPrompt(prof, c, parsed)
	cctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()

	type outreachJSON struct {
		Subject string `json:"subject"`
		Body    string `json:"body"`
	}
	var out outreachJSON
	if err := s.llm.PromptJSON(cctx, prompt, &out); err != nil {
		return nil, fmt.Errorf("claude outreach: %w", err)
	}

	// existing outreach varsa update, yoksa create
	existing, _ := s.outreach.FindByCompany(ctx, companyID)
	if existing != nil {
		existing.Subject = out.Subject
		existing.CoverLetter = out.Body
		existing.CoverLetterLang = prof.CoverLetterLang
		existing.EditedByUser = false
		existing.Status = models.OutreachStatusDraft
		existing.CVID = cvID
		if err := s.outreach.Update(ctx, existing); err != nil {
			return nil, err
		}
		return existing, nil
	}

	o := &models.Outreach{
		CompanyID:       companyID,
		CVID:            cvID,
		ProfileID:       prof.ID,
		Subject:         out.Subject,
		CoverLetter:     out.Body,
		CoverLetterLang: prof.CoverLetterLang,
		Status:          models.OutreachStatusDraft,
	}
	if err := s.outreach.Create(ctx, o); err != nil {
		return nil, err
	}
	return o, nil
}

func buildOutreachPrompt(prof *models.Profile, c *models.Company, parsed *models.ParsedCV) string {
	var b strings.Builder
	b.WriteString("You are writing a cold outreach email for a candidate to apply to a company that has NO posted job — proactive interest.\n\n")

	b.WriteString("CANDIDATE:\n")
	b.WriteString(fmt.Sprintf("- Name: %s\n", prof.Name))
	if parsed != nil {
		if parsed.Summary != "" {
			b.WriteString("- Summary: " + parsed.Summary + "\n")
		}
		if len(parsed.Skills) > 0 {
			max := 10
			if len(parsed.Skills) < max {
				max = len(parsed.Skills)
			}
			b.WriteString("- Top skills: " + strings.Join(parsed.Skills[:max], ", ") + "\n")
		}
		if len(parsed.Experience) > 0 {
			latest := parsed.Experience[0]
			b.WriteString(fmt.Sprintf("- Current role: %s at %s\n", latest.Role, latest.Company))
		}
	} else {
		if len(prof.MustHaveSkills) > 0 {
			b.WriteString("- Skills: " + strings.Join(prof.MustHaveSkills, ", ") + "\n")
		}
	}
	if len(prof.TargetRoles) > 0 {
		b.WriteString("- Interested in roles: " + strings.Join(prof.TargetRoles, ", ") + "\n")
	}
	b.WriteString("\n")

	b.WriteString("COMPANY:\n")
	b.WriteString("- Name: " + c.Name + "\n")
	if c.Country != "" {
		b.WriteString("- Country: " + c.Country + "\n")
	}
	if c.Sector != "" {
		b.WriteString("- Sector: " + c.Sector + "\n")
	}
	if c.Description != "" {
		b.WriteString("- About: " + c.Description + "\n")
	}
	b.WriteString("\n")

	b.WriteString("INSTRUCTIONS:\n")
	b.WriteString("- Language: " + prof.CoverLetterLang + "\n")
	b.WriteString("- Tone: professional, confident, NOT salesy or pushy\n")
	b.WriteString("- Length: 150-220 words for body\n")
	b.WriteString("- Subject: short, specific, no clickbait (e.g. \"Senior Go Engineer interested in <Company>\")\n")
	b.WriteString("- Body structure:\n")
	b.WriteString("  1) Hi <Company> team — direct opener (no \"My name is...\" filler)\n")
	b.WriteString("  2) ONE specific thing about the company (their product/mission)\n")
	b.WriteString("  3) Why I'm a fit: top 2-3 strengths matching their work\n")
	b.WriteString("  4) Direct ask: 15-minute chat OR consideration for a future role\n")
	b.WriteString("  5) Mention attached CV is available\n")
	b.WriteString("- Do NOT include placeholders like [Hiring Manager] — keep it generic (Hi team / Hello).\n")
	b.WriteString("- Do NOT invent details about the company beyond what's given.\n\n")

	b.WriteString("Output STRICT JSON only (no markdown):\n")
	b.WriteString(`{"subject": "...", "body": "..."}` + "\n")
	return b.String()
}
