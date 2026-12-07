// Command pulse reads a Pulse band event feed (NDJSON) and prints per-minute
// activity summaries.
//
// Usage:
//
//	go run . testdata/events.ndjson
//	cat testdata/events.ndjson | go run .
//
// Summaries go to stdout as JSON lines; logs and stats go to stderr.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
)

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

	sc := bufio.NewScanner(in)
	lineNo := 0
	for sc.Scan() {
		lineNo++
		if err := agg.Ingest(sc.Bytes()); err != nil {
			fmt.Fprintf(os.Stderr, "line %d: skipped: %v\n", lineNo, err)
		}
	}
	if err := sc.Err(); err != nil {
		log.Fatal(err)
	}

	out := json.NewEncoder(os.Stdout)
	for _, s := range agg.Summaries() {
		if err := out.Encode(s); err != nil {
			log.Fatal(err)
		}
	}

	stats, _ := json.Marshal(agg.Stats())
	fmt.Fprintf(os.Stderr, "stats: %s\n", stats)
}
