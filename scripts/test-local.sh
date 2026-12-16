#!/usr/bin/env bash
# Exercise the local defaults without starting services or sending network requests.
set -euo pipefail
cd "$(dirname "$0")/.."

docker compose --profile apps config --format json | jq -e '
  [.services[].ports[]?] | length > 0 and all(.[]; .host_ip == "127.0.0.1")
' >/dev/null || { echo "Every published demo port must use loopback" >&2; exit 1; }

api=http://demo.invalid
signed_url='https://storage.invalid/sample.las?demo=private-marker'
uploaded=false
curl() {
  case "$*" in
    *" -X POST $api/api/v1/surveys "*)
      printf '{"surveyId":"sample","status":"PENDING_UPLOAD","uploadUrl":"%s"}\n' "$signed_url" ;;
    *" -X PUT --upload-file "*)
      [[ "${!#}" == "$signed_url" ]] || return 1
      uploaded=true ;;
    *" -X POST $api/api/v1/surveys/sample/confirm")
      [[ "$uploaded" == true ]] || return 1
      echo '{"status":"UPLOADED"}' ;;
    *" $api/api/v1/surveys/sample/report")
      echo '{"status":"COMPLETE","tilesProcessed":1,"totalTiles":1}' ;;
    *) return 1 ;;
  esac
}

# Source in a subshell so the mock handles each request and seed.sh can exit normally.
output=$(source scripts/seed.sh "$api" scripts/seed.sh 2>&1)
[[ "$output" == *"status=COMPLETE"* && "$output" == *"UPLOADED"* ]]
if [[ "$output" == *"private-marker"* || "$output" == *"storage.invalid"* ]]; then
  echo "Demo output exposed the presigned URL" >&2
  exit 1
fi
echo "Local ports and demo output passed"
