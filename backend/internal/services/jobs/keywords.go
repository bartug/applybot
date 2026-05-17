package jobs

import (
	"regexp"
	"strings"
)

// CommonTechSkills — kabaca tanıdığımız teknolojiler. Sıralı (uzunca olanlar başta) ki
// "react native" "react" eşleşmesinden önce yakalansın.
var CommonTechSkills = []string{
	// frameworks/libs
	"react native", "next.js", "nuxt.js", "spring boot", "node.js",
	"react", "angular", "vue", "svelte", "ember",
	"django", "flask", "fastapi", "rails", "laravel", "phoenix",
	"express", "nestjs", "fiber", "echo", "chi",
	"tailwind", "bootstrap", "shadcn",
	// languages
	"typescript", "javascript", "golang", "go", "java", "kotlin",
	"python", "ruby", "rust", "c#", "c++", "swift", "scala", "elixir",
	"php", "dart", "bash", "shell",
	// data
	"postgresql", "postgres", "mysql", "mariadb", "mongodb", "redis",
	"elasticsearch", "clickhouse", "snowflake", "bigquery", "dynamodb",
	"sqlite", "cassandra", "kafka", "rabbitmq", "sqs",
	// cloud / devops
	"kubernetes", "k8s", "docker", "terraform", "ansible", "helm",
	"aws", "azure", "gcp", "cloudflare", "digitalocean", "fly.io",
	"github actions", "gitlab ci", "circleci", "jenkins",
	// ml/ai
	"tensorflow", "pytorch", "huggingface", "langchain", "openai",
	"anthropic", "claude", "rag", "vector", "pinecone",
	// mobile
	"swiftui", "jetpack compose", "flutter", "expo",
	// arch / patterns
	"microservices", "graphql", "rest", "grpc", "websocket",
	"event sourcing", "cqrs", "ddd", "tdd", "agile", "scrum",
}

// reTechWord — kelime sınırlı match için (ön ek/son ek olmasın)
var reTechWord = map[string]*regexp.Regexp{}

func init() {
	for _, s := range CommonTechSkills {
		// regex'te özel karakterleri escape et
		escaped := regexp.QuoteMeta(s)
		// kelime sınırı (whitespace, punctuation, vs.)
		pat := `(?i)(^|[^a-z0-9])` + escaped + `($|[^a-z0-9])`
		reTechWord[s] = regexp.MustCompile(pat)
	}
}

// ExtractKeywords pulls known tech keywords from text.
// Returns deduplicated, original-case keywords.
func ExtractKeywords(text string) []string {
	if text == "" {
		return nil
	}
	seen := make(map[string]struct{})
	var out []string
	for _, kw := range CommonTechSkills {
		if re, ok := reTechWord[kw]; ok && re.MatchString(text) {
			canonical := normalizeSkill(kw)
			if _, already := seen[canonical]; already {
				continue
			}
			seen[canonical] = struct{}{}
			out = append(out, canonical)
		}
	}
	return out
}

// normalizeSkill — küçük varyasyonları aynı isme döndür ("golang" → "go", "postgres" → "postgresql")
func normalizeSkill(s string) string {
	switch strings.ToLower(s) {
	case "golang":
		return "go"
	case "postgres":
		return "postgresql"
	case "k8s":
		return "kubernetes"
	default:
		return strings.ToLower(s)
	}
}

// PreScore calculates a 0-100 keyword overlap score between job text and CV skills.
// Used to pre-filter before sending to Claude.
func PreScore(jobText string, cvSkills, mustHave, niceToHave []string) (int, []string) {
	jobKWs := ExtractKeywords(jobText)
	jobSet := make(map[string]struct{}, len(jobKWs))
	for _, k := range jobKWs {
		jobSet[k] = struct{}{}
	}

	// Normalize CV side
	cvSet := make(map[string]struct{})
	for _, s := range cvSkills {
		cvSet[normalizeSkill(strings.ToLower(s))] = struct{}{}
	}

	// Must-have ağırlığı 2x, nice-to-have 1x, CV genelinde 1x
	score := 0.0
	weightTotal := 0.0
	matched := make([]string, 0, 8)

	hit := func(s string, weight float64) {
		k := normalizeSkill(strings.ToLower(s))
		weightTotal += weight
		if _, ok := jobSet[k]; ok {
			score += weight
			matched = append(matched, k)
		}
	}

	for _, s := range mustHave {
		hit(s, 2.0)
	}
	for _, s := range niceToHave {
		hit(s, 1.0)
	}
	// CV genelindeki skill'lerin overlap'i (must-have ile çakışanlar zaten sayıldı,
	// burada CV'de geçen ama spesifik tercih edilmemiş olanlar için 0.5x)
	for _, s := range cvSkills {
		k := normalizeSkill(strings.ToLower(s))
		// duplicate sayma
		alreadyCounted := false
		for _, m := range matched {
			if m == k {
				alreadyCounted = true
				break
			}
		}
		if alreadyCounted {
			continue
		}
		weightTotal += 0.5
		if _, ok := jobSet[k]; ok {
			score += 0.5
			matched = append(matched, k)
		}
	}

	if weightTotal == 0 {
		return 0, matched
	}
	pct := int((score / weightTotal) * 100)
	if pct > 100 {
		pct = 100
	}
	return pct, matched
}
