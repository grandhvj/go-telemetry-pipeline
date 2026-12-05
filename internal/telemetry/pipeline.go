package telemetry

import "time"

// Run executes the full pipeline: concurrent generation -> quality
// gate -> hourly aggregation -> concurrent anomaly detection.
// It returns the metrics summary plus the artefacts to export.
func Run(rowsPerRack int, seed int64, workers int) (Metrics, []Anomaly, []RackHourly) {
	start := time.Now()
	rows := Generate(rowsPerRack, seed)
	quality := CheckQuality(rows)
	hourly := AggregateHourly(rows)
	anomalies := DetectAnomalies(rows, 3.0, workers)
	m := Metrics{
		RowsLoaded:        len(rows),
		Racks:             len(RackIDs()),
		Quality:           quality,
		AnomaliesDetected: len(anomalies),
		AnomalyMethod:     "zscore",
		AggHourlyRows:     len(hourly),
		Workers:           workers,
		DurationMS:        time.Since(start).Milliseconds(),
	}
	return m, anomalies, hourly
}
