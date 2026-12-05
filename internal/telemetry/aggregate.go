package telemetry

import "sort"

// AggregateHourly groups readings by (rack, hour) and computes average
// and max temperature and average power.
//
// The accumulator map is owned by a single collector goroutine: the
// caller streams readings over a channel and receives the finished
// slice back over a result channel. Because only one goroutine ever
// touches the map, no mutex is needed — ownership replaces locking.
func AggregateHourly(rows []Reading) []RackHourly {
	in := make(chan Reading)
	done := make(chan []RackHourly)
	go func() {
		type acc struct {
			sumTemp, maxTemp, sumPower float64
			n                          int
		}
		m := make(map[string]*acc)
		for r := range in {
			key := r.RackID + "|" + r.Timestamp.Format("2006-01-02T15")
			a, ok := m[key]
			if !ok {
				a = &acc{maxTemp: r.GPUTempC}
				m[key] = a
			}
			a.sumTemp += r.GPUTempC
			if r.GPUTempC > a.maxTemp {
				a.maxTemp = r.GPUTempC
			}
			a.sumPower += r.PowerKW
			a.n++
		}
		out := make([]RackHourly, 0, len(m))
		for key, a := range m {
			rack := key[:len(key)-14]
			hour := key[len(key)-13:]
			out = append(out, RackHourly{
				RackID:     rack,
				Hour:       hour + ":00:00",
				AvgTempC:   round2(a.sumTemp / float64(a.n)),
				MaxTempC:   round2(a.maxTemp),
				AvgPowerKW: round2(a.sumPower / float64(a.n)),
				Readings:   a.n,
			})
		}
		sort.Slice(out, func(i, j int) bool {
			if out[i].Hour != out[j].Hour {
				return out[i].Hour < out[j].Hour
			}
			return out[i].RackID < out[j].RackID
		})
		done <- out
	}()
	for _, r := range rows {
		in <- r
	}
	close(in)
	return <-done
}
