# AGENTS.md — rules for AI coding agents (Claude, Gemini, Codex, …)

`CLAUDE.md` and `GEMINI.md` both import this file. Edit rules **here only**.

## Project

PointFlow ingests LiDAR powerline surveys (`.las`), tiles them, and flags vegetation that
encroaches on conductor clearance.

```
client ──POST /surveys──▶ ingestion-api ──presigned PUT──▶ S3/MinIO
       ──POST /confirm──▶ ingestion-api ──pointflow.survey.uploaded──▶ tile-worker
                                         ◀──pointflow.tile.processed── tile-worker
       ──GET /report────▶ ingestion-api (Postgres/PostGIS)
```

| Path                     | What                                   | Stack |
|--------------------------|----------------------------------------|-------|
| `contracts/events.md`    | Kafka event contracts (source of truth) | — |
| `services/ingestion-api` | REST API, presigned URLs, report aggregation | Java 21, Spring Boot 3, Maven Wrapper |
| `services/tile-worker`   | LAS streaming, tiling, clearance checks | Go 1.27+ |
| `infra/terraform`        | AWS (ap-southeast-2): S3, ECR, RDS, ECS Fargate, IAM, Budget | Terraform |
| `deploy/k8s`             | Kustomize base/overlays + ArgoCD Application | Kubernetes / ArgoCD |
| `.github/workflows`      | CI/CD                                   | GitHub Actions |

## Hard rules

1. **Follow `contracts/events.md` strictly.** Topic names, field names, types, enums,
   partition key (`surveyId`) and DLQ headers must match it exactly. If a change needs a
   contract change, update `contracts/events.md` first (bump its version + changelog), then
   every producer and consumer in the same change.
2. **Build in vertical slices.** Each change should deliver one thin, end-to-end, testable
   behaviour (API → storage → event → consumer → report) rather than a whole layer at once.
   Every slice ships with tests.
3. **Never run `terraform apply` (or `make tf-apply`) without first showing the full
   `terraform plan` output to the human and waiting for explicit approval.** The same applies
   to `terraform destroy` / `make tf-destroy`. `make tf-apply` only applies the saved
   `tfplan` produced by `make tf-plan`.
4. **Never commit AWS credentials** or any secret (access keys, session tokens, DB passwords,
   `.tfvars` with secrets, `.env`). Use `.env.example` / `terraform.tfvars.example` with
   placeholders. Local MinIO creds (`minioadmin`) are dev-only defaults and must never be used
   outside docker-compose.
5. **Human-owned TODOs.** The functions marked `TODO(human)` in `services/tile-worker`
   are intentionally left for the human to implement. Do not implement them unless the human
   explicitly asks. Helpers around them may be improved.

## Versions

- Java **21** (not 17), Spring Boot **3.x**, build with `./mvnw` (never a global `mvn`).
- Go **1.27+** (not 1.22).
- Kafka **3.8** in KRaft mode, PostGIS **16**.

## Local dev

- `make up` starts PostGIS, MinIO and Kafka. Kafka listeners:
  - `kafka:9092` — for containers on the compose network
  - `localhost:29092` — for processes/tests on the host machine
- MinIO API `localhost:9000`, console `localhost:9001`. Postgres `localhost:5432`.
- `make test` runs both test suites (Testcontainers needs a running Docker daemon).

## Conventions

- Java: package `com.pointflow.ingestion`; JDBC via `JdbcTemplate`; schema via Flyway
  migrations in `src/main/resources/db/migration` (never edit an applied migration).
- Go: standard layout (`cmd/`, `internal/`); integration tests behind the `integration`
  build tag; errors wrapped with `%w`.
- Commits: small, imperative subject line, one slice per commit where possible.
