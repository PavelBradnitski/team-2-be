export GO111MODULE=on
export GOPRIVATE=gitlab.ihub-2pmgames.by/it-camp-2025/*
export GONOSUMDB=gitlab.ihub-2pmgames.by/it-camp-2025/*

.PHONY: deps
deps:
# go mod tidy загружает зависимости, поэтому нужно, чтобы git уже был настроен
	go mod tidy
	go work vendor

.PHONY: auth-update
auth-update: 
# Эта команда теперь будет работать, т.к. git настроен на SSH, а GONOSUMDB отключит проверку на sum.golang.org
	go get -u gitlab.ihub-2pmgames.by/it-camp-2025/team-1-auth-definitions@main 
	@echo "Auth definitions updated"
	$(MAKE) deps