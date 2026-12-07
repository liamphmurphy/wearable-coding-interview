package main

import "errors"

// Aggregator consumes raw feed lines, one at a time, in the order the server
// received them. It builds per-user minute summaries and decides when to send
// high heart-rate alerts.
type Aggregator struct {
	// TODO: your state here.
}

func NewAggregator() *Aggregator {
	return &Aggregator{}
}

// Ingest processes one raw line from the feed.
//
// It returns the alerts that should be pushed to users right now (usually none).
// If the line can't be used, it returns an error saying why; the caller logs it
// and moves on to the next line.
func (a *Aggregator) Ingest(line []byte) ([]Alert, error) {
	// TODO
	return nil, errors.New("not implemented")
}

// Summaries returns one Summary for every (user, minute) that has data,
// sorted by user ID, then by minute.
func (a *Aggregator) Summaries() []Summary {
	// TODO
	return nil
}

// Stats reports feed-health counters for everything ingested so far.
func (a *Aggregator) Stats() Stats {
	// TODO
	return Stats{}
}
