.PHONY: help env deps deps-up deps-down logs ps clean \
        dev dev-api dev-worker dev-front dev-stop \
        shell-db test-backend backend-mod frontend-install

DC      := docker compose
ENV_FILE := .env
BACKEND := backend
FRONTEND := frontend

help: ## Bu yardım metnini göster
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-22s\033[0m %s\n", $$1, $$2}'

env: ## .env yoksa örnekten oluştur
	@if [ ! -f $(ENV_FILE) ]; then cp .env.example $(ENV_FILE); echo "Created .env from .env.example — fill in API keys!"; else echo ".env zaten var"; fi

# ────────────────────────────────────────────────────────────────
# Infrastructure (Docker): postgres + redis
# ────────────────────────────────────────────────────────────────

deps: deps-up ## (alias) Infrastructure'u başlat

deps-up: env ## postgres + redis başlat
	$(DC) up -d
	@echo ""
	@echo "  → Postgres: localhost:5433 (user/pass: applybot/applybot_dev_change_me)"
	@echo "  → Redis:    localhost:6380"

deps-down: ## postgres + redis durdur
	$(DC) down

logs: ## Postgres + Redis logları
	$(DC) logs -f --tail=50

ps: ## Container durumu
	$(DC) ps

clean: ## Docker volume'lar dahil her şeyi sil (DİKKAT: DB kaybı)
	$(DC) down -v

# ────────────────────────────────────────────────────────────────
# Host processes: API + Worker + Frontend
#   (claude CLI'a erişim için container DEĞİL, host'ta çalışıyorlar)
# ────────────────────────────────────────────────────────────────

dev: deps-up ## Hepsini başlat: deps + api + worker + frontend (paralel, ayrı terminal'lerde önerilir)
	@echo ""
	@echo "  Infrastructure ayağa kalktı. Şimdi 3 ayrı terminal'de:"
	@echo "    make dev-api       # Go API"
	@echo "    make dev-worker    # Go worker"
	@echo "    make dev-front     # Next.js"
	@echo ""
	@echo "  Veya tek terminalde arka planda çalıştırmak için:"
	@echo "    make dev-api &"
	@echo "    make dev-worker &"
	@echo "    make dev-front"

dev-api: ## API'yi host'ta başlat (port 8088)
	cd $(BACKEND) && API_PORT=8088 go run ./cmd/api

dev-worker: ## Worker'ı host'ta başlat (claude CLI'a erişir)
	cd $(BACKEND) && go run ./cmd/worker

dev-front: ## Frontend'i host'ta başlat (port 3000)
	cd $(FRONTEND) && npm run dev

dev-stop: ## Tüm host process'leri durdur
	-pkill -f "go run ./cmd/api" 2>/dev/null || true
	-pkill -f "go run ./cmd/worker" 2>/dev/null || true
	-pkill -f "next dev" 2>/dev/null || true
	@echo "host processes stopped (best effort)"

# ────────────────────────────────────────────────────────────────
# Utilities
# ────────────────────────────────────────────────────────────────

shell-db: ## Postgres psql shell
	$(DC) exec postgres psql -U applybot -d applybot

test-backend: ## Go testleri
	cd $(BACKEND) && go test ./...

backend-mod: ## go mod tidy
	cd $(BACKEND) && go mod tidy

frontend-install: ## npm install (frontend)
	cd $(FRONTEND) && npm install --legacy-peer-deps

# ────────────────────────────────────────────────────────────────
# Smoke test: tüm bileşenlerin sağlığını kontrol et
# ────────────────────────────────────────────────────────────────

smoke: ## /health, /api/v1/ping, frontend yanıt veriyor mu?
	@echo "API /health:"
	@curl -fsS http://localhost:8088/health && echo "" || echo "  ✗ API down"
	@echo "API /api/v1/ping:"
	@curl -fsS http://localhost:8088/api/v1/ping && echo "" || echo "  ✗ ping fail"
	@echo "Frontend:"
	@curl -fsS -o /dev/null -w "HTTP %{http_code}\n" http://localhost:3000 || echo "  ✗ frontend down"
	@echo "claude CLI (Max plan):"
	@which claude > /dev/null && claude --version || echo "  ✗ claude CLI yok — install Claude Code"
