# PointFlow Platform

LiDAR powerline-corridor processing: upload a `.las` survey, split it into spatial tiles, measure
vegetation-to-conductor clearance, and get a risk report.

```
client ──POST /api/v1/surveys──────────▶ ingestion-api ──presigned PUT URL──▶ client ──PUT .las──▶ S3 / MinIO
client ──POST /api/v1/surveys/{id}/confirm▶ ingestion-api ──pointflow.survey.uploaded──▶ tile-worker
                                                                                      │ stream .las from S3
                                                                                      │ tile (errgroup pool)
                                                                                      │ clearance per tile
            ingestion-api ◀──────────── pointflow.tile.processed (one per tile) ──────┘   failures → pointflow.tile.dlq
client ──GET /api/v1/surveys/{id}/report▶ ingestion-api (Postgres + PostGIS)
```

| Component | Path | Stack |
|---|---|---|
| Event contracts (source of truth) | [`contracts/events.md`](contracts/events.md) | JSON over Kafka, key = `surveyId` |
| Ingestion API | [`services/ingestion-api`](services/ingestion-api) | Java 21, Spring Boot 3.5, Maven Wrapper, JDBC + Flyway, AWS SDK v2, spring-kafka |
| Tile worker | [`services/tile-worker`](services/tile-worker) | Go 1.27, kafka-go, aws-sdk-go-v2, errgroup, testcontainers-go |
| AWS infra | [`infra/terraform`](infra/terraform) | S3, ECR, RDS Postgres 16, ECS Fargate, IAM (+ GitHub OIDC), $20 Budget — ap-southeast-2 |
| GitOps | [`deploy/k8s`](deploy/k8s) | Kustomize base/overlays + ArgoCD `Application` |
| CI/CD | [`.github/workflows/ci-cd.yml`](.github/workflows/ci-cd.yml) | test → build/push to ECR → bump image tags for ArgoCD |

AI agents: read [`AGENTS.md`](AGENTS.md) (imported by `CLAUDE.md` and `GEMINI.md`).

## Quick start

Prereqs: Docker, Java 21, Go 1.27+, GNU make (Windows: `winget install ezwinports.make`, run from Git Bash),
`jq` for `make seed`, Terraform ≥ 1.6 for infra.

```bash
make up          # PostGIS 16, MinIO, Kafka 3.8 (KRaft) + bucket and topics
make test        # Java + Go suites (Testcontainers needs Docker running)

# run the API on the host (talks to localhost:29092 / :5432 / :9000)
cd services/ingestion-api && ./mvnw spring-boot:run

# or run everything in containers
docker compose --profile apps up -d --build

make seed        # generate a synthetic corridor .las and push it through the API
make down
```

| Service | From host | From containers |
|---|---|---|
| Kafka | `localhost:29092` | `kafka:9092` |
| PostGIS | `localhost:5432` (pointflow/pointflow) | `postgis:5432` |
| MinIO API / console | `localhost:9000` / `localhost:9001` (minioadmin/minioadmin) | `minio:9000` |
| ingestion-api | `localhost:8080` | `ingestion-api:8080` |

All credentials above are **local dev only**.

Local LiDAR files: put them in `./data/dales/` (git-ignored); the `tile-worker` container sees them
read-only at `/data/dales`.

### Make targets

| Target | What it does |
|---|---|
| `up` / `down` | start / stop the local stack |
| `test` | `test-java` + `test-go` |
| `test-java` | `./mvnw verify` — unit tests (`*Test`) + Testcontainers ITs (`*IT`: PostGIS, Kafka, MinIO) |
| `test-go` | `go vet`, unit tests, then `-tags=integration` testcontainers-go tests (`-race` when cgo is available) |
| `seed` | `go run ./cmd/lasgen` + `scripts/seed.sh` (create → upload → confirm → poll report) |
| `tf-plan` | `terraform init && terraform plan -out=tfplan` |
| `tf-apply` | applies **only** the saved `tfplan`, after an explicit `yes` |
| `tf-destroy` | shows a destroy plan, requires typing `destroy` |

## API

