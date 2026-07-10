GO ?= go
PNPM ?= pnpm

.PHONY: build frontend test smoke-docker

build: frontend
	mkdir -p build
	CGO_ENABLED=0 $(GO) build -trimpath -o build/holdfast ./cmd/holdfast

frontend:
	cd web && CI=true $(PNPM) install --frozen-lockfile
	cd web && $(PNPM) build

test:
	$(GO) test ./...

smoke-docker:
	./scripts/smoke-docker.sh
