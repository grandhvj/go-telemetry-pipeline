package telemetry

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// WriteOutputs writes metrics.json, anomalies.csv and
// powerbi_rack_hourly.csv into dir (created if needed), matching the
// export names of the Python pipeline.
func WriteOutputs(dir string, m Metrics, anomalies []Anomaly, hourly []RackHourly) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	mj, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "metrics.json"), append(mj, '\n'), 0o644); err != nil {
		return err
	}

	af, err := os.Create(filepath.Join(dir, "anomalies.csv"))
	if err != nil {
		return err
	}
	defer af.Close()
	aw := csv.NewWriter(af)
	if err := aw.Write([]string{"timestamp", "rack_id", "gpu_temp_c", "power_kw", "gpu_util_pct", "network_gbps", "anomaly_score", "method"}); err != nil {
		return err
	}
	for _, a := range anomalies {
		rec := []string{
			a.Timestamp.Format("2006-01-02T15:04:05"),
			a.RackID,
			fmt.Sprintf("%.2f", a.GPUTempC),
			fmt.Sprintf("%.2f", a.PowerKW),
			fmt.Sprintf("%.2f", a.GPUUtilPct),
			fmt.Sprintf("%.2f", a.NetworkGbps),
			fmt.Sprintf("%.2f", a.AnomalyScore),
			a.Method,
		}
		if err := aw.Write(rec); err != nil {
			return err
		}
	}
	aw.Flush()
	if err := aw.Error(); err != nil {
		return err
	}

	hf, err := os.Create(filepath.Join(dir, "powerbi_rack_hourly.csv"))
	if err != nil {
		return err
	}
	defer hf.Close()
	hw := csv.NewWriter(hf)
	if err := hw.Write([]string{"rack_id", "hour", "avg_temp_c", "max_temp_c", "avg_power_kw", "readings"}); err != nil {
		return err
	}
	for _, h := range hourly {
		rec := []string{
			h.RackID,
			h.Hour,
			fmt.Sprintf("%.2f", h.AvgTempC),
			fmt.Sprintf("%.2f", h.MaxTempC),
			fmt.Sprintf("%.2f", h.AvgPowerKW),
			fmt.Sprintf("%d", h.Readings),
		}
		if err := hw.Write(rec); err != nil {
			return err
		}
	}
	hw.Flush()
	return hw.Error()
}
