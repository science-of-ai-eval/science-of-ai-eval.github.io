# Build the symposium site with Go. Run `make help` for targets.
GO   ?= go
OUT  ?= public
ADDR ?= localhost:8080

.DEFAULT_GOAL := build
.PHONY: build serve vet fmt check clean help

build: ## Render the site into $(OUT)/
	$(GO) run ./cmd/site build -out $(OUT)

serve: ## Dev server with rebuild + live reload (ADDR=0.0.0.0:8080 for LAN)
	$(GO) run ./cmd/site serve -out $(OUT) -addr $(ADDR)

vet: ## Run go vet
	$(GO) vet ./...

fmt: ## Format Go sources
	$(GO) fmt ./...

check: vet build ## What CI runs: vet, then build

clean: ## Remove the build output
	rm -rf $(OUT)

help: ## List targets
	@grep -E '^[a-z]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  %-7s %s\n", $$1, $$2}'
