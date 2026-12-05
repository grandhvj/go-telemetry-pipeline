# Changelog

## v1.0.0 — 2026-12-05

- Initial release: concurrent Go implementation of the AI data center
  telemetry pipeline.
- Parallel per-rack generation (goroutine per rack, per-goroutine RNG,
  WaitGroup + channel close).
- Data-quality gate (nulls, ranges, duplicates) — same rules as the
  Python pipeline.
- Hourly per-rack aggregation via a single-owner collector goroutine.
- Worker-pool z-score anomaly detection (configurable worker count).
- Exports: metrics.json, anomalies.csv, powerbi_rack_hourly.csv.
- 6 tests, all passing under the race detector; CI runs vet, gofmt,
  tests with -race, and a full pipeline run.
