// Package pipeline is the survey processor: stream .las from S3 -> tile -> clearance -> tile events.
package pipeline

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/google/uuid"

	"github.com/munidandu-alt/pointflow-platform/services/tile-worker/internal/clearance"
	"github.com/munidandu-alt/pointflow-platform/services/tile-worker/internal/events"
	"github.com/munidandu-alt/pointflow-platform/services/tile-worker/internal/las"
	"github.com/munidandu-alt/pointflow-platform/services/tile-worker/internal/tiling"
)

// EngineVersion is reported as engineVersion on every tile event.
const EngineVersion = "tile-worker/0.1.0"

// ObjectOpener streams an object (implemented by *storage.Client).
type ObjectOpener interface {
	Open(ctx context.Context, bucket, key string) (io.ReadCloser, int64, error)
}

// Processor implements consumer.Processor.
type Processor struct {
	Store   ObjectOpener
	Workers int
	Now     func() time.Time
}

// tileEventNamespace seeds deterministic tile eventIds so redelivered surveys dedupe downstream.
var tileEventNamespace = uuid.MustParse("6c1f0d0e-6c55-4d5e-9a57-0f6a4c1b7e21")

// Process downloads and analyses one survey.
func (p *Processor) Process(ctx context.Context, s events.SurveyUploaded) ([]events.TileProcessed, error) {
	body, _, err := p.Store.Open(ctx, s.S3Bucket, s.S3Key)
	if err != nil {
		return nil, err
	}
	defer body.Close()

	reader, err := las.NewReader(body)
	if err != nil {
		return nil, fmt.Errorf("survey %s: %w", s.SurveyID, err)
	}
	h := reader.Header()
	points, err := reader.ReadAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("survey %s: %w", s.SurveyID, err)
	}

	grid, err := tiling.NewGrid(h.Min[0], h.Min[1], h.Max[0], h.Max[1], s.TileGridSizeMeters)
	if err != nil {
		return nil, err
	}
	tiles, err := tiling.SplitIntoTiles(ctx, points, grid, max(1, p.Workers))
	if err != nil {
		return nil, fmt.Errorf("tiling survey %s: %w", s.SurveyID, err)
	}

	now := time.Now
	if p.Now != nil {
		now = p.Now
	}
	out := make([]events.TileProcessed, 0, len(tiles))
	for _, t := range tiles {
		res, err := clearance.CheckTile(t, s.ClearanceThresholdMeters)
		if err != nil {
			return nil, fmt.Errorf("clearance survey %s tile %d: %w", s.SurveyID, t.Index, err)
		}
		zones := res.RiskZones
		if zones == nil {
			zones = []events.RiskZone{}
		}
		out = append(out, events.TileProcessed{
			EventID:           uuid.NewSHA1(tileEventNamespace, fmt.Appendf(nil, "%s/%d", s.EventID, t.Index)).String(),
			SurveyID:          s.SurveyID,
			TileIndex:         t.Index,
			TotalTiles:        len(tiles),
			EngineVersion:     EngineVersion,
			PointCount:        res.PointCount,
			EncroachmentCount: res.EncroachmentCount,
			MaxRiskSeverity:   res.MaxRiskSeverity,
			RiskZones:         zones,
			ProcessedAt:       now().UTC(),
		})
	}
	return out, nil
}
