.PHONY: build test clean install run help coverage lint format vet

# Variables
BINARY_NAME=ravinit
MAIN_PATH=./main.go
BUILD_DIR=./bin
VERSION?=dev
COMMIT?=$(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
DATE?=$(shell date +%Y%m%d-%H%M%S)

# Colores para output
GREEN=\033[0;32m
YELLOW=\033[1;33m
RED=\033[0;31m
NC=\033[0m # No Color

help: ## Muestra esta ayuda
	@echo "Comandos disponibles:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  $(GREEN)%-15s$(NC) %s\n", $$1, $$2}'

build: ## Compila el binario
	@echo "$(YELLOW)Compilando $(BINARY_NAME)...$(NC)"
	@mkdir -p $(BUILD_DIR)
	@go build -trimpath -ldflags "-s -w -X main.version=$(VERSION) -X main.commit=$(COMMIT) -X main.date=$(DATE)" -o $(BUILD_DIR)/$(BINARY_NAME) $(MAIN_PATH)
	@echo "$(GREEN)✓ Binario compilado en $(BUILD_DIR)/$(BINARY_NAME)$(NC)"

install: ## Instala el binario en $GOPATH/bin
	@echo "$(YELLOW)Instalando $(BINARY_NAME)...$(NC)"
	@go install -trimpath -ldflags "-s -w -X main.version=$(VERSION) -X main.commit=$(COMMIT) -X main.date=$(DATE)" $(MAIN_PATH)
	@echo "$(GREEN)✓ $(BINARY_NAME) instalado$(NC)"

test: ## Ejecuta los tests
	@echo "$(YELLOW)Ejecutando tests...$(NC)"
	@go test -v ./...
	@echo "$(GREEN)✓ Tests completados$(NC)"

test-coverage: ## Ejecuta tests con cobertura
	@echo "$(YELLOW)Ejecutando tests con cobertura...$(NC)"
	@go test -v -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "$(GREEN)✓ Reporte de cobertura generado en coverage.html$(NC)"

test-verbose: ## Ejecuta tests en modo verbose
	@echo "$(YELLOW)Ejecutando tests en modo verbose...$(NC)"
	@go test -v -race ./...

test-benchmark: ## Ejecuta benchmarks
	@echo "$(YELLOW)Ejecutando benchmarks...$(NC)"
	@go test -bench=. -benchmem ./...

lint: ## Ejecuta el linter
	@echo "$(YELLOW)Ejecutando linter...$(NC)"
	@if command -v golangci-lint > /dev/null; then \
		golangci-lint run; \
	else \
		echo "$(YELLOW)golangci-lint no está instalado. Instalando...$(NC)"; \
		curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $$(go env GOPATH)/bin; \
		golangci-lint run; \
	fi

format: ## Formatea el código
	@echo "$(YELLOW)Formateando código...$(NC)"
	@go fmt ./...
	@echo "$(GREEN)✓ Código formateado$(NC)"

vet: ## Ejecuta go vet
	@echo "$(YELLOW)Ejecutando go vet...$(NC)"
	@go vet ./...
	@echo "$(GREEN)✓ go vet completado$(NC)"

clean: ## Limpia archivos generados
	@echo "$(YELLOW)Limpiando...$(NC)"
	@rm -rf $(BUILD_DIR)
	@rm -f coverage.out coverage.html
	@find . -type d -name "test-project*" -exec rm -rf {} + 2>/dev/null || true
	@echo "$(GREEN)✓ Limpieza completada$(NC)"

run: build ## Compila y ejecuta el binario
	@echo "$(YELLOW)Ejecutando $(BINARY_NAME)...$(NC)"
	@$(BUILD_DIR)/$(BINARY_NAME)

dev: ## Ejecuta en modo desarrollo (requiere air)
	@if command -v air > /dev/null; then \
		air; \
	else \
		echo "$(RED)Air no está instalado. Instálalo con: go install github.com/cosmtrek/air@latest$(NC)"; \
		make run; \
	fi

# Comandos para distribución
release-snapshot: ## Crea un snapshot de release (para testing)
	@if command -v goreleaser > /dev/null; then \
		goreleaser release --snapshot --clean; \
	else \
		echo "$(RED)GoReleaser no está instalado. Instálalo con: go install github.com/goreleaser/goreleaser@latest$(NC)"; \
	fi

release: ## Crea un release (requiere tag de git)
	@if command -v goreleaser > /dev/null; then \
		goreleaser release --clean; \
	else \
		echo "$(RED)GoReleaser no está instalado. Instálalo con: go install github.com/goreleaser/goreleaser@latest$(NC)"; \
	fi

# Comandos de desarrollo
deps: ## Descarga dependencias
	@echo "$(YELLOW)Descargando dependencias...$(NC)"
	@go mod download
	@go mod tidy
	@echo "$(GREEN)✓ Dependencias descargadas$(NC)"

deps-update: ## Actualiza dependencias
	@echo "$(YELLOW)Actualizando dependencias...$(NC)"
	@go get -u ./...
	@go mod tidy
	@echo "$(GREEN)✓ Dependencias actualizadas$(NC)"

# Verificación completa antes de commit
check: format vet test lint ## Ejecuta todas las verificaciones
	@echo "$(GREEN)✓ Todas las verificaciones completadas$(NC)"

# Default target
.DEFAULT_GOAL := help

