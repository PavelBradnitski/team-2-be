# Makefile for managing microservices

# --- Конфигурация ---

# Имя проекта для тегов Docker
PROJECT_NAME=team-2-be

# Перечисляем все наши сервисы здесь.
# Это единственное место, которое нужно будет обновлять при добавлении нового сервиса.
SERVICES := user-service file-storage-service document-service interaction-service profile-service category-service api-gateway

# .PHONY указывает, что эти цели не являются файлами. Это улучшает производительность.
.PHONY: all build up down logs ps tidy vendor help

# --- Основные команды ---

# Цель по умолчанию, которая будет выполняться, если просто написать 'make'
.DEFAULT_GOAL := help

# 'make build' - соберет все сервисы.
# 'make build service=document-service' - соберет только один сервис.
build:
	@if [ -n "$(service)" ]; then \
		echo "--- Building single service: $(service) ---"; \
		docker build --secret id=git-credentials,src=.git-credentials -f $(service)/Dockerfile -t $(PROJECT_NAME)-$(service) .; \
	else \
		echo "--- Building all services ---"; \
		for s in $(SERVICES); do \
			echo "=> Building $$s..."; \
			docker build --secret id=git-credentials,src=.git-credentials -f $$s/Dockerfile -t $(PROJECT_NAME)-$$s .; \
		done; \
	fi

# 'make up' - пересоберет и запустит все сервисы.
# 'make up service=document-service' - пересоберет и перезапустит ТОЛЬКО document-service.
# Это самая полезная команда для разработки.
up:
	@if [ -n "$(service)" ]; then \
		echo "--- Rebuilding and starting single service: $(service) ---"; \
		docker-compose up -d --build $(service); \
	else \
		echo "--- Building and starting all services ---"; \
		docker-compose up -d --build; \
	fi

# 'make down' - остановит и удалит все контейнеры.
down:
	@echo "--- Stopping all services ---"
	@docker-compose down

# 'make logs' - покажет логи всех сервисов.
# 'make logs service=document-service' - покажет логи только одного сервиса.
logs:
	@echo "--- Tailing logs ---"
	@docker-compose logs -f $(service)

# 'make ps' - покажет статус всех запущенных контейнеров.
ps:
	@docker-compose ps

# --- Вспомогательные команды ---

# 'make tidy' - выполнит 'go mod tidy' для всех сервисов.
tidy:
	@echo "--- Tidying all Go modules ---"
	@for s in $(SERVICES); do \
		echo "=> Tidying $$s..."; \
		(cd $$s && go mod tidy); \
	done

# 'make vendor' - выполнит 'go mod vendor' для всех сервисов.
vendor:
	@if [ -n "$(service)" ]; then \
		(cd $(service) && GOWORK=off go mod vendor); \
	else \
		for s in $(SERVICES); do \
			(cd $$s && GOWORK=off go mod vendor); \
		done; \
	fi

# 'make help' - покажет эту справку.
help:
	@echo "Usage: make <target> [service=<service_name>]"
	@echo ""
	@echo "Targets:"
	@echo "  up           Build and start containers. Use 'service=' to specify one."
	@echo "  down         Stop and remove containers."
	@echo "  build        Build docker images without starting. Use 'service='."
	@echo "  logs         Follow log output. Use 'service='."
	@echo "  ps           List running containers."
	@echo "  tidy         Run 'go mod tidy' in all services."
	@echo "  vendor       Run 'go mod vendor' in all services."
	@echo "  help         Show this help message."
	@echo ""
	@echo "Example: make up service=document-service"