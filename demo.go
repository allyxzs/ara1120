// Deterministic fictional check-ins (reference date 2026-12-17).
package main

import (
	"fmt"
	"strings"
)

var demoCheckins = []Checkin{
	{Date: "2026-12-04", Anxiety: 6, SleepHours: 6.0, Triggers: []string{"work"}, Coping: []string{"breathing"}},
	{Date: "2026-12-05", Anxiety: 7, SleepHours: 5.5, Triggers: []string{"work", "poor_sleep"}, Coping: []string{"none"}},
	{Date: "2026-12-06", Anxiety: 5, SleepHours: 6.5, Triggers: []string{"news"}, Coping: []string{"walk"}},
	{Date: "2026-12-07", Anxiety: 6, SleepHours: 6.0, Triggers: []string{"money"}, Coping: []string{"journal"}},
	{Date: "2026-12-08", Anxiety: 4, SleepHours: 7.5, Triggers: []string{"none"}, Coping: []string{"walk"}},
	{Date: "2026-12-09", Anxiety: 5, SleepHours: 7.0, Triggers: []string{"social"}, Coping: []string{"talk"}},
	{Date: "2026-12-10", Anxiety: 7, SleepHours: 6.0, Triggers: []string{"work"}, Coping: []string{"breathing"}},
	{Date: "2026-12-11", Anxiety: 5, SleepHours: 7.0, Triggers: []string{"health"}, Coping: []string{"rest"}},
	{Date: "2026-12-12", Anxiety: 4, SleepHours: 7.5, Triggers: []string{"none"}, Coping: []string{"walk"}},
	{Date: "2026-12-13", Anxiety: 3, SleepHours: 8.0, Triggers: []string{"none"}, Coping: []string{"breathing"}},
	{Date: "2026-12-14", Anxiety: 5, SleepHours: 7.0, Triggers: []string{"work"}, Coping: []string{"talk"}},
	{Date: "2026-12-15", Anxiety: 4, SleepHours: 7.5, Triggers: []string{"news"}, Coping: []string{"journal"}},
	{Date: "2026-12-16", Anxiety: 3, SleepHours: 8.0, Triggers: []string{"none"}, Coping: []string{"walk"}},
	{Date: "2026-12-17", Anxiety: 4, SleepHours: 7.5, Triggers: []string{"social"}, Coping: []string{"breathing"}},
}

func Demo() Analysis {
	a, err := Analyze(append([]Checkin{}, demoCheckins...))
	if err != nil {
		panic(err)
	}
	return a
}

func Report(a Analysis, title string) string {
	s := a.Summary
	var b strings.Builder
	fmt.Fprintf(&b, "ARA 1120 Anxiety Companion — %s (2026-12-17)\n", title)
	fmt.Fprintf(&b, "Days: %d · Avg anxiety: %.2f/10 · Avg sleep: %.2fh · Trend: %s (%.2f/day)\n",
		s.Days, s.AvgAnxiety, s.AvgSleep, s.Trend, s.Slope)
	fmt.Fprintf(&b, "Calm days: %d · High days: %d · Peak: %s (%.0f)\n\n",
		s.CalmDays, s.HighDays, s.PeakDate, s.PeakValue)
	b.WriteString("Daily wave (anxiety):\n")
	for _, c := range a.Checkins {
		fmt.Fprintf(&b, "  %s  anxiety %4.0f  sleep %.1fh  triggers %s  coping %s\n",
			c.Date, c.Anxiety, c.SleepHours, strings.Join(c.Triggers, ","), strings.Join(c.Coping, ","))
	}
	join := func(cs []Count) string {
		parts := []string{}
		for _, c := range cs {
			parts = append(parts, fmt.Sprintf("%s x%d", c.Code, c.Count))
		}
		if len(parts) == 0 {
			return "none"
		}
		return strings.Join(parts, " · ")
	}
	fmt.Fprintf(&b, "\nTriggers: %s\nCoping that helped: %s\n", join(a.Triggers), join(a.Coping))
	fmt.Fprintf(&b, "Breathing 4-4-6: %d cycles (%d seconds)\n", a.Breathing.Cycles, a.Breathing.TotalSeconds)
	fmt.Fprintf(&b, "Gentle suggestions: %s\n", strings.Join(a.Suggestions, ", "))
	b.WriteString("Not therapy, diagnosis or treatment. In crisis, seek professional help or local emergency services.\n")
	return b.String()
}
