// Package clearance checks vegetation-to-conductor clearance within a tile.
package clearance

import "github.com/munidandu-alt/pointflow-platform/services/tile-worker/internal/events"

// Classify applies the severity rule from contracts/events.md for clearance c and threshold t.
// It returns SeverityNone when c >= t (not an encroachment).
func Classify(c, t float64) events.Severity {
	switch {
	case c >= t:
		return events.SeverityNone
	case c >= 0.75*t:
		return events.SeverityLow
	case c >= 0.50*t:
		return events.SeverityMedium
	case c >= 0.25*t:
		return events.SeverityHigh
	default:
		return events.SeverityCritical
	}
}
