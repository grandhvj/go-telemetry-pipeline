package telemetry

import (
	"math"
	"sync"
)

// rackStats holds the per-rack temperature mean and population
// standard deviation used by the z-score detector.
type rackStats struct {
	mean, std float64
}

func computeStats(rows []Reading) map[string]rackStats {
	byRack := make(map[string][]float64)
	for _, r := range rows {
		byRack[r.RackID] = append(byRack[r.RackID], r.GPUTempC)
	}
	stats := make(map[string]rackStats, len(byRack))
	for rack, temps := range byRack {
		if len(temps) < 5 {
			continue
		}
		var sum float64
		for _, t := range temps {
			sum += t
		}
		mean := sum / float64(len(temps))
		var sq float64
		for _, t := range temps {
			d := t - mean
			sq += d * d
		}
		std := math.Sqrt(sq / float64(len(temps)))
		if std == 0 {
			std = 1
		}
		stats[rack] = rackStats{mean: mean, std: std}
	}
	return stats
}

// DetectAnomalies flags readings whose GPU temperature z-score within
// their own rack is >= zThresh, using a worker pool: readings are
// fanned out over a jobs channel to `workers` goroutines, and results
// are fanned back in over a results channel. Each worker is stateless
// (stats are read-only after computation), so no locks are needed.
//
// The result is sorted by (timestamp, rack_id) for deterministic output.
func DetectAnomalies(rows []Reading, zThresh float64, workers int) []Anomaly {
	if workers < 1 {
		workers = 1
	}
	stats := computeStats(rows)

	jobs := make(chan Reading)
	results := make(chan Anomaly)
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for r := range jobs {
				st, ok := stats[r.RackID]
				if !ok {
					continue
				}
				z := math.Abs(r.GPUTempC-st.mean) / st.std
				if z >= zThresh {
					results <- Anomaly{Reading: r, AnomalyScore: round2(z), Method: "zscore"}
				}
			}
		}()
	}
	go func() {
		for _, r := range rows {
			jobs <- r
		}
		close(jobs)
	}()
	go func() {
		wg.Wait()
		close(results)
	}()

	flagged := make([]Anomaly, 0)
	for a := range results {
		flagged = append(flagged, a)
	}
	sortAnomalies(flagged)
	return flagged
}
