#!/usr/bin/env bash
# Push a .las file through the full PointFlow flow:
#   create survey -> PUT to presigned URL -> confirm -> poll report
# Usage: scripts/seed.sh [API_URL] [LAS_FILE]
set -euo pipefail

API_URL="${1:-http://localhost:8080}"
LAS_FILE="${2:-.seed/sample.las}"

command -v jq >/dev/null || { echo "jq is required"; exit 1; }
[ -f "$LAS_FILE" ] || { echo "missing $LAS_FILE"; exit 1; }

echo "==> creating survey"
resp=$(curl -fsS -X POST "$API_URL/api/v1/surveys" \
  -H 'Content-Type: application/json' \
  -d '{"utilityId":"demo-utility","corridorName":"Demo 66kV Corridor","tileGridSizeMeters":50,"clearanceThresholdMeters":3}')
echo "$resp" | jq .
survey_id=$(echo "$resp" | jq -r .surveyId)
upload_url=$(echo "$resp" | jq -r .uploadUrl)

echo "==> uploading $LAS_FILE"
curl -fsS -X PUT --upload-file "$LAS_FILE" "$upload_url" >/dev/null

echo "==> confirming"
curl -fsS -X POST "$API_URL/api/v1/surveys/$survey_id/confirm" | jq .

echo "==> polling report"
for _ in $(seq 1 30); do
  report=$(curl -fsS "$API_URL/api/v1/surveys/$survey_id/report")
  status=$(echo "$report" | jq -r .status)
  echo "status=$status tiles=$(echo "$report" | jq -r '"\(.tilesProcessed)/\(.totalTiles)"')"
  [ "$status" = "COMPLETE" ] && { echo "$report" | jq .; exit 0; }
  sleep 2
done
echo "report not complete yet (tile-worker TODOs implemented and running?)"
