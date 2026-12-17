// Core of ARA 1120 Anxiety Companion: summarizes dated anxiety
// check-ins and suggests 4-4-6 breathing cycles. Not therapy,
// diagnosis, treatment or a risk assessment.
package main

import (
	"fmt"
	"math"
	"regexp"
	"sort"
)

type Checkin struct {
	Date       string   `json:"date"`
	Anxiety    float64  `json:"anxiety"`
	SleepHours float64  `json:"sleepHours"`
	Triggers   []string `json:"triggers"`
	Coping     []string `json:"coping"`
}

type Count struct {
	Code  string `json:"code"`
	Count int    `json:"count"`
}

type Breathing struct {
	Pattern      string `json:"pattern"`
	Cycles       int    `json:"cycles"`
	TotalSeconds int    `json:"totalSeconds"`
}

type Summary struct {
	Days       int     `json:"days"`
	AvgAnxiety float64 `json:"avgAnxiety"`
	AvgSleep   float64 `json:"avgSleepHours"`
	Trend      string  `json:"trend"`
	Slope      float64 `json:"slopePerDay"`
	CalmDays   int     `json:"calmDays"`
	HighDays   int     `json:"highDays"`
	PeakDate   string  `json:"peakDate"`
	PeakValue  float64 `json:"peakValue"`
	Latest     float64 `json:"latestAnxiety"`
}

type Analysis struct {
	Checkins    []Checkin `json:"checkins"`
	Summary     Summary   `json:"summary"`
	Triggers    []Count   `json:"triggers"`
	Coping      []Count   `json:"coping"`
	Breathing   Breathing `json:"breathing"`
	Suggestions []string  `json:"suggestions"`
}

var (
	triggerCodes = map[string]bool{"work": true, "health": true, "money": true,
		"social": true, "news": true, "poor_sleep": true, "none": true}
	copingCodes = map[string]bool{"breathing": true, "walk": true, "talk": true,
		"journal": true, "rest": true, "none": true}
	dateRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
)

func r2(n float64) float64 { return math.Round(n*100) / 100 }

func counts(checkins []Checkin, pick func(Checkin) []string) []Count {
	m := map[string]int{}
	for _, c := range checkins {
		for _, code := range pick(c) {
			if code != "none" {
				m[code]++
			}
		}
	}
	out := []Count{}
	for code, n := range m {
		out = append(out, Count{code, n})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Code < out[j].Code
	})
	return out
}

func Analyze(checkins []Checkin) (Analysis, error) {
	if len(checkins) == 0 {
		return Analysis{}, fmt.Errorf("expected a non-empty list of check-ins")
	}
	for i, c := range checkins {
		if !dateRe.MatchString(c.Date) {
			return Analysis{}, fmt.Errorf("check-in %d: date must be YYYY-MM-DD", i)
		}
		if c.Anxiety < 0 || c.Anxiety > 10 {
			return Analysis{}, fmt.Errorf("check-in %d: anxiety must be 0..10", i)
		}
		if c.SleepHours < 0 || c.SleepHours > 24 {
			return Analysis{}, fmt.Errorf("check-in %d: sleepHours must be 0..24", i)
		}
		for _, t := range c.Triggers {
			if !triggerCodes[t] {
				return Analysis{}, fmt.Errorf("check-in %d: unknown trigger %q", i, t)
			}
		}
		for _, t := range c.Coping {
			if !copingCodes[t] {
				return Analysis{}, fmt.Errorf("check-in %d: unknown coping %q", i, t)
			}
		}
		if checkins[i].Triggers == nil {
			checkins[i].Triggers = []string{"none"}
		}
		if checkins[i].Coping == nil {
			checkins[i].Coping = []string{"none"}
		}
	}
	sort.Slice(checkins, func(i, j int) bool { return checkins[i].Date < checkins[j].Date })
	for i := 1; i < len(checkins); i++ {
		if checkins[i].Date == checkins[i-1].Date {
			return Analysis{}, fmt.Errorf("duplicate date %s: one check-in per day", checkins[i].Date)
		}
	}
	n := float64(len(checkins))
	var sumA, sumS float64
	calm, high := 0, 0
	peak := checkins[0]
	for _, c := range checkins {
		sumA += c.Anxiety
		sumS += c.SleepHours
		if c.Anxiety <= 3 {
			calm++
		}
		if c.Anxiety >= 7 {
			high++
		}
		if c.Anxiety > peak.Anxiety {
			peak = c
		}
	}
	mx, my := (n-1)/2, sumA/n
	var num, den float64
	for i, c := range checkins {
		num += (float64(i) - mx) * (c.Anxiety - my)
		den += (float64(i) - mx) * (float64(i) - mx)
	}
	slope := 0.0
	if den > 0 {
		slope = num / den
	}
	trend := "stable"
	if slope > 0.05 {
		trend = "up"
	} else if slope < -0.05 {
		trend = "down"
	}
	latest := checkins[len(checkins)-1].Anxiety
	cycles := 4
	if latest > 6 {
		cycles = 8
	} else if latest > 3 {
		cycles = 6
	}
	avgSleep := r2(sumS / n)
	suggestions := []string{}
	if avgSleep < 6.5 {
		suggestions = append(suggestions, "sleep")
	}
	if high >= 3 || trend == "up" {
		suggestions = append(suggestions, "support")
	}
	suggestions = append(suggestions, "breathing", "routine")
	if len(suggestions) == 2 {
		suggestions = append(suggestions, "keep")
	}
	return Analysis{
		Checkins: checkins,
		Summary: Summary{
			Days: len(checkins), AvgAnxiety: r2(sumA / n), AvgSleep: avgSleep,
			Trend: trend, Slope: r2(slope), CalmDays: calm, HighDays: high,
			PeakDate: peak.Date, PeakValue: peak.Anxiety, Latest: latest,
		},
		Triggers:    counts(checkins, func(c Checkin) []string { return c.Triggers }),
		Coping:      counts(checkins, func(c Checkin) []string { return c.Coping }),
		Breathing:   Breathing{Pattern: "4-4-6", Cycles: cycles, TotalSeconds: cycles * 14},
		Suggestions: suggestions,
	}, nil
}
