package telemetry

// CheckQuality runs the data-quality gate: empty rack ids, temperature
// outside (0, 120) C, negative power, and duplicate (timestamp, rack)
// keys. The gate passes only when nulls, duplicates and negative power
// are all zero — the same rule as the Python pipeline.
func CheckQuality(rows []Reading) QualityReport {
	rep := QualityReport{TotalRows: len(rows)}
	seen := make(map[string]struct{}, len(rows))
	for _, r := range rows {
		if r.RackID == "" {
			rep.NullFields++
		}
		if !(r.GPUTempC > 0 && r.GPUTempC < 120) {
			rep.OutOfRangeTemp++
		}
		if r.PowerKW < 0 {
			rep.NegativePower++
		}
		key := r.RackID + "|" + r.Timestamp.Format("2006-01-02T15:04:05")
		if _, dup := seen[key]; dup {
			rep.DuplicateKeys++
		}
		seen[key] = struct{}{}
	}
	rep.Passed = rep.NullFields == 0 && rep.DuplicateKeys == 0 && rep.NegativePower == 0
	return rep
}
