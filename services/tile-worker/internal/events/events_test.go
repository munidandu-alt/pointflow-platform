package events

import (
	"encoding/json"
	"maps"
	"slices"
	"testing"
	"time"
)

func keys(t *testing.T, v any) []string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	return slices.Sorted(maps.Keys(m))
}

func TestSurveyUploadedFieldNamesMatchContract(t *testing.T) {
	got := keys(t, SurveyUploaded{})
	want := []string{"clearanceThresholdMeters", "corridorName", "eventId", "s3Bucket", "s3Key",
		"surveyId", "tileGridSizeMeters", "uploadedAt", "utilityId"}
	if !slices.Equal(got, want) {
		t.Fatalf("fields = %v, want %v", got, want)
	}
}

func TestTileProcessedFieldNamesMatchContract(t *testing.T) {
	got := keys(t, TileProcessed{RiskZones: []RiskZone{}})
	want := []string{"encroachmentCount", "engineVersion", "eventId", "maxRiskSeverity", "pointCount",
		"processedAt", "riskZones", "surveyId", "tileIndex", "totalTiles"}
	if !slices.Equal(got, want) {
		t.Fatalf("fields = %v, want %v", got, want)
	}
	zone := keys(t, RiskZone{})
	wantZone := []string{"classification", "maxX", "maxY", "minClearanceMeters", "minX", "minY"}
	if !slices.Equal(zone, wantZone) {
		t.Fatalf("riskZone fields = %v, want %v", zone, wantZone)
	}
}

func TestDecodesJavaProducedSurveyUploaded(t *testing.T) {
	// Shape produced by ingestion-api (Jackson, millisecond Instant).
	raw := `{"eventId":"0b8d6a4e-5f0c-4c55-9a3e-2f7d4c1e9a10","surveyId":"6f1c2b0e-8a7d-4f8b-9a51-3d2e1c0b9f87",
	"utilityId":"ausnet","corridorName":"Kinglake","s3Bucket":"pointflow-raw","s3Key":"surveys/ausnet/x/raw.las",
	"tileGridSizeMeters":50.0,"clearanceThresholdMeters":3.0,"uploadedAt":"2026-12-11T08:30:00.123Z","extra":1}`
	var e SurveyUploaded
	if err := json.Unmarshal([]byte(raw), &e); err != nil {
		t.Fatal(err)
	}
	if err := e.Validate(); err != nil {
		t.Fatal(err)
	}
	if !e.UploadedAt.Equal(time.Date(2026, 12, 11, 8, 30, 0, 123e6, time.UTC)) {
		t.Fatalf("uploadedAt = %v", e.UploadedAt)
	}
}

func TestValidateRejectsBadEvents(t *testing.T) {
	if err := (SurveyUploaded{}).Validate(); err == nil {
		t.Fatal("expected error for empty event")
	}
}

func TestMaxSeverity(t *testing.T) {
	if MaxSeverity(SeverityLow, SeverityCritical) != SeverityCritical || MaxSeverity(SeverityHigh, SeverityNone) != SeverityHigh {
		t.Fatal("severity ordering broken")
	}
}
