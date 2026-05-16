.PHONY: help up down logs ps build rebuild clean shell-api shell-frontend test backend-mod frontend-install

DC := docker compose
ENV_FILE := .env

help: ## Bu yardım metnini göster
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-22s\033[0m %s\n", $$1, $$2}'

env: ## .env yoksa örnekten oluştur
	@if [ ! -f $(ENV_FILE) ]; then cp .env.example $(ENV_FILE); echo "Created .env from .env.example — fill in API keys!"; else echo ".env zaten var"; fi

up: env ## Tüm servisleri başlat (postgres + redis + api + worker + frontend)
	$(DC) up -d --build
	@echo ""
	@echo "  → API:       http://localhost:8088/health"
	@echo "  → Frontend:  http://localhost:3000"
	@echo "  → Postgres:  localhost:5433 (user/pass: applybot)"
	@echo "  → Redis:     localhost:6380"

down: ## Tüm servisleri durdur
	$(DC) down

logs: ## Tüm logları izle
	$(DC) logs -f --tail=100

logs-api: ## Sadece API logu
	$(DC) logs -f --tail=100 api

logs-worker: ## Sadece worker logu
	$(DC) logs -f --tail=100 worker

ps: ## Servis durumu
	$(DC) ps

build: ## İmajları build et (cache'siz)
	$(DC) build --no-cache

rebuild: down build up ## Sıfırdan kur

clean: ## Volume'lar dahil her şeyi sil (DİKKAT: DB veri kaybı)
	$(DC) down -v
	rm -rf storage/

shell-api: ## API container'ında shell
	$(DC) exec api sh

shell-frontend: ## Frontend container'ında shell
	$(DC) exec frontend sh

shell-db: ## Postgres psql shell
	$(DC) exec postgres psql -U applybot -d applybot

test-backend: ## Go testleri çalıştır
	$(DC) exec api go test ./...

backend-mod: ## go mod tidy
	$(DC) exec api go mod tidy

frontend-install: ## npm install (frontend container içinde)
	$(DC) exec frontend npm install
