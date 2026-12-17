package main

import "testing"

func TestDemoDeterministicKnownValues(t *testing.T) {
	a, b := Demo(), Demo()
	if a.Summary != b.Summary {
		t.Fatal("demo not deterministic")
	}
	s := a.Summary
	if s.Days != 14 || s.AvgAnxiety != 4.86 || s.CalmDays != 2 || s.HighDays != 2 {
		t.Fatalf("unexpected summary %+v", s)
	}
	if s.Trend != "down" {
		t.Fatalf("trend = %s, want down", s.Trend)
	}
	if a.Breathing.Cycles != 6 || a.Breathing.TotalSeconds != 84 || a.Breathing.Pattern != "4-4-6" {
		t.Fatalf("breathing %+v", a.Breathing)
	}
	if a.Triggers[0].Code != "work" || a.Triggers[0].Count != 4 {
		t.Fatalf("triggers %+v", a.Triggers)
	}
}

func TestBreathingCyclesByLatest(t *testing.T) {
	for latest, want := range map[float64]int{2: 4, 5: 6, 9: 8} {
		a, err := Analyze([]Checkin{{Date: "2026-12-17", Anxiety: latest, SleepHours: 7}})
		if err != nil || a.Breathing.Cycles != want {
			t.Fatalf("latest %v: cycles %d err %v, want %d", latest, a.Breathing.Cycles, err, want)
		}
	}
}

func TestHighDaysSuggestSupport(t *testing.T) {
	a, err := Analyze([]Checkin{
		{Date: "2026-12-01", Anxiety: 8, SleepHours: 5},
		{Date: "2026-12-02", Anxiety: 9, SleepHours: 5},
		{Date: "2026-12-03", Anxiety: 7, SleepHours: 6},
	})
	if err != nil {
		t.Fatal(err)
	}
	found := map[string]bool{}
	for _, s := range a.Suggestions {
		found[s] = true
	}
	if !found["support"] || !found["sleep"] {
		t.Fatalf("suggestions %v", a.Suggestions)
	}
}

func TestValidation(t *testing.T) {
	bad := [][]Checkin{
		{},
		{{Date: "17/12/2026", Anxiety: 5, SleepHours: 7}},
		{{Date: "2026-12-17", Anxiety: 11, SleepHours: 7}},
		{{Date: "2026-12-17", Anxiety: 5, SleepHours: 7, Triggers: []string{"x"}}},
		{{Date: "2026-12-17", Anxiety: 5, SleepHours: 7, Coping: []string{"x"}}},
		{{Date: "2026-12-17", Anxiety: 5, SleepHours: 7},
			{Date: "2026-12-17", Anxiety: 4, SleepHours: 7}},
	}
	for i, in := range bad {
		if _, err := Analyze(in); err == nil {
			t.Fatalf("case %d should fail", i)
		}
	}
}

func TestChartDeterministic(t *testing.T) {
	svg := Grafico()
	if svg != Grafico() {
		t.Fatal("chart not deterministic")
	}
	if len(svg) < 500 {
		t.Fatalf("chart too small: %d bytes", len(svg))
	}
}
