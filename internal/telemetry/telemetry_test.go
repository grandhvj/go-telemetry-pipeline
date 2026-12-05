package telemetry

import "testing"

func TestGenerateCountAndDeterminism(t *testing.T) {
	a := Generate(120, 42)
	if len(a) != 1440 {
		t.Fatalf("expected 1440 readings, got %d", len(a))
	}
	b := Generate(120, 42)
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("generation not deterministic at row %d: %+v vs %+v", i, a[i], b[i])
		}
	}
	racks := map[string]int{}
	for _, r := range a {
		racks[r.RackID]++
	}
	if len(racks) != 12 {
		t.Fatalf("expected 12 racks, got %d", len(racks))
	}
	for rack, n := range racks {
		if n != 120 {
			t.Fatalf("rack %s: expected 120 readings, got %d", rack, n)
		}
	}
}

func TestQualityGatePassesOnGeneratedData(t *testing.T) {
	rep := CheckQuality(Generate(120, 42))
	if !rep.Passed {
		t.Fatalf("expected quality gate to pass, got %+v", rep)
	}
	if rep.DuplicateKeys != 0 || rep.NegativePower != 0 || rep.NullFields != 0 {
		t.Fatalf("unexpected quality failures: %+v", rep)
	}
}

func TestQualityGateCatchesDuplicates(t *testing.T) {
	rows := Generate(10, 7)
	rows = append(rows, rows[0])
	rep := CheckQuality(rows)
	if rep.DuplicateKeys != 1 {
		t.Fatalf("expected 1 duplicate key, got %+v", rep)
	}
	if rep.Passed {
		t.Fatal("gate must fail when duplicates exist")
	}
}

func TestDetectAnomaliesFindsInjectedSpikes(t *testing.T) {
	rows := Generate(120, 42)
	flagged := DetectAnomalies(rows, 3.0, 8)
	if len(flagged) == 0 {
		t.Fatal("expected injected anomalies to be detected")
	}
	if len(flagged) > 120 {
		t.Fatalf("implausibly many anomalies: %d", len(flagged))
	}
	for _, a := range flagged {
		if a.AnomalyScore < 3.0 {
			t.Fatalf("flagged reading below threshold: %+v", a)
		}
		if a.Method != "zscore" {
			t.Fatalf("unexpected method %q", a.Method)
		}
	}
	// Worker-pool size must not change the result.
	again := DetectAnomalies(rows, 3.0, 1)
	if len(again) != len(flagged) {
		t.Fatalf("worker count changed result: %d vs %d", len(flagged), len(again))
	}
}

func TestAggregateHourly(t *testing.T) {
	hourly := AggregateHourly(Generate(120, 42))
	// 120 readings at 15-minute intervals = 30 hours x 12 racks.
	if len(hourly) != 360 {
		t.Fatalf("expected 360 hourly rows, got %d", len(hourly))
	}
	total := 0
	for _, h := range hourly {
		total += h.Readings
		if h.MaxTempC < h.AvgTempC {
			t.Fatalf("max < avg in %+v", h)
		}
	}
	if total != 1440 {
		t.Fatalf("hourly readings sum to %d, want 1440", total)
	}
}

func TestRunEndToEnd(t *testing.T) {
	m, anomalies, hourly := Run(120, 42, 8)
	if m.RowsLoaded != 1440 || m.Racks != 12 {
		t.Fatalf("bad metrics: %+v", m)
	}
	if !m.Quality.Passed {
		t.Fatalf("quality gate failed in full run: %+v", m.Quality)
	}
	if m.AnomaliesDetected != len(anomalies) || m.AggHourlyRows != len(hourly) {
		t.Fatalf("metrics inconsistent with artefacts: %+v", m)
	}
}
