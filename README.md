# applybot ⚡

> **Kişisel AI iş başvuru asistanı.** Resume'üni bırak, rolünü seç, dünya çapında iş ilanı topla, Claude her ilana özel cover letter + uyarlanmış CV üret, listede gözden geçir, tek tuş ya da toplu gönder.

**Self-hosted • Private repo • Kendi LLM key'in • Kendi SMTP'n.** Go backend + Next.js dashboard + PostgreSQL + Redis + Claude API. Tek tuş `make up`.

## Felsefe

- **Kişisel kullanım** — sen kendine başvuru yapıyorsun, repo private. İsteyen fork eder, kendi key'ini koyar
- **Yarı otomatik** — bot toplar + üretir + sıralar, sen "Gönder" diyene kadar hiçbir email gitmez
- **ToS-friendly** — LinkedIn/Indeed scraping yok. Sadece public job API'leri + email-based başvuru
- **Senin verin sende** — sadece Claude API'sine giden veri = CV içeriği + iş ilanları (job analizi için)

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
- Docker & Docker Compose
- **Anthropic API key** (zorunlu, Claude için)
- (Opsiyonel) Adzuna app id+key, JSearch RapidAPI key — daha çok ilan kaynağı için
- SMTP credentials (email göndermek için — Gmail App Password vb.)

### Kurulum

```bash
git clone git@github.com:bartug/applybot.git
cd applybot

# .env oluştur
make env

# .env'i editöründe aç ve şunları doldur:
#   ANTHROPIC_API_KEY=sk-ant-...   ← zorunlu
#   SMTP_USERNAME / SMTP_PASSWORD  ← email gönderim için
#   ADZUNA_APP_ID / ADZUNA_APP_KEY ← opsiyonel ama önerilen
#   JSEARCH_RAPIDAPI_KEY           ← opsiyonel

# CV'ni hazırla
cp ~/Downloads/MyResume.pdf storage/cvs/

# Tek tuş başlat
make up
```

Açılan portlar:
- 🌐 Frontend: http://localhost:3000
- 🔌 API: http://localhost:8088
- 🗄️ Postgres: localhost:5433
- ⚡ Redis: localhost:6380

> Not: Host portları 5433/6380/8088 olarak seçildi — diğer servislerinle (örn. goldb2b-backend) çakışmasın. Container içi portlar standart (5432/6379/8080).

```bash
make logs        # tüm loglar
make ps          # servis durumu
make down        # durdur
make clean       # her şeyi sil (DB dahil)
```

Tüm komutlar: `make help`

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
┌─────────────────┐         ┌─────────────────┐
│   Next.js UI    │ ◄─────► │   Go API (chi)  │
│  :3000          │  HTTP   │  :8088 (host)   │
└─────────────────┘         └────────┬────────┘
                                     │
              ┌──────────────────────┼──────────────────────┐
              │                      │                      │
         ┌────▼─────┐         ┌──────▼──────┐         ┌────▼─────┐
         │ Postgres │         │    Redis    │         │  Worker  │
         │ (state)  │         │ (queue)     │         │ (Go)     │
         └──────────┘         └─────────────┘         └────┬─────┘
                                                            │
                          ┌─────────────────────────────────┼──────────────┐
                          │                                 │              │
                  ┌───────▼───────┐                  ┌──────▼─────┐  ┌────▼─────┐
                  │  Claude API   │                  │  Job APIs  │  │  SMTP    │
                  │ (parse/match/ │                  │ (Adzuna,   │  │  (email) │
                  │  generate)    │                  │  Remotive) │  │ your acc │
                  └───────────────┘                  └────────────┘  └──────────┘
```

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
