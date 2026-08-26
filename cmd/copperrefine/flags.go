package main

import (
	"flag"
	"os"
)

type launchFlags struct {
	address string
	journal string
}

func parseFlags() launchFlags {
	values := launchFlags{address: ":21255", journal: "events.jsonl"}
	flag.StringVar(&values.address, "addr", values.address, "listen address")
	flag.StringVar(&values.journal, "journal", values.journal, "event journal")
	flag.Parse()
	if value := os.Getenv("COPPERREFINE_ADDR"); value != "" {
		values.address = value
	}
	return values
}
