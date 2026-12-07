package main

import (
	"fmt"
	"testing"
	"time"
)

// ev builds one feed line. Timestamps are RFC 3339 strings.
func ev(id, user, typ string, value int, recordedAt, receivedAt string) string {
	return fmt.Sprintf(
		`{"event_id":%q,"device_id":"d_test","user_id":%q,"type":%q,"value":%d,"recorded_at":%q,"received_at":%q}`,
		id, user, typ, value, recordedAt, receivedAt,
	)
}

// ingestAll feeds lines to the aggregator, failing the test on any error,
// and returns every alert produced along the way.
func ingestAll(t *testing.T, a *Aggregator, lines ...string) []Alert {
	t.Helper()
	var alerts []Alert
	for _, l := range lines {
		got, err := a.Ingest([]byte(l))
		if err != nil {
			t.Fatalf("Ingest(%s): %v", l, err)
		}
		alerts = append(alerts, got...)
	}
	return alerts
}

func TestSummaries_SingleMinute(t *testing.T) {
	a := NewAggregator()
	ingestAll(t, a,
		ev("e1", "u1", TypeHeartRate, 80, "2026-03-14T09:00:05Z", "2026-03-14T09:00:06Z"),
		ev("e2", "u1", TypeHeartRate, 90, "2026-03-14T09:00:25Z", "2026-03-14T09:00:26Z"),
		ev("e3", "u1", TypeSteps, 40, "2026-03-14T09:00:50Z", "2026-03-14T09:00:51Z"),
	)

	got := a.Summaries()
	if len(got) != 1 {
		t.Fatalf("got %d summaries, want 1: %+v", len(got), got)
	}
	s := got[0]
	wantMinute := time.Date(2026, 3, 14, 9, 0, 0, 0, time.UTC)
	if s.UserID != "u1" || !s.Minute.Equal(wantMinute) {
		t.Errorf("got user=%s minute=%v, want u1 %v", s.UserID, s.Minute, wantMinute)
	}
	if s.AvgHeartRate == nil || *s.AvgHeartRate != 85 {
		t.Errorf("got avg heart rate %v, want 85", s.AvgHeartRate)
	}
	if s.Steps != 40 {
		t.Errorf("got steps %d, want 40", s.Steps)
	}
}

// TODO: add tests for the cases you think matter most.
