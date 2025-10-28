
# Переменные
PROJECT_NAME=team-2-be

# Перечисляем все наши сервисы здесь
SERVICES := user-service file-storage-service document-service interaction-service

# Цель для сборки всех образов
build:
	@echo "Building user-service..."
	@docker build --secret id=git-credentials,src=git-credentials -f user-service/Dockerfile -t $(PROJECT_NAME)-user-service .
	@echo "Building file-storage-service..."
	@docker build --secret id=git-credentials,src=git-credentials -f file-storage-service/Dockerfile -t $(PROJECT_NAME)-file-storage-service .
	@echo "Building document-service..."
	@docker build --secret id=git-credentials,src=git-credentials -f document-service/Dockerfile -t $(PROJECT_NAME)-document-service .
	@echo "Building interaction-service..."
	@docker build --secret id=git-credentials,src=git-credentials -f interaction-service/Dockerfile -t $(PROJECT_NAME)-interaction-service .

# Цель для запуска проекта
up:
	docker-compose up -d

# Цель для остановки проекта
down:
	docker-compose down

# Пересборка и запуск
rebuild: build up

.PHONY: build up down rebuild



# .PHONY означает, что 'tidy' - это имя команды, а не файла
.PHONY: tidy

# Описываем, что делает команда 'tidy'
tidy:
	@echo "--- Tidying all Go modules ---"
	@for service in $(SERVICES); do \
		echo "=> Tidying $$service..."; \
		(cd $$service && go mod tidy); \
	done
	@echo "--- Done ---"