.PHONY: help run run-dev run-test run-prod build test test-coverage lint clean \
        migrate-up deps \
        docker-build docker-run docker-stop docker-logs docker-clean \
        docker-dev docker-dev-stop docker-test \
        monitoring-up monitoring-down monitoring-logs \
        kafka-up kafka-down producer-start producer-stop \
        lb-active-active lb-active-passive

# =============================================================================
# Help
# =============================================================================
help:
	@echo "Available commands:"
	@echo ""
	@echo "  Local development:"
	@echo "    make deps          - Download dependencies"
	@echo "    make run           - Run with default config (dev)"
	@echo "    make run-dev       - Run in development mode"
	@echo "    make run-test      - Run in test mode"
	@echo "    make run-prod      - Run in production mode"
	@echo "    make build         - Build the application"
	@echo "    make test          - Run tests"
	@echo "    make test-coverage - Run tests with coverage report"
	@echo "    make lint          - Run linter"
	@echo "    make clean         - Full cleanup (docker + build artifacts)"
	@echo ""
	@echo "  Database:"
	@echo "    make migrate-up      - Apply migrations (prod)"
	@echo "    make migrate-up-dev  - Apply migrations (dev)"
	@echo "    make migrate-up-test - Apply migrations (test)"
	@echo ""
	@echo "  Docker:"
	@echo "    make docker-build    - Build Docker image"
	@echo "    make docker-run      - Run with docker-compose (prod)"
	@echo "    make docker-stop     - Stop docker-compose"
	@echo "    make docker-logs     - View container logs"
	@echo "    make docker-clean    - Remove containers and volumes"
	@echo "    make docker-dev      - Run dev environment with hot reload"
	@echo "    make docker-dev-stop - Stop dev environment"
	@echo "    make docker-test     - Run tests in Docker"
	@echo ""
	@echo "  Monitoring:"
	@echo "    make monitoring-up   - Start monitoring stack (Prometheus, Grafana)"
	@echo "    make monitoring-down - Stop monitoring stack"
	@echo "    make monitoring-logs - View monitoring logs"
	@echo ""
	@echo "  Load Balancing & Kafka:"
	@echo "    make kafka-up           - Start Kafka + full stack with LB"
	@echo "    make kafka-down         - Stop Kafka stack"
	@echo "    make producer-start     - Start event producer"
	@echo "    make producer-stop      - Stop event producer"
	@echo "    make lb-active-active   - Switch to active/active mode"
	@echo "    make lb-active-passive  - Switch to active/passive mode"
	@echo "    make kafka-ui           - Open Kafka UI"

# =============================================================================
# Local development
# =============================================================================
deps:
	go mod download
	go mod tidy

run: run-dev

run-dev:
	go run cmd/server/main.go -env=dev

run-test:
	go run cmd/server/main.go -env=test

run-prod:
	go run cmd/server/main.go -env=prod

build:
	CGO_ENABLED=0 go build -ldflags="-w -s" -o bin/audit-service cmd/server/main.go

build-all:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o bin/audit-service-linux-amd64 cmd/server/main.go
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -ldflags="-w -s" -o bin/audit-service-darwin-amd64 cmd/server/main.go
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -ldflags="-w -s" -o bin/audit-service-darwin-arm64 cmd/server/main.go

test:
	go test -v -race ./...

test-coverage:
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

lint:
	golangci-lint run ./...

clean:
	@echo "Stopping Docker containers..."
	-docker compose --profile producer --profile monitoring --profile tools --profile passive down -v --remove-orphans
	@echo "Removing build artifacts..."
	rm -rf bin/
	rm -rf tmp/
	rm -f coverage.out coverage.html
	@echo "Done!"

# =============================================================================
# Database migrations
# =============================================================================
migrate-up:
	psql -U postgres -d audit_service -f migrations/001_init_schema.sql

migrate-up-dev:
	psql -U postgres -d audit_service_dev -f migrations/001_init_schema.sql

migrate-up-test:
	psql -U postgres -d audit_service_test -f migrations/001_init_schema.sql

