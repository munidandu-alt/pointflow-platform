# PointFlow Event Contracts

This file is the **single source of truth** for every message on the PointFlow event bus.
Producers and consumers in every service (Java, Go, anything else) MUST match it exactly.
Changing a field name, type, or semantics here is a breaking change: bump the contract
version below, update every producer/consumer in the same PR, and note it in the changelog.

- Contract version: **1.0.0**
- Encoding: UTF-8 JSON, one event per Kafka record value. No envelope.
- Field naming: `camelCase`, exactly as listed. Unknown fields MUST be ignored by consumers.
- Timestamps: ISO-8601 / RFC 3339 in UTC with `Z` suffix, e.g. `2026-12-11T08:30:00Z`.
- IDs: `eventId` and `surveyId` are lowercase RFC 4122 UUID strings.
- **Partition key for every topic: `surveyId`** (UTF-8 bytes of the UUID string). This
  guarantees per-survey ordering.
- Delivery semantics: at-least-once. Every consumer MUST be idempotent on `eventId`.

## Topics

| Topic                       | Producer        | Consumer(s)    | Partitions (local) | Key        |
|-----------------------------|-----------------|----------------|--------------------|------------|
| `pointflow.survey.uploaded` | ingestion-api   | tile-worker    | 3                  | `surveyId` |
| `pointflow.tile.processed`  | tile-worker     | ingestion-api  | 3                  | `surveyId` |
| `pointflow.tile.dlq`        | tile-worker, ingestion-api | operators / replay tooling | 1 | `surveyId` |

---

## `pointflow.survey.uploaded`

Emitted by `ingestion-api` exactly once per survey, after the client has PUT the `.las`
file to object storage and called `POST /api/v1/surveys/{id}/confirm`.

| Field                      | Type            | Required | Notes |
|----------------------------|-----------------|----------|-------|
| `eventId`                  | string (UUID)   | yes      | Unique per event. Re-confirming a survey returns the same `eventId` and does not re-publish. |
| `surveyId`                 | string (UUID)   | yes      | Also the partition key. |
| `utilityId`                | string          | yes      | Owning utility / network operator, 1–64 chars. |
| `corridorName`             | string          | yes      | Human-readable powerline corridor name, 1–200 chars. |
| `s3Bucket`                 | string          | yes      | Bucket holding the raw `.las` file. |
| `s3Key`                    | string          | yes      | Object key, format `surveys/{utilityId}/{surveyId}/raw.las`. |
| `tileGridSizeMeters`       | number (double) | yes      | Edge length of square XY tiles, `> 0`. |
| `clearanceThresholdMeters` | number (double) | yes      | Minimum allowed vegetation-to-conductor clearance, `> 0`. |
| `uploadedAt`               | string (time)   | yes      | When the upload was confirmed. |

```json
{
  "eventId": "0b8d6a4e-5f0c-4c55-9a3e-2f7d4c1e9a10",
  "surveyId": "6f1c2b0e-8a7d-4f8b-9a51-3d2e1c0b9f87",
  "utilityId": "ausnet",
  "corridorName": "Kinglake 66kV Feeder",
  "s3Bucket": "pointflow-raw",
  "s3Key": "surveys/ausnet/6f1c2b0e-8a7d-4f8b-9a51-3d2e1c0b9f87/raw.las",
  "tileGridSizeMeters": 50.0,
  "clearanceThresholdMeters": 3.0,
  "uploadedAt": "2026-12-11T08:30:00Z"
}
```

---

## `pointflow.tile.processed`

Emitted by `tile-worker` once per **non-empty** tile of a survey. A survey with
`totalTiles = N` produces exactly N distinct `tileIndex` values `0..N-1`
(retries may produce duplicates with the same `eventId`).

