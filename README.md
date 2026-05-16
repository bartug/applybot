# applybot ⚡

> **Kişisel AI iş başvuru asistanı.** Resume'üni bırak, rolünü seç, dünya çapında iş ilanı topla, Claude her ilana özel cover letter + uyarlanmış CV üret, listede gözden geçir, tek tuş ya da toplu gönder.

**Self-hosted • Private repo • Claude Max planını kullanır • Kendi SMTP'n.** Go backend + Next.js dashboard + PostgreSQL + Redis + Claude Code CLI. **Sıfır ek maliyet** (Max aboneliğinden yer).

## Felsefe

- **Kişisel kullanım** — sen kendine başvuru yapıyorsun, repo private. İsteyen fork eder, kendi Max veya API key'ini koyar
- **Yarı otomatik** — bot toplar + üretir + sıralar, sen "Gönder" diyene kadar hiçbir email gitmez
- **ToS-friendly** — LinkedIn/Indeed scraping yok. Sadece public job API'leri + email-based başvuru
- **Sıfır ek maliyet** — Claude Max aboneliğinden çalışır (Anthropic API key opsiyonel)
- **Senin verin sende** — sadece Claude'a giden veri = CV içeriği + iş ilanları (analiz için)

## Akış (User Journey)

```
1. CV YERLEŞTIR
   - ./storage/cvs/ klasörüne PDF/DOCX bırak  veya
   - UI'dan "CV Yükle" ile upload et

2. PROFIL FORMU (UI)
   - Rol: dev / analyst / product / project / data / design ...
   - Lokasyon: remote / Avrupa / belirli ülke
   - Diller: TR, EN, ...
   - Min/max maaş (opsiyonel)
   - Anahtar teknolojiler

3. RUN BAŞLAT
   - Backend tüm job source'larına paralel istek atar
   - Claude her ilanı CV ile karşılaştırır → 0-100 score + gerekçe
   - Claude her ilan için: cover letter + uyarlanmış CV üretir

4. LİSTE EKRANI
   - Solda: 2000 ilan, her satırda: title • company • role • language • location • match%
   - Filtre/sort: skor, lokasyon, dil, kaynak
   - Sağda (tıklanınca): üretilmiş cover letter + adapted CV preview
   - "Düzenle" ile içeriği inline değiştir

5. GÖNDERIM
   - "Gönder" → tek bir başvuruyu email ile yolla
   - "Hepsini Gönder" → seçili olanları toplu yolla (kendi SMTP'n)
   - Her birinin status'u kaydedilir (sent / failed / response)

6. RAPOR
   - Hangi ilana ne zaman gönderildi
   - Yanıt geldi mi (manuel işaretleme)
   - CSV export
```

## Hızlı Başlangıç

### Gereksinimler
- Docker & Docker Compose (sadece DB + Redis için)
- Go 1.24+
- Node.js 20+ & npm
- **Claude Code CLI** kurulu ve login → https://docs.claude.com/claude-code (Max plan kullanır, sıfır ek maliyet)
- (Opsiyonel) Adzuna app id+key, JSearch RapidAPI key — daha çok ilan kaynağı için
- SMTP credentials (email göndermek için — Gmail App Password vb.)

### Mimari Notu: Hibrit Kurulum

