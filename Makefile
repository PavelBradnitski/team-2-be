# Makefile for managing microservices

# --- Конфигурация ---

# Имя проекта для тегов Docker
PROJECT_NAME=team-2-be

# Перечисляем все наши сервисы здесь.
# Это единственное место, которое нужно будет обновлять при добавлении нового сервиса.
SERVICES := user-service file-storage-service document-service interaction-service profile-service category-service api-gateway

# .PHONY указывает, что эти цели не являются файлами. Это улучшает производительность.
.PHONY: all build up down logs ps tidy vendor help check-docker check-credentials

# --- Основные команды ---

# Цель по умолчанию, которая будет выполняться, если просто написать 'make'
.DEFAULT_GOAL := help

# --- Вспомогательные функции ---

# Проверка что Docker запущен
check-docker:
	@if ! docker info > /dev/null 2>&1; then \
		echo "Error: Docker is not running. Please start Docker Desktop first."; \
		exit 1; \
	fi

# Проверка наличия git-credentials
check-credentials:
	@if [ ! -f ".git-credentials" ]; then \
		echo "Error: .git-credentials not found"; \
		echo "Please create it with: echo 'https://gitlab-ci-token:YOUR_TOKEN@gitlab.ihub-2pmgames.by' > .git-credentials"; \
		echo "Then run: chmod 600 .git-credentials"; \
		exit 1; \
	fi

# 'make build' - соберет все сервисы.
# 'make build service=document-service' - соберет только один сервис.
build: check-docker check-credentials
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
up: check-docker
	@if [ -n "$(service)" ]; then \
		echo "--- Rebuilding and starting single service: $(service) ---"; \
		docker-compose up -d --build $(service); \
	else \
		echo "--- Building and starting all services ---"; \
		docker-compose up -d --build; \
	fi

# 'make down' - остановит и удалит все контейнеры.
down: check-docker
	@echo "--- Stopping all services ---"
	@-docker-compose down 2>/dev/null || echo "Docker-compose not available, stopping manually..."
	@-docker ps -a --filter "name=team-2-be" --format "{{.Names}}" | xargs -r docker stop 2>/dev/null || echo "No containers to stop"
	@-docker ps -a --filter "name=team-2-be" --format "{{.Names}}" | xargs -r docker rm 2>/dev/null || echo "No containers to remove"
	@echo "All services stopped and removed"

# 'make logs' - покажет логи всех сервисов.
# 'make logs service=document-service' - покажет логи только одного сервиса.
logs: check-docker
	@echo "--- Tailing logs ---"
	@docker-compose logs -f $(service)

# 'make ps' - покажет статус всех запущенных контейнеров.
ps: check-docker
	@echo "--- Checking containers ---"
	@-docker-compose ps 2>/dev/null || echo "Docker-compose not available, using fallback..."
	@echo ""
	@echo "--- All project containers ---"
	@docker ps -a --filter "name=team-2-be" --format "table {{.Names}}\t{{.Status}}\t{{.Ports}}" 2>/dev/null || echo "Cannot list containers"

# --- Вспомогательные команды ---

# 'make tidy' - выполнит 'go mod tidy' для всех сервисов.
tidy:
	@echo "--- Tidying all Go modules ---"
	@for s in $(SERVICES); do \
		if [ -d "$$s" ] && [ -f "$$s/go.mod" ]; then \
			echo "=> Tidying $$s..."; \
			(cd $$s && go mod tidy); \
			echo "✓ Tidy completed for $$s"; \
		else \
			echo "✗ Skipping $$s: directory or go.mod missing"; \
		fi; \
	done
	@echo "--- All modules tidied ---"

# 'make vendor' - выполнит 'go mod vendor' для всех сервисов.
vendor:
	@if [ -n "$(service)" ]; then \
		if [ -d "$(service)" ] && [ -f "$(service)/go.mod" ]; then \
			echo "--- Creating vendor for $(service) ---"; \
			(cd $(service) && GOWORK=off go mod vendor); \
			if [ -d "$(service)/vendor" ]; then \
				echo "✓ Vendor created for $(service)"; \
			else \
				echo "✗ Failed to create vendor for $(service)"; \
			fi; \
		else \
			echo "✗ Service $(service) not found or no go.mod"; \
		fi; \
	else \
		echo "--- Creating vendor for all services ---"; \
		for s in $(SERVICES); do \
			if [ -d "$$s" ] && [ -f "$$s/go.mod" ]; then \
				echo "=> Creating vendor for $$s..."; \
				(cd $$s && GOWORK=off go mod vendor); \
				if [ -d "$$s/vendor" ]; then \
					echo "✓ Vendor created for $$s"; \
				else \
					echo "✗ Failed to create vendor for $$s"; \
				fi; \
			else \
				echo "✗ Skipping $$s: directory or go.mod missing"; \
			fi; \
		done; \
		echo "--- Vendor creation completed ---"; \
	fi

# Очистка Docker кэша
clean-docker:
	@echo "--- Cleaning Docker cache ---"
	@docker system prune -f
	@echo "Docker cache cleaned"

# Проверка структуры сервисов
check-services:
	@echo "--- Checking services structure ---"
	@for s in $(SERVICES); do \
		if [ -d "$$s" ]; then \
			if [ -f "$$s/Dockerfile" ]; then \
				if [ -f "$$s/go.mod" ]; then \
					if [ -f "$$s/cmd/main.go" ]; then \
						echo "✓ $$s: OK"; \
					else \
						echo "✗ $$s: cmd/main.go missing"; \
					fi; \
				else \
					echo "✗ $$s: go.mod missing"; \
				fi; \
			else \
				echo "✗ $$s: Dockerfile missing"; \
			fi; \
		else \
			echo "✗ $$s: directory missing"; \
		fi; \
	done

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
	@echo "  clean-docker Clean Docker cache"
	@echo "  check-services Check structure of all services"
	@echo "  help         Show this help message."
	@echo ""
	@echo "Example: make up service=document-service"
	@echo "Example: make check-services"