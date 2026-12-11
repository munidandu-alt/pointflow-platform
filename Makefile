# PointFlow platform — developer entry points.
# On Windows run from Git Bash (make via `winget install ezwinports.make` or `choco install make`).

SHELL        := bash
COMPOSE      ?= docker compose
JAVA_DIR     := services/ingestion-api
GO_DIR       := services/tile-worker
TF_DIR       := infra/terraform
API_URL      ?= http://localhost:8080
# -race needs cgo (a C compiler); enabled automatically where available (Linux/macOS/CI).
RACE         ?= $(shell [ "$$(go env CGO_ENABLED 2>/dev/null)" = 1 ] && echo -race)

.PHONY: help up down test test-java test-go seed tf-plan tf-apply tf-destroy

help: ## List targets
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN{FS=":.*?## "}{printf "  %-12s %s\n",$$1,$$2}'

up: ## Start PostGIS, MinIO, Kafka (KRaft) and create bucket/topics
	$(COMPOSE) up -d --wait postgis kafka && $(COMPOSE) up -d minio
	$(COMPOSE) up minio-init kafka-init
	@echo "Kafka: kafka:9092 (containers) | localhost:29092 (host)  MinIO: http://localhost:9001  Postgres: localhost:5432"

down: ## Stop the local stack (keeps volumes; use `docker compose down -v` to wipe)
	$(COMPOSE) --profile apps down

test: test-java test-go ## Run all test suites

test-java: ## Java unit + Testcontainers integration tests
	cd $(JAVA_DIR) && ./mvnw -B verify

test-go: ## Go unit tests + testcontainers-go integration tests
	cd $(GO_DIR) && go vet ./... && go test $(RACE) ./... && go test $(RACE) -tags=integration ./...

seed: ## Generate a synthetic .las survey and push it through the API (needs `make up` + running ingestion-api)
	cd $(GO_DIR) && go run ./cmd/lasgen -out ../../.seed/sample.las
	./scripts/seed.sh $(API_URL) .seed/sample.las

tf-plan: ## terraform init + plan, saved to infra/terraform/tfplan (review it!)
	cd $(TF_DIR) && terraform init -input=false && terraform plan -input=false -out=tfplan

tf-apply: ## Apply the SAVED plan from `make tf-plan` only (human approval required, see AGENTS.md)
	@test -f $(TF_DIR)/tfplan || { echo "No saved plan. Run 'make tf-plan' and review it first."; exit 1; }
	cd $(TF_DIR) && terraform show -no-color tfplan | tail -n 40
	@read -r -p "Apply the plan above? Type 'yes' to continue: " ans && [ "$$ans" = "yes" ]
	cd $(TF_DIR) && terraform apply -input=false tfplan && rm -f tfplan

tf-destroy: ## Destroy all AWS resources (interactive confirmation)
	cd $(TF_DIR) && terraform plan -destroy -input=false
	@read -r -p "Destroy everything above? Type 'destroy' to continue: " ans && [ "$$ans" = "destroy" ]
	cd $(TF_DIR) && terraform destroy -input=false -auto-approve