```http
POST /api/v1/surveys
{"utilityId":"ausnet","corridorName":"Kinglake 66kV","tileGridSizeMeters":50,"clearanceThresholdMeters":3}
→ 201 {"surveyId", "status":"PENDING_UPLOAD", "s3Bucket", "s3Key", "uploadUrl", "uploadMethod":"PUT", "uploadUrlExpiresAt"}

PUT <uploadUrl>   (raw .las bytes, straight to S3/MinIO)

POST /api/v1/surveys/{id}/confirm
→ 202 {"surveyId", "eventId", "status":"UPLOADED"}   idempotent: same eventId, published once
→ 409 if the object is not in the bucket yet, 404 unknown survey

GET /api/v1/surveys/{id}/report
→ 200 {"status": PENDING_UPLOAD|UPLOADED|PROCESSING|COMPLETE, "totalTiles", "tilesProcessed",
       "pointCount", "encroachmentCount", "maxRiskSeverity", "riskZones":[{tileIndex,minX,minY,maxX,maxY,minClearanceMeters,classification}]}
```

Idempotency: `confirm` locks the survey row and stores the `eventId`; the `pointflow.tile.processed`
consumer records every `eventId` in `processed_events` in the same transaction as its side effects, so
redeliveries are no-ops. Poison/failed records go to `pointflow.tile.dlq` with the `dlq.*` headers from
the contract.

## Your TODOs (tile-worker)

Three core functions are intentionally left as `TODO(human)` stubs that return `ErrNotImplemented`.
Their tests already exist and **skip** until you implement them, then turn into real assertions:

| # | Function | Tests |
|---|---|---|
| (a) | `SplitIntoTiles` in `services/tile-worker/internal/tiling/tiler.go` — errgroup bounded worker pool | `internal/tiling/tiler_test.go` |
| (b) | `CheckTile` in `services/tile-worker/internal/clearance/clearance.go` — vegetation clearance per tile | `internal/clearance/clearance_test.go` |
| (c) | `(*Consumer).Run` in `services/tile-worker/internal/consumer/consumer.go` — manual commit, 3-try backoff, DLQ | `internal/consumer/consumer_test.go`, `internal/consumer/consumer_integration_test.go` |

Each stub's doc comment is the spec. Run `go test ./internal/... -v` to watch the `SKIP`s turn into `PASS`es.

## MinIO images

MinIO stopped publishing the `minio/minio` and `minio/mc` images (Docker Hub and Quay). PointFlow uses
the community-maintained Pigsty builds, pinned: `pgsty/minio:RELEASE.2026-08-04T00-00-00Z` and
`pgsty/mc:RELEASE.2026-12-07T07-00-00Z` (drop-in: same entrypoint and API). Every reference is overridable:

| Where | Variable |
|---|---|
| `docker-compose.yml` | `MINIO_IMAGE`, `MC_IMAGE` (env or `.env`) |
| Java ITs, Go integration tests | `TC_MINIO_IMAGE` |
| GitHub Actions | repository variable `TC_MINIO_IMAGE` |

## AWS (ap-southeast-2)

```bash
cp infra/terraform/terraform.tfvars.example infra/terraform/terraform.tfvars   # set budget_alert_email
aws sso login            # or any credential source — never commit keys
make tf-plan             # review the plan
make tf-apply            # only after you've approved the plan
```

Cost notes for the **$20/month** budget: default VPC with public subnets (no NAT gateway, no ALB),
`db.t4g.micro` single-AZ RDS, 7-day log retention, ECS services created with `desired_count = 0`
(scale up deliberately). Kafka (MSK) is **not** provisioned — it would exceed the budget; point
`kafka_bootstrap_servers` at an external/serverless cluster. The budget emails at 80% / 100% actual
and 100% forecast.

CI deploys: after `apply`, set the repository variable `AWS_ROLE_ARN` to `terraform output github_ci_role_arn`.
Pushes to `main` then build both images, push them to ECR via GitHub OIDC, and commit the new tags to
`deploy/k8s/overlays/dev`, which ArgoCD (`deploy/k8s/argocd/`) syncs.
