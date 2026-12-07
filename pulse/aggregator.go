package main

import "errors"

// Aggregator consumes raw feed lines, one at a time, in the order the server
// received them, and builds per-user minute summaries.
type Aggregator struct {
	// TODO: your state here.
}

func NewAggregator() *Aggregator {
	return &Aggregator{}
}

// Ingest processes one raw line from the feed.
//
// If the line can't be used, it returns an error saying why; the caller logs it
// and moves on to the next line.
func (a *Aggregator) Ingest(line []byte) error {
	// TODO
	return errors.New("not implemented")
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
