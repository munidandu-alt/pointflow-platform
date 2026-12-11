// Package events mirrors contracts/events.md. Field names, JSON tags and enums are the contract:
// do not change them without updating contracts/events.md first.
package events

import (
	"errors"
	"fmt"
	"time"
)

// Topics (partition key for all of them: surveyId).
const (
	TopicSurveyUploaded = "pointflow.survey.uploaded"
	TopicTileProcessed  = "pointflow.tile.processed"
	TopicTileDLQ        = "pointflow.tile.dlq"
)

// DLQ headers (contracts/events.md -> pointflow.tile.dlq).
const (
	HeaderDLQOriginalTopic     = "dlq.original.topic"
	HeaderDLQOriginalPartition = "dlq.original.partition"
	HeaderDLQOriginalOffset    = "dlq.original.offset"
	HeaderDLQConsumer          = "dlq.consumer"
	HeaderDLQError             = "dlq.error"
	HeaderDLQAttempts          = "dlq.attempts"
	HeaderDLQFailedAt          = "dlq.failed.at"
)

// Severity is the risk classification enum.
type Severity string

const (
	SeverityNone     Severity = "NONE"
	SeverityLow      Severity = "LOW"
	SeverityMedium   Severity = "MEDIUM"
	SeverityHigh     Severity = "HIGH"
	SeverityCritical Severity = "CRITICAL"
)

// Rank orders severities: NONE=0 ... CRITICAL=4. Unknown values rank -1.
func (s Severity) Rank() int {
	switch s {
	case SeverityNone:
		return 0
	case SeverityLow:
		return 1
	case SeverityMedium:
		return 2
	case SeverityHigh:
		return 3
	case SeverityCritical:
		return 4
	default:
		return -1
	}
}

// MaxSeverity returns the more severe of a and b.
func MaxSeverity(a, b Severity) Severity {
	if b.Rank() > a.Rank() {
		return b
	}
	return a
}

// SurveyUploaded is pointflow.survey.uploaded.
type SurveyUploaded struct {
	EventID                  string    `json:"eventId"`
	SurveyID                 string    `json:"surveyId"`
	UtilityID                string    `json:"utilityId"`
	CorridorName             string    `json:"corridorName"`
	S3Bucket                 string    `json:"s3Bucket"`
	S3Key                    string    `json:"s3Key"`
	TileGridSizeMeters       float64   `json:"tileGridSizeMeters"`
	ClearanceThresholdMeters float64   `json:"clearanceThresholdMeters"`
	UploadedAt               time.Time `json:"uploadedAt"`
}

// Validate checks the contract's required fields and ranges.
func (e SurveyUploaded) Validate() error {
	var errs []error
	if e.EventID == "" {
		errs = append(errs, errors.New("eventId is required"))
	}
	if e.SurveyID == "" {
		errs = append(errs, errors.New("surveyId is required"))
	}
	if e.S3Bucket == "" || e.S3Key == "" {
		errs = append(errs, errors.New("s3Bucket and s3Key are required"))
	}
	if e.TileGridSizeMeters <= 0 {
		errs = append(errs, fmt.Errorf("tileGridSizeMeters must be > 0, got %v", e.TileGridSizeMeters))
	}
	if e.ClearanceThresholdMeters <= 0 {
		errs = append(errs, fmt.Errorf("clearanceThresholdMeters must be > 0, got %v", e.ClearanceThresholdMeters))
	}
	return errors.Join(errs...)
}

// RiskZone is a bounding box around encroaching vegetation (survey CRS, metres).
type RiskZone struct {
	MinX               float64  `json:"minX"`
	MinY               float64  `json:"minY"`
	MaxX               float64  `json:"maxX"`
	MaxY               float64  `json:"maxY"`
	MinClearanceMeters float64  `json:"minClearanceMeters"`
	Classification     Severity `json:"classification"`
}

// TileProcessed is pointflow.tile.processed.
type TileProcessed struct {
	EventID           string     `json:"eventId"`
	SurveyID          string     `json:"surveyId"`
	TileIndex         int        `json:"tileIndex"`
	TotalTiles        int        `json:"totalTiles"`
	EngineVersion     string     `json:"engineVersion"`
	PointCount        int64      `json:"pointCount"`
	EncroachmentCount int64      `json:"encroachmentCount"`
	MaxRiskSeverity   Severity   `json:"maxRiskSeverity"`
	RiskZones         []RiskZone `json:"riskZones"` // never nil on the wire: use an empty slice
	ProcessedAt       time.Time  `json:"processedAt"`
}
