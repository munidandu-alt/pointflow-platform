package clearance

import (
	"testing"

	"github.com/munidandu-alt/pointflow-platform/services/tile-worker/internal/events"
)

func TestClassifyMatchesContractTable(t *testing.T) {
	const T = 4.0
	cases := []struct {
		c    float64
		want events.Severity
	}{
		{4.0, events.SeverityNone},
		{10, events.SeverityNone},
		{3.99, events.SeverityLow},
		{3.0, events.SeverityLow},
		{2.99, events.SeverityMedium},
		{2.0, events.SeverityMedium},
		{1.99, events.SeverityHigh},
		{1.0, events.SeverityHigh},
		{0.99, events.SeverityCritical},
		{0, events.SeverityCritical},
	}
	for _, tc := range cases {
		if got := Classify(tc.c, T); got != tc.want {
			t.Errorf("Classify(%v, %v) = %s, want %s", tc.c, T, got, tc.want)
		}
	}
}
