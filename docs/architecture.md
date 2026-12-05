# Architecture — Go Telemetry Pipeline

## Data flow

1. **Generate** — 12 goroutines (one per rack) each produce 120 readings at
   15-minute intervals and send them into a buffered channel. A closer
   goroutine waits on a `sync.WaitGroup` and closes the channel, which is
   what ends the collector's `range` loop.
2. **Quality gate** — one pass over the collected slice: empty rack ids,
   temperature outside (0, 120) °C, negative power, duplicate
   (timestamp, rack) keys. Gate rule: pass only if nulls, duplicates and
   negative power are all zero.
3. **Aggregate** — readings stream over a channel into a collector
   goroutine that owns the (rack, hour) accumulator map and returns the
   sorted slice over a result channel.
4. **Detect** — per-rack temperature mean / population standard deviation
   are computed once, then readings fan out to a worker pool; any reading
   with |z| ≥ 3.0 is emitted as an anomaly.

## Design decisions and trade-offs

- **Share memory by communicating.** The two pieces of mutable shared
  state (the generated stream, the aggregation map) are each owned by
  exactly one goroutine. The code contains no mutexes; correctness under
  `-race` is a test requirement, not a hope.
- **Per-goroutine RNGs.** `math/rand.Rand` is not goroutine-safe. Giving
  each producer its own source (seed + rack index × 1000) avoids lock
  contention and keeps runs byte-for-byte deterministic for a given seed —
  which is what makes the determinism test possible.
- **Worker count is a flag, not a constant.** Detection is CPU-bound and
  embarrassingly parallel per reading (stats are read-only), so the pool
  defaults to `runtime.NumCPU()`. A test asserts the result is identical
  with 1 and with 8 workers.
- **Deterministic output.** Channels deliver readings in nondeterministic
  order, so every export is sorted by (timestamp, rack_id) before writing.
  Concurrency changes *when* values arrive, never *what* the files contain.
- **Standard library only.** CSV, JSON, sorting and statistics are all
  stdlib. Zero dependencies keeps `go vet`, CI and a reviewer's first
  build trivial — the right trade for a pipeline of this size.
- **What production would add:** context-based cancellation and timeouts
  on each stage, a streaming (not collect-then-process) topology for
  unbounded input, structured logging, and delivery to a real warehouse
  (the schema and export names already match the Python pipeline's
  Snowflake-ready design).
