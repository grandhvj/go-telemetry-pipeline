// Command telemetry runs the concurrent Go telemetry pipeline:
// parallel per-rack generation, a data-quality gate, hourly
// aggregation, and worker-pool anomaly detection over synthetic
// AI-server rack telemetry.
//
// Usage:
//
//	go run ./cmd/telemetry [-rows 120] [-seed 42] [-workers 8] [-out output]
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"runtime"

	"github.com/grandhvj/go-telemetry-pipeline/internal/telemetry"
)

func main() {
	rows := flag.Int("rows", 120, "readings per rack")
	seed := flag.Int64("seed", 42, "random seed (deterministic output)")
	workers := flag.Int("workers", runtime.NumCPU(), "anomaly-detection worker pool size")
	out := flag.String("out", "output", "output directory")
	flag.Parse()

	metrics, anomalies, hourly := telemetry.Run(*rows, *seed, *workers)
	if err := telemetry.WriteOutputs(*out, metrics, anomalies, hourly); err != nil {
		log.Fatalf("writing outputs: %v", err)
	}
	summary, _ := json.MarshalIndent(metrics, "", "  ")
	fmt.Println(string(summary))
	fmt.Printf("wrote %s/metrics.json, %s/anomalies.csv, %s/powerbi_rack_hourly.csv\n", *out, *out, *out)
}
