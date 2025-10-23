export GO111MODULE=on
export GOPRIVATE=gitlab.ihub-2pmgames.by/brodnitski.pavel

.PHONY: deps
deps:
	go mod tidy
	go mod vendor

.PHONY: auth-update
auth-update: 
	go get -u gitlab.ihub-2pmgames.by/brodnitski.pavel/auth-definitions@main 
	@echo "Auth definitions updated"
	$(MAKE) deps