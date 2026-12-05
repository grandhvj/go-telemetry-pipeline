# Concurrent AI Data Center Telemetry Pipeline — in Go

![Go](https://img.shields.io/badge/go-1.23-blue)
![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)
![Tests](https://img.shields.io/badge/tests-passing-brightgreen)
![Race](https://img.shields.io/badge/race%20detector-clean-brightgreen)
![CI](https://img.shields.io/badge/CI-GitHub%20Actions-blue)

A personal portfolio project by **Varun Raj Grandhi**: the Go (Golang) implementation of the
[AI Data Center Telemetry Pipeline](https://github.com/grandhvj/ai-datacenter-telemetry-pipeline),
rebuilt around Go concurrency. It generates **synthetic** telemetry for generic AI-server-class
racks (e.g. NVIDIA GB300-class systems, mentioned only as a public example of an AI server class),
runs it through a data-quality gate, aggregates it per rack/hour, and detects anomalies —
with goroutines and channels at every stage.

> Personal project, built with synthetic data and generic public best practice.
> Not affiliated with any employer.

## Why Go for this?

The Python version processes racks one after another. Telemetry is naturally parallel —
every rack is an independent stream — so this version fans the work out:

| Stage | Concurrency pattern |
|---|---|
| Generation | One **goroutine per rack** (12 producers) streaming readings into a **channel**; a `sync.WaitGroup` + closer goroutine closes the channel when all producers finish |
| Quality gate | Single pass, duplicate detection with a map key set |
| Aggregation | **Single-owner collector goroutine**: the accumulator map is owned by one goroutine fed by a channel — no mutex, ownership replaces locking |
| Anomaly detection | **Worker pool**: readings fan out over a jobs channel to N workers (default `NumCPU`), results fan back in over a results channel |

Each generator goroutine owns its own `*rand.Rand` — a `rand.Rand` is not safe for concurrent
use, so sharing one would need a mutex and would serialise the producers. Per-goroutine
sources keep generation lock-free **and deterministic** (seed + rack index).

## Architecture

```mermaid
flowchart TD
    A[12 generator goroutines<br/>one per rack, own rand source] -->|readings channel| B[Collect & sort]
    B --> C{Data quality gate<br/>nulls · ranges · duplicates}
    C --> D[Collector goroutine<br/>per-rack hourly aggregation]
    C --> E[Worker pool<br/>z-score anomaly detection]
    D --> F[powerbi_rack_hourly.csv]
    E --> G[anomalies.csv]
    C --> H[metrics.json]
```

See [docs/architecture.md](docs/architecture.md) for design decisions and trade-offs.

## Project structure

```
go-telemetry-pipeline/
├── .github/workflows/ci.yml     # CI: go vet, gofmt check, tests with -race, full run
├── cmd/telemetry/main.go        # Entry point: flags, wiring, summary print
├── internal/telemetry/
│   ├── types.go                 # Reading, Anomaly, RackHourly, QualityReport, Metrics
│   ├── generator.go             # Concurrent per-rack generation
│   ├── quality.go               # Data-quality gate
│   ├── aggregate.go             # Single-owner collector aggregation
│   ├── anomaly.go               # Worker-pool z-score detection
│   ├── pipeline.go              # Stage orchestration
│   ├── writer.go                # CSV / JSON exports
│   └── telemetry_test.go        # 6 tests: determinism, gate, detection, aggregation, end-to-end
├── docs/architecture.md
├── examples/                    # Real outputs from a sample run
├── go.mod
├── CHANGELOG.md
└── LICENSE
```

## How to run

```bash
go run ./cmd/telemetry                 # defaults: 120 rows/rack, seed 42, workers = NumCPU
go run ./cmd/telemetry -rows 120 -seed 42 -workers 8 -out output
go test ./...                            # unit + end-to-end tests
go test ./... -race                      # same, under the race detector
go vet ./...
```

No external dependencies — Go standard library only.

## Sample output

Real output from `go run ./cmd/telemetry` on this repo (seed 42):

```json
{
  "rows_loaded": 1440,
  "racks": 12,
  "quality": {
    "total_rows": 1440,
    "null_fields": 0,
    "out_of_range_temp": 0,
    "negative_power": 0,
    "duplicate_keys": 0,
    "passed": true
  },
  "anomalies_detected": 40,
  "anomaly_method": "zscore",
  "agg_hourly_rows": 360,
  "workers": 4,
  "duration_ms": 5
}
```

The full pipeline — 1,440 readings generated in parallel, gated, aggregated into
360 rack-hour rows, and scored — completes in ~5 ms, and the test suite passes
clean under the race detector. (Anomaly count differs slightly from the Python
version's 38: the two languages' Gaussian RNGs draw different samples from the
same distribution and the same ~3% injection rate.)

## Companion project

Python version with Airflow orchestration, Isolation Forest detection and a
Snowflake-ready warehouse schema:
[ai-datacenter-telemetry-pipeline](https://github.com/grandhvj/ai-datacenter-telemetry-pipeline)
