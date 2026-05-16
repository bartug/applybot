# applybot ⚡

> **AI destekli iş başvuru asistanı.** CV'ni yükle, rol seç, dünya çapında iş ilanı topla, her ilana özel cover letter üret, onaylı şekilde gönder, rapor al.

Self-hosted, açık kaynak. Go backend + Next.js dashboard + PostgreSQL + Redis + Claude. Tek tuş `make up`.

⚠️ **Felsefe:** LinkedIn/Indeed otomatik başvuru ToS ihlali ve hesap banı riski. Bu yüzden applybot **yarı otomatik**: bot eşleştirmeyi yapar + materyalleri üretir + senin onayınla email gönderir. Hiçbir platform ToS'unu ihlal etmez.

## Özellikler (Roadmap)

- [x] **B1** — Scaffold: Docker Compose, Go API + worker, Next.js dashboard
- [ ] **B2** — CV upload + Claude ile yapılandırılmış parse
- [ ] **B3** — Job source'ları: Adzuna, JSearch, Remotive, WeWorkRemotely, EURES
- [ ] **B4** — Matcher: Claude ile 0-100 match skoru + gerekçe
- [ ] **B5** — Generator: cover letter + uyarlanmış CV (PDF)
- [ ] **B6** — Approval UI + email gönderici (kullanıcının SMTP'si)
- [ ] **B7** — Reporting, filtreleme, export

## Hızlı Başlangıç

### Gereksinimler
- Docker & Docker Compose
- Anthropic API key (Claude için)
- (Opsiyonel) Adzuna app id+key, JSearch RapidAPI key

### Kurulum

```bash
git clone https://github.com/bartug/applybot.git
cd applybot

# .env oluştur ve değerleri doldur
make env
# ANTHROPIC_API_KEY, SMTP_*, ADZUNA_*, vb.

# Tek tuş başlat
make up
```

Açılan portlar:
- 🌐 Frontend: http://localhost:3000
- 🔌 API: http://localhost:8088
- 🗄️ Postgres: localhost:5433
- ⚡ Redis: localhost:6380

> Not: Host portlar 5433/6380/8088 olarak seçildi — diğer servislerinle (örn. goldb2b-backend) çakışmasın. Container içi portlar standart (5432/6379/8080).

```bash
make logs        # tüm loglar
make ps          # servis durumu
make down        # durdur
make clean       # her şeyi sil (DB dahil)
```

Tüm komutlar: `make help`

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
                                          ┌─────────────────┼──────────────┐
                                          │                 │              │
                                    ┌─────▼──────┐    ┌─────▼─────┐  ┌────▼─────┐
                                    │  Claude    │    │  Job      │  │  SMTP    │
                                    │  API       │    │  Sources  │  │  (email) │
                                    └────────────┘    └───────────┘  └──────────┘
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
│   │   ├── handlers/       # HTTP handlers (B2+)
│   │   ├── services/       # cv, jobs, matcher, generator, applier
│   │   ├── llm/            # Anthropic SDK wrapper
│   │   ├── db/             # pgx + queries
│   │   └── models/
│   ├── migrations/         # golang-migrate
│   ├── Dockerfile          # multi-stage dev/prod
│   └── go.mod
│
├── frontend/               # Next.js 15 + Tailwind + shadcn-style
│   ├── app/
│   │   ├── page.tsx        # Dashboard
│   │   ├── cv/             # CV management
│   │   ├── runs/           # Job search runs
│   │   └── applications/   # Sent applications
│   ├── components/
│   ├── Dockerfile
│   └── package.json
│
├── docs/
├── docker-compose.yml      # postgres + redis + api + worker + frontend
├── Makefile                # make up/down/logs/clean
├── .env.example
├── LICENSE                 # MIT
└── README.md
```

## Geliştirme

```bash
# Backend testleri
make test-backend

# Backend container shell
make shell-api

# Frontend container shell
make shell-frontend

# Postgres psql
make shell-db
```

Hot reload aktif: backend `./backend` dizinine bağlı volume, frontend `./frontend` aynı şekilde.

## Job Source'ları (Yasal/Güvenli)

| Kaynak | Tip | Kayıt | Tier |
|--------|-----|-------|------|
| Adzuna | REST | App ID + Key | Free |
| JSearch (RapidAPI) | REST | API Key | Free tier |
| Remotive | REST | - | Public |
| We Work Remotely | RSS | - | Public |
| The Muse | REST | - | Public |
| EURES (EU jobs) | Veri seti | - | Public |

LinkedIn / Indeed scraping **yok** — ToS ihlali ve hesap banı riski.

## Güvenlik / Etik Sınırlar

- API key'ler `.env`'de, asla commit edilmez
- Başvuru göndermek için kullanıcı her birini görür ve **onaylar** (default)
- "Otomatik gönderim" sadece email-based, eşik skoru üstünde, günlük limit ile
- CV'deki PII (telefon/adres) opsiyonel
- Rate limiting: Claude + job source API'lerine

## Lisans

[MIT](LICENSE) — Copyright © 2026 Bartuğ Sevindik

## Katkı

PR'lar memnuniyetle. Issue açmadan önce roadmap'e bak.
