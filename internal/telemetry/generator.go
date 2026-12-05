package telemetry

import (
	"math/rand"
	"sync"
	"time"
)

// GenerateConcurrent produces telemetry for all racks in parallel:
// one goroutine per rack streams its readings into out, and a closer
// goroutine closes out once every producer has finished (WaitGroup).
//
// Each goroutine owns its own *rand.Rand. A rand.Rand is NOT safe for
// concurrent use, so sharing one would need a mutex and would serialise
// the producers; per-goroutine sources keep generation lock-free and
// deterministic (seed + rack index).
func GenerateConcurrent(rowsPerRack int, seed int64, out chan<- Reading) {
	var wg sync.WaitGroup
	racks := RackIDs()
	for i, rack := range racks {
		wg.Add(1)
		go func(rackIdx int, rackID string) {
			defer wg.Done()
			generateRack(rackIdx, rackID, rowsPerRack, seed, out)
		}(i, rack)
	}
	go func() {
		wg.Wait()
		close(out)
	}()
}

// Generate is the convenience form: it drains GenerateConcurrent into
// a slice sorted by (timestamp, rack_id), matching the Python pipeline.
func Generate(rowsPerRack int, seed int64) []Reading {
	ch := make(chan Reading, 128)
	GenerateConcurrent(rowsPerRack, seed, ch)
	rows := make([]Reading, 0, rowsPerRack*len(RackIDs()))
	for r := range ch {
		rows = append(rows, r)
	}
	sortReadings(rows)
	return rows
}

// generateRack emits one rack's series. Values mirror the Python
// generator: base temp 58-66 C, Gaussian noise, and ~3% injected
// anomalies (+18 C, +14 kW, +15% util, -70 Gbps) for the detector
// to find.
func generateRack(rackIdx int, rackID string, rowsPerRack int, seed int64, out chan<- Reading) {
	rng := rand.New(rand.NewSource(seed + int64(rackIdx)*1000))
	start := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	baseTemp := 58 + rng.Float64()*8
	for i := 0; i < rowsPerRack; i++ {
		anomaly := rng.Float64() < 0.03
		temp := baseTemp + rng.NormFloat64()*2.5
		power := rng.NormFloat64()*4 + 42
		util := rng.NormFloat64()*10 + 78
		throughput := rng.NormFloat64()*22 + 185
		if anomaly {
			temp += 18
			power += 14
			util += 15
			throughput -= 70
		}
		if util > 99 {
			util = 99
		}
		if util < 5 {
			util = 5
		}
		if power < 1 {
			power = 1
		}
		if throughput < 1 {
			throughput = 1
		}
		out <- Reading{
			Timestamp:   start.Add(time.Duration(i) * 15 * time.Minute),
			RackID:      rackID,
			GPUTempC:    round2(temp),
			PowerKW:     round2(power),
			GPUUtilPct:  round2(util),
			NetworkGbps: round2(throughput),
		}
	}
}

func round2(f float64) float64 {
	return float64(int64(f*100+0.5)) / 100
}
