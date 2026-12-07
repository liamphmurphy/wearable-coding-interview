// Command pulse reads a Pulse band event feed (NDJSON) and prints alerts as
// they are triggered, followed by per-minute summaries.
//
// Usage:
//
//	go run . testdata/events.ndjson
//	cat testdata/events.ndjson | go run .
//
// Alerts and summaries go to stdout as JSON lines; logs and stats go to stderr.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
)

type alertLine struct {
	Kind string `json:"kind"`
	Alert
}

type summaryLine struct {
	Kind string `json:"kind"`
	Summary
}

func main() {
	var in io.Reader = os.Stdin
	if len(os.Args) > 1 {
		f, err := os.Open(os.Args[1])
		if err != nil {
			log.Fatal(err)
		}
		defer f.Close()
		in = f
	}

	agg := NewAggregator()
	out := json.NewEncoder(os.Stdout)

	sc := bufio.NewScanner(in)
	lineNo := 0
	for sc.Scan() {
		lineNo++
		alerts, err := agg.Ingest(sc.Bytes())
		if err != nil {
			fmt.Fprintf(os.Stderr, "line %d: skipped: %v\n", lineNo, err)
			continue
		}
		for _, a := range alerts {
			if err := out.Encode(alertLine{Kind: "alert", Alert: a}); err != nil {
				log.Fatal(err)
			}
		}
	}
	if err := sc.Err(); err != nil {
		log.Fatal(err)
	}

	for _, s := range agg.Summaries() {
		if err := out.Encode(summaryLine{Kind: "summary", Summary: s}); err != nil {
			log.Fatal(err)
		}
	}

	stats, _ := json.Marshal(agg.Stats())
	fmt.Fprintf(os.Stderr, "stats: %s\n", stats)
}
