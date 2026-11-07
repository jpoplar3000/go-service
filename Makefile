SHELL := /bin/bash
.DEFAULT_GOAL := help

APP          := go-service
IMAGE        ?= ghcr.io/jpoplar3000/$(APP)
VERSION      ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT       ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
DATE         ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
KIND_CLUSTER ?= $(APP)
NAMESPACE    ?= $(APP)
CHART        := deploy/chart

LDFLAGS := -s -w \
	-X github.com/jpoplar3000/$(APP)/internal/version.Version=$(VERSION) \
	-X github.com/jpoplar3000/$(APP)/internal/version.Commit=$(COMMIT) \
	-X github.com/jpoplar3000/$(APP)/internal/version.Date=$(DATE)

##@ Development

.PHONY: run
run: ## Run the service locally
	go run -ldflags "$(LDFLAGS)" ./cmd/$(APP)

.PHONY: test
test: ## Run unit tests with the race detector and coverage
	go test -race -coverprofile=coverage.out ./...

.PHONY: lint
lint: ## Run golangci-lint and helm lint
	golangci-lint run ./...
	helm lint $(CHART)

.PHONY: build
build: ## Build the binary into ./bin
	CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o bin/$(APP) ./cmd/$(APP)

##@ Container

.PHONY: image
image: ## Build the container image
	docker build -t $(IMAGE):$(VERSION) \
		--build-arg VERSION=$(VERSION) --build-arg COMMIT=$(COMMIT) --build-arg DATE=$(DATE) .

##@ Local Kubernetes (kind)

.PHONY: kind-up
kind-up: ## Create a local kind cluster
	kind get clusters | grep -qx $(KIND_CLUSTER) || kind create cluster --name $(KIND_CLUSTER) --wait 60s

.PHONY: kind-deploy
kind-deploy: kind-up image ## Build, load into kind, and deploy with Helm
	kind load docker-image $(IMAGE):$(VERSION) --name $(KIND_CLUSTER)
	helm upgrade --install $(APP) $(CHART) \
		--namespace $(NAMESPACE) --create-namespace \
		--set image.repository=$(IMAGE) --set image.tag=$(VERSION) --set image.pullPolicy=Never \
		--wait --timeout 3m
	helm test $(APP) --namespace $(NAMESPACE) --logs

.PHONY: kind-down
kind-down: ## Delete the local kind cluster
	kind delete cluster --name $(KIND_CLUSTER)

##@ Help

.PHONY: help
help: ## Show this help
	@awk 'BEGIN {FS = ":.*##"; printf "Usage: make <target>\n"} \
		/^[a-zA-Z_-]+:.*?##/ { printf "  \033[36m%-12s\033[0m %s\n", $$1, $$2 } \
		/^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) }' $(MAKEFILE_LIST)