applybot **hibrit** çalışır:
- **Docker**: postgres + redis (infrastructure, izole)
- **Host**: Go API + Go worker + Next.js (claude CLI'a doğrudan erişim için)

Worker'ın `claude -p` çağrısı yapabilmesi için **Docker container içinde değil** host makinede çalışıyor. Bu sayede senin Max planındaki OAuth direkt kullanılıyor.

### Kurulum

```bash
git clone git@github.com:bartug/applybot.git
cd applybot

# 1. .env oluştur
make env

# 2. .env'i editöründe aç ve doldur:
#    SMTP_USERNAME / SMTP_PASSWORD  ← email gönderim için
#    ADZUNA_APP_ID / ADZUNA_APP_KEY ← opsiyonel
#    JSEARCH_RAPIDAPI_KEY           ← opsiyonel
#    (ANTHROPIC_API_KEY kullanılmıyor — Claude Code CLI'ı kullanıyoruz)

# 3. CV'ni hazırla
cp ~/Downloads/MyResume.pdf storage/cvs/

# 4. Postgres + Redis başlat (Docker)
make deps

# 5. Frontend bağımlılıklarını kur (bir kez)
make frontend-install

# 6. 3 ayrı terminalde çalıştır (claude CLI nested-session sorununu önlemek için)
#    Terminal 1:
make dev-api
#    Terminal 2:
make dev-worker
#    Terminal 3:
make dev-front
```

> ⚠️ **Önemli:** Worker'ı **Claude Code CLI ile aktif kullandığın terminalden başlatma** — nested session koruması bloke eder. Ayrı bir terminal aç.

Açılan portlar:
- 🌐 Frontend: http://localhost:3000
- 🔌 API: http://localhost:8088
- 🗄️ Postgres: localhost:5433
- ⚡ Redis: localhost:6380

Tüm komutlar: `make help`

### Durdurma

```bash
make dev-stop    # host process'leri (api/worker/frontend) durdur
make deps-down   # Docker servislerini durdur
make clean       # Docker volume'ları dahil her şeyi sil (DB kaybı)
```

### Smoke Test

```bash
make smoke       # API + frontend + claude CLI sağlık kontrolü
```

## Roadmap

- [x] **B1** — Scaffold: Docker Compose, Go API + worker, Next.js dashboard
- [ ] **B2** — CV upload/folder watcher + Claude parse + profil formu
- [ ] **B3** — Job source'ları: Adzuna, Remotive, JSearch, We Work Remotely, The Muse, EURES
- [ ] **B4** — Matcher: Claude ile her ilan için 0-100 score + gerekçe
- [ ] **B5** — Generator: Claude ile cover letter + CV uyarlama (her ilana özel)
- [ ] **B6** — Liste UI + preview side panel + "Gönder" / "Hepsini Gönder" + SMTP
- [ ] **B7** — Rapor, filtreleme, CSV export

## Mimari

```
       HOST (your laptop)                    │  DOCKER
┌─────────────────────────────────────┐      │
│   Next.js UI       Go API (chi)     │      │   ┌────────────┐
│   :3000        ◄►  :8088            │      │   │  Postgres  │
└──────────────────────┬──────────────┘      │   │  :5433     │
                       │                     │   └────────────┘
                  ┌────▼────┐                │   ┌────────────┐
                  │ Go      │                │   │   Redis    │
                  │ Worker  │ ◄──── queue ───┼───┤   :6380    │
                  └────┬────┘                │   └────────────┘
                       │
        ┌──────────────┼──────────────┐
        │              │              │
  ┌─────▼──────┐ ┌─────▼─────┐ ┌─────▼──────┐
  │ claude CLI │ │  Job APIs │ │   SMTP     │
  │ (Max plan) │ │  (public) │ │  (Gmail)   │
  └────────────┘ └───────────┘ └────────────┘
```

**Neden hibrit?** Worker'ın `claude -p` çağırabilmesi için host makinede çalışıyor (Max OAuth tokenları `~/.claude/`'da). Docker container içinden OAuth aktarmak karmaşık.

Detay: [docs/architecture.md](docs/architecture.md), [docs/job-sources.md](docs/job-sources.md)

## Klasör Yapısı

```
applybot/
├── backend/                # Go API + worker
│   ├── cmd/
│   │   ├── api/main.go
│   │   └── worker/main.go
│   ├── internal/
│   │   ├── config/
│   │   ├── handlers/       # HTTP handlers
│   │   ├── services/
│   │   │   ├── cv/         # CV file reader + Claude parse
│   │   │   ├── jobs/       # Adzuna, Remotive, JSearch, WWR
│   │   │   ├── matcher/    # Claude-based scoring
│   │   │   ├── generator/  # Claude-based cover letter + CV adapt
│   │   │   └── applier/    # SMTP sender (with approval)
│   │   ├── llm/            # Anthropic SDK wrapper + prompts
│   │   ├── db/             # pgx + queries
│   │   └── models/
│   ├── migrations/         # golang-migrate
│   ├── Dockerfile
│   └── go.mod
│
├── frontend/               # Next.js 15 + Tailwind
│   ├── app/
│   │   ├── page.tsx        # Dashboard (overview)
│   │   ├── profile/        # CV upload + role form (B2)
│   │   ├── runs/           # Job search runs (B3-B4)
│   │   │   └── [id]/       # List + preview side panel (B5-B6)
│   │   └── applications/   # Sent applications + reports (B7)
│   ├── components/
│   ├── Dockerfile
│   └── package.json
│
├── storage/
│   └── cvs/                # Resume dosyalarını buraya bırak (PDF/DOCX)
│
├── docs/
├── docker-compose.yml
├── Makefile
├── .env.example
├── LICENSE                 # MIT (kendin için, isteyen fork eder)
└── README.md
```

## Geliştirme

```bash
make test-backend    # Go testleri
make shell-api       # API container shell
make shell-frontend  # Frontend container shell
make shell-db        # Postgres psql
```

## Job Source'ları

| Kaynak | Tip | Kayıt | Tier |
|--------|-----|-------|------|
| Adzuna | REST | App ID + Key | Free (250 req/gün) |
| JSearch (RapidAPI) | REST | API Key | Free tier (200 req/ay) |
| Remotive | REST | - | Public |
| We Work Remotely | RSS | - | Public |
| The Muse | REST | - | Public |
| EURES (EU jobs) | Veri seti | - | Public |

LinkedIn / Indeed scraping **yok** — ToS ihlali ve hesap banı riski.

## Güvenlik / Etik Sınırlar

- API key'ler `.env`'de, asla commit edilmez
- Her başvuru için kullanıcı **onaylar** veya **toplu** gönderir (default: onaylı)
- CV dosyaları `storage/cvs/` altında (gitignored)
- Sadece Claude API'sine giden veri: CV içeriği + iş ilanı metinleri (analiz için)
- Rate limiting: Claude + job source API'lerine

## Lisans

[MIT](LICENSE) — Copyright © 2026 Bartuğ Sevindik. Repo private; isteyen fork edip kendi key'iyle çalıştırabilir.