# =============================================================================
# Docker commands
# =============================================================================
DOCKER_IMAGE_NAME := audit-service
DOCKER_IMAGE_TAG := latest

docker-build:
	docker build -t $(DOCKER_IMAGE_NAME):$(DOCKER_IMAGE_TAG) --target production .

docker-build-dev:
	docker build -t $(DOCKER_IMAGE_NAME):dev -f Dockerfile.dev .

docker-run:
	docker-compose up -d

docker-stop:
	docker-compose down

docker-logs:
	docker-compose logs -f

docker-clean:
	docker-compose down -v --rmi local
	docker system prune -f

docker-dev:
	docker-compose --profile dev up -d postgres-dev app-dev

docker-dev-stop:
	docker-compose --profile dev down

docker-test:
	docker build --target tester -t $(DOCKER_IMAGE_NAME):test .
	@echo "Tests passed!"

docker-shell:
	docker run -it --rm $(DOCKER_IMAGE_NAME):$(DOCKER_IMAGE_TAG) /bin/sh

# =============================================================================
# CI/CD helpers
# =============================================================================
ci-lint:
	golangci-lint run --timeout=5m ./...

ci-test:
	go test -v -race -coverprofile=coverage.out ./...

ci-build:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o audit-service cmd/server/main.go

# =============================================================================
# Monitoring
# =============================================================================
monitoring-up:
	docker-compose --profile monitoring up -d

monitoring-down:
	docker-compose --profile monitoring down

monitoring-logs:
	docker-compose --profile monitoring logs -f prometheus grafana otel-collector

monitoring-restart:
	docker-compose --profile monitoring restart

# =============================================================================
# Load Balancing & Kafka
# =============================================================================
kafka-up:
	docker-compose up -d zookeeper kafka postgres nginx app-1 app-2
	@echo "Waiting for services to start..."
	@sleep 10
	@echo "Stack is ready!"
	@echo "  - Load Balancer: http://localhost"
	@echo "  - Kafka: localhost:9092"

kafka-down:
	docker-compose down

producer-start:
	docker-compose --profile producer up -d producer
	@echo "Producer started. Sending events to Kafka..."

producer-stop:
	docker-compose --profile producer stop producer

producer-logs:
	docker-compose --profile producer logs -f producer

kafka-ui:
	docker-compose --profile tools up -d kafka-ui
	@echo "Kafka UI: http://localhost:8090"

lb-active-active:
	cp nginx/nginx.conf nginx/nginx.conf.bak 2>/dev/null || true
	@echo "Active/Active mode is default. Nginx config unchanged."
	docker-compose restart nginx
	@echo "Load balancer restarted in Active/Active mode"

lb-active-passive:
	cp nginx/nginx.conf nginx/nginx.conf.bak 2>/dev/null || true
	cp nginx/nginx-active-passive.conf nginx/nginx.conf
	docker-compose --profile passive up -d app-standby
	docker-compose restart nginx
	@echo "Load balancer switched to Active/Passive mode"
	@echo "  - Primary: app-1"
	@echo "  - Standby: app-standby (backup)"

lb-status:
	@echo "=== Nginx Status ==="
	@curl -s http://localhost/nginx_status || echo "Nginx not running"
	@echo ""
	@echo "=== Backend Health ==="
	@curl -s http://localhost/health && echo " - Load Balancer OK" || echo " - Load Balancer FAIL"

scale-up:
	docker-compose up -d --scale app-1=1 --scale app-2=1
	@echo "Scaled to 2 instances"

full-stack:
	docker-compose up -d zookeeper kafka postgres nginx app-1 app-2
	docker-compose --profile producer up -d producer
	docker-compose --profile monitoring up -d prometheus grafana
	docker-compose --profile tools up -d kafka-ui
	@echo ""
	@echo "Full stack started:"
	@echo "  - API (via LB):    http://localhost"
	@echo "  - Kafka UI:        http://localhost:8090"
	@echo "  - Prometheus:      http://localhost:9090"
	@echo "  - Grafana:         http://localhost:3000 (admin/admin)"

full-stack-down:
	docker-compose --profile producer --profile monitoring --profile tools down
