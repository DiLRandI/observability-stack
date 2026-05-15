COMPOSE ?= docker compose
APP1_DIR := apps/app1
APP2_DIR := apps/app2
APP_URL ?= http://localhost:8080
GRAFANA_URL ?= http://localhost:3000
ALLOY_URL ?= http://localhost:12345
CADVISOR_URL ?= http://localhost:8082

.PHONY: help build up down restart logs ps clean config test fmt tidy app-run smoke urls

help:
	@printf '%s\n' \
		'Targets:' \
		'  make up        Build and start the full observability stack' \
		'  make down      Stop the stack' \
		'  make restart   Restart the stack' \
		'  make logs      Follow all container logs' \
		'  make ps        Show container status' \
		'  make config    Validate the Docker Compose configuration' \
		'  make build     Build Docker images' \
		'  make test      Run Go tests' \
		'  make fmt       Format Go code' \
		'  make tidy      Tidy Go modules' \
		'  make app-run   Run the sample app locally' \
		'  make smoke     Call the app and metrics endpoints' \
		'  make clean     Stop stack and remove volumes' \
		'  make urls      Print local service URLs'

build:
	$(COMPOSE) build

up:
	$(COMPOSE) up -d --build

down:
	$(COMPOSE) down

restart: down up

logs:
	$(COMPOSE) logs -f

ps:
	$(COMPOSE) ps

clean:
	$(COMPOSE) down -v --remove-orphans

config:
	$(COMPOSE) config

test:
	cd $(APP1_DIR) && go test ./...
	cd $(APP2_DIR) && go test ./...

fmt:
	cd $(APP1_DIR) && gofmt -w .
	cd $(APP2_DIR) && gofmt -w .

tidy:
	cd $(APP1_DIR) && go mod tidy
	cd $(APP2_DIR) && go mod tidy

app-run:
	cd $(APP1_DIR) && OTEL_EXPORTER_OTLP_ENDPOINT=$${OTEL_EXPORTER_OTLP_ENDPOINT:-localhost:4317} APP2_URL=$${APP2_URL:-http://localhost:8081/generate} go run .

smoke:
	curl -fsS $(APP_URL) >/dev/null
	curl -fsS $(APP_URL)/metrics >/dev/null

urls:
	@printf '%s\n' \
		'App:     $(APP_URL)' \
		'Grafana: $(GRAFANA_URL)  (admin/admin)' \
		'Alloy:   $(ALLOY_URL)' \
		'cAdvisor: $(CADVISOR_URL)' \
		'Mimir:   http://localhost:9009' \
		'Loki:    http://localhost:3100' \
		'Tempo:   http://localhost:3200'
