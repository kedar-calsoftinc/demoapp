package main

import (
	"flag"
	"log"
)

// Entrypoint for running either agent or central
func main() {
	mode := flag.String("mode", "central", "Mode to run: 'agent' or 'central'")
	flag.Parse()

	switch *mode {
	case "agent":
		RunAgent()
	case "central":
		RunCentral()
	default:
		log.Fatalf("Unknown mode: %s", *mode)
	}
}