| Field               | Type             | Required | Notes |
|---------------------|------------------|----------|-------|
| `eventId`           | string (UUID)    | yes      | Unique per tile result. Deterministic per (`surveyId`, `tileIndex`, source `eventId`) is recommended so redeliveries dedupe. |
| `surveyId`          | string (UUID)    | yes      | Partition key. |
| `tileIndex`         | integer          | yes      | 0-based, dense, `< totalTiles`. |
| `totalTiles`        | integer          | yes      | Number of non-empty tiles in the survey, `>= 1`. Same value on every event of a survey. |
| `engineVersion`     | string           | yes      | e.g. `tile-worker/0.1.0`. |
| `pointCount`        | integer (int64)  | yes      | Points assigned to this tile. |
| `encroachmentCount` | integer (int64)  | yes      | Vegetation points with clearance `< clearanceThresholdMeters`. |
| `maxRiskSeverity`   | string (enum)    | yes      | One of `NONE`, `LOW`, `MEDIUM`, `HIGH`, `CRITICAL`. `NONE` iff `encroachmentCount = 0`. |
| `riskZones`         | array<RiskZone>  | yes      | Empty array when there are no encroachments. |
| `processedAt`       | string (time)    | yes      | When the tile finished processing. |

### RiskZone

An axis-aligned bounding box (in the survey's projected CRS, metres) around a cluster of
encroaching vegetation points.

| Field                | Type            | Notes |
|----------------------|-----------------|-------|
| `minX`               | number (double) | |
| `minY`               | number (double) | |
| `maxX`               | number (double) | |
| `maxY`               | number (double) | |
| `minClearanceMeters` | number (double) | Smallest vegetation-to-conductor distance inside the zone. |
| `classification`     | string (enum)   | Severity of the zone: `LOW`, `MEDIUM`, `HIGH`, `CRITICAL`. |

### Severity rule

With clearance `c` and threshold `T = clearanceThresholdMeters`:

| Condition         | Severity   |
|-------------------|------------|
| `c >= T`          | (not an encroachment) |
| `0.75T <= c < T`  | `LOW`      |
| `0.50T <= c < 0.75T` | `MEDIUM` |
| `0.25T <= c < 0.50T` | `HIGH`   |
| `c < 0.25T`       | `CRITICAL` |

Point classes (ASPRS LAS): conductors = class `14` (Wire – Conductor);
vegetation = classes `3`, `4`, `5` (Low / Medium / High Vegetation).
Clearance is the 3D Euclidean distance from a vegetation point to the nearest conductor
point **in the same tile**.

```json
{
  "eventId": "9c3e5c1a-1d2b-4e6f-8a9b-0c1d2e3f4a5b",
  "surveyId": "6f1c2b0e-8a7d-4f8b-9a51-3d2e1c0b9f87",
  "tileIndex": 4,
  "totalTiles": 12,
  "engineVersion": "tile-worker/0.1.0",
  "pointCount": 182344,
  "encroachmentCount": 37,
  "maxRiskSeverity": "HIGH",
  "riskZones": [
    {
      "minX": 321050.2, "minY": 5823110.7, "maxX": 321058.9, "maxY": 5823117.3,
      "minClearanceMeters": 1.12, "classification": "HIGH"
    }
  ],
  "processedAt": "2026-12-11T08:31:12Z"
}
```

---

## `pointflow.tile.dlq`

Dead-letter topic. A record lands here when a consumer gives up on a message
(tile-worker: after 3 failed processing attempts, or immediately for undecodable payloads).

- **Key:** the original record key (`surveyId`), unchanged.
- **Value:** the original record value bytes, unchanged (so it can be replayed verbatim).
- **Headers** (all UTF-8 strings):

| Header                   | Notes |
|--------------------------|-------|
| `dlq.original.topic`     | e.g. `pointflow.survey.uploaded` |
| `dlq.original.partition` | decimal integer |
| `dlq.original.offset`    | decimal integer |
| `dlq.consumer`           | `tile-worker` or `ingestion-api` |
| `dlq.error`              | Last error message (truncated to 1 KiB). |
| `dlq.attempts`           | Number of attempts made, decimal integer. |
| `dlq.failed.at`          | RFC 3339 UTC timestamp. |

## Changelog

- **1.0.0** — initial contract: `pointflow.survey.uploaded`, `pointflow.tile.processed`, `pointflow.tile.dlq`.
