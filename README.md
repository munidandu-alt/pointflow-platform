# PointFlow Platform

PointFlow checks a classified LiDAR survey for vegetation close to power lines. Upload a `.las` file, choose a clearance threshold in metres, and retrieve a report with flagged points, risk zones and the highest severity in the survey.

The [Spring Boot API](services/ingestion-api) manages uploads and reports. The [Go worker](services/tile-worker) partitions the point cloud and calculates clearances. They exchange [Kafka events](contracts/events.md), so clients can poll for progress while the worker runs.

## Run a sample survey

Use Docker with Compose, Go 1.27+, GNU Make, Bash, `curl` and `jq`. On Windows, run the commands in Git Bash. The demo uses synthetic data and local services. You do not need an AWS account.

```bash
docker compose --profile apps up -d --build
docker compose --profile apps ps
```

Wait for the API to start. Once `curl -fsS http://localhost:8080/actuator/health` reports `UP`, run this from the repository root.

```bash
make seed
```

The [generator](services/tile-worker/cmd/lasgen/main.go) builds a 300 m corridor with three wires and 40 trees. The [demo script](scripts/seed.sh) creates a survey, uploads the file to MinIO, confirms the upload and polls for the report.

With the default seed of 42, a 50 m grid and a 3 m threshold, the worker produces these results.

| Points | Nonempty tiles | Points below threshold | Risk zones | Highest severity |
| ---: | ---: | ---: | ---: | --- |
| 36,164 | 14 | 324 | 10 | `CRITICAL` |

If the report is still pending after a minute, check `docker compose --profile apps logs tile-worker ingestion-api`. Use the printed survey ID to fetch the report again. Run `make down` to stop the stack and retain the data volumes.

## How the report is built

| Request | Result |
| --- | --- |
| `POST /api/v1/surveys` | Returns `201`, a survey ID, a temporary `uploadUrl` and its expiry. The initial status is `PENDING_UPLOAD`. |
| `PUT` to the returned URL | Sends the raw LAS bytes directly to S3 or MinIO. Keep this URL private until it expires. |
| `POST /api/v1/surveys/{id}/confirm` | Checks that the object exists, records the event ID and publishes `pointflow.survey.uploaded`. Returns `202` on success, `409` if the upload is missing or `404` for an unknown ID. |
| `GET /api/v1/surveys/{id}/report` | Returns processing status, tile progress, point counts, maximum severity and the bounding boxes and minimum clearances of risk zones. |

For example, the sample uses this request body when it creates a survey.

```json
{
  "utilityId": "demo-utility",
  "corridorName": "Demo 66kV Corridor",
  "tileGridSizeMeters": 50,
  "clearanceThresholdMeters": 3
}
```

Repeated confirmations return the stored event ID. The [consumer](services/tile-worker/internal/consumer/consumer.go) makes up to three processing attempts and commits its offset only after writing results or a dead-letter record. The [worker](services/tile-worker/internal/pipeline/pipeline.go) assigns each tile a deterministic event ID. The [API](services/ingestion-api/src/main/java/com/pointflow/ingestion/service/TileResultService.java) records that ID and updates the report in one transaction, so redelivery does not inflate counts.

### How to interpret the result

The [clearance check](services/tile-worker/internal/clearance/clearance.go) compares vegetation points (LAS classes 3–5) with conductor points (class 14) in **the same tile**. A 3D spatial index narrows the search. A point is flagged when the nearest conductor is strictly closer than the threshold.

- A conductor just across a tile boundary can be missed. Changing grid size can therefore change the result.
- The worker measures distances to sampled points. Gaps in the survey or incorrect classifications affect the report.
- Use uncompressed LAS data with coordinates in metres. The worker reads the point set into memory before [tiling](services/tile-worker/internal/tiling/tiler.go).

Use the report for initial screening. Verify any result independently before making field decisions.

## Development and tests

```bash
bash scripts/test-local.sh  # Verify local ports and demo output without starting services
make test-java   # JDK 21, Maven Wrapper, unit tests and Testcontainers integration tests
make test-go     # go vet, unit tests and integration tests
make test        # both suites
```

Docker must be running for the integration tests. For a quick worker check without Docker, run `go test ./...` from `services/tile-worker`.

To develop the API on the host, run `make up` for infrastructure, then `cd services/ingestion-api` and `./mvnw spring-boot:run`. This starts the API alone. Completing a survey also requires a worker. Use the Compose demo above for the full flow.

| Service | On the host | Inside Compose |
| --- | --- | --- |
| API | `localhost:8080` | `ingestion-api:8080` |
| Kafka | `localhost:29092` | `kafka:9092` |
| PostGIS | `localhost:5432` | `postgis:5432` |
| MinIO API / console | `localhost:9000` / `localhost:9001` | `minio:9000` / `minio:9001` |

[Docker Compose](docker-compose.yml) binds published ports to `127.0.0.1`. The API has no built-in user authentication. Keep the demo on a trusted machine and use the example credentials only with local services. Keep real surveys in the ignored `data/` directory. The worker mounts `data/dales/` read-only at `/data/dales`.

Compose uses pinned Pigsty MinIO images. Override `MINIO_IMAGE` and `MC_IMAGE` for local containers or `TC_MINIO_IMAGE` for Testcontainers and CI. The [example environment file](.env.example) contains development defaults.

## Optional infrastructure

[Terraform](infra/terraform) defines S3, ECR, RDS PostgreSQL, ECS Fargate, IAM and billing alerts in `ap-southeast-2`. Use Terraform 1.6 or later with a configured AWS profile. Keep credentials, state, plans and real variable files out of Git.

```bash
cp infra/terraform/terraform.tfvars.example infra/terraform/terraform.tfvars
# Set budget_alert_email and kafka_bootstrap_servers in your local file.
aws sso login
make tf-plan
```

Review the saved plan before using `make tf-apply`. The default US$20 monthly budget sends alerts and does not cap charges. ECS starts with zero desired tasks. RDS and other provisioned resources can still incur costs. Kafka must be supplied separately. `make tf-destroy` previews a teardown and asks for confirmation.

The [CI workflow](.github/workflows/ci-cd.yml) tests both services, validates Terraform and renders the [Kubernetes overlay](deploy/k8s/overlays/dev). On pushes to `main`, setting the `AWS_ROLE_ARN` repository variable enables OIDC authentication, image publishing to ECR and an image-tag update for [Argo CD](deploy/k8s/argocd).
