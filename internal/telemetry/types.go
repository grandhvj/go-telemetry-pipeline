// Package telemetry implements a concurrent telemetry pipeline for
// synthetic AI-server rack data: parallel generation, data-quality
// checks, per-rack hourly aggregation, and z-score anomaly detection.
//
// The pipeline is built around Go channels: producers and workers
// communicate by passing readings, and shared state is owned by a
// single goroutine wherever practical ("share memory by communicating").
package telemetry

import (
	"fmt"
	"time"
)

// Reading is one telemetry sample for one rack at one point in time.
// Field names and ranges mirror the companion Python pipeline
// (ai-datacenter-telemetry-pipeline) so outputs are comparable.
type Reading struct {
	Timestamp   time.Time `json:"timestamp"`
	RackID      string    `json:"rack_id"`
	GPUTempC    float64   `json:"gpu_temp_c"`
	PowerKW     float64   `json:"power_kw"`
	GPUUtilPct  float64   `json:"gpu_util_pct"`
	NetworkGbps float64   `json:"network_gbps"`
}

// Anomaly is a Reading flagged by the detector, with its z-score.
type Anomaly struct {
	Reading
	AnomalyScore float64 `json:"anomaly_score"`
	Method       string  `json:"method"`
}

// RackHourly is one row of the per-rack, per-hour aggregate table.
type RackHourly struct {
	RackID     string  `json:"rack_id"`
	Hour       string  `json:"hour"`
	AvgTempC   float64 `json:"avg_temp_c"`
	MaxTempC   float64 `json:"max_temp_c"`
	AvgPowerKW float64 `json:"avg_power_kw"`
	Readings   int     `json:"readings"`
}

// QualityReport is the result of the data-quality gate.
type QualityReport struct {
	TotalRows      int  `json:"total_rows"`
	NullFields     int  `json:"null_fields"`
	OutOfRangeTemp int  `json:"out_of_range_temp"`
	NegativePower  int  `json:"negative_power"`
	DuplicateKeys  int  `json:"duplicate_keys"`
	Passed         bool `json:"passed"`
}

// Metrics is the run summary written to metrics.json.
type Metrics struct {
	RowsLoaded        int           `json:"rows_loaded"`
	Racks             int           `json:"racks"`
	Quality           QualityReport `json:"quality"`
	AnomaliesDetected int           `json:"anomalies_detected"`
	AnomalyMethod     string        `json:"anomaly_method"`
	AggHourlyRows     int           `json:"agg_hourly_rows"`
	Workers           int           `json:"workers"`
	DurationMS        int64         `json:"duration_ms"`
}

// RackIDs returns the 12 synthetic rack identifiers used by both the
// Python and Go pipelines: 8 GB300-class racks and 4 HPR racks.
func RackIDs() []string {
	racks := make([]string, 0, 12)
	for i := 1; i <= 8; i++ {
		racks = append(racks, fmt.Sprintf("GB300-R%02d", i))
	}
	for i := 1; i <= 4; i++ {
		racks = append(racks, fmt.Sprintf("HPR-R%02d", i))
	}
	return racks
}
