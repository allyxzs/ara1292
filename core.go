package main

import (
	"fmt"
	"math"
	"strings"
)

// FunnelOrder is the canonical sequence of local-marketing stages.
var FunnelOrder = []string{"reach", "visits", "clicks", "calls", "directions", "conversions"}

type MetricInput struct {
	Key      string  `json:"key"`
	Value    float64 `json:"value"`
	Goal     float64 `json:"goal"`
	Previous float64 `json:"previous"`
}

type PanelInput struct {
	Business string        `json:"business"`
	Period   string        `json:"period"`
	Elapsed  float64       `json:"elapsed"`
	Metrics  []MetricInput `json:"metrics"`
}

type MetricReport struct {
	Key                    string  `json:"key"`
	Value                  float64 `json:"value"`
	Goal                   float64 `json:"goal"`
	Previous               float64 `json:"previous"`
	AttainmentPct          float64 `json:"attainment_pct"`
	ChangePct              float64 `json:"change_pct"`
	Projection             float64 `json:"projection"`
	ProjectedAttainmentPct float64 `json:"projected_attainment_pct"`
	Status                 string  `json:"status"` // on_track | watch | behind
}

type FunnelStep struct {
	From    string  `json:"from"`
	To      string  `json:"to"`
	RatePct float64 `json:"rate_pct"`
}

type Summary struct {
	Business string         `json:"business"`
	Period   string         `json:"period"`
	Elapsed  float64        `json:"elapsed"`
	Score    float64        `json:"score"`
	Metrics  []MetricReport `json:"metrics"`
	Funnel   []FunnelStep   `json:"funnel"`
	OnTrack  int            `json:"on_track"`
	Watch    int            `json:"watch"`
	Behind   int            `json:"behind"`
	BestKey  string         `json:"best_key"`
	WorstKey string         `json:"worst_key"`
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

func validKey(k string) bool {
	for _, x := range FunnelOrder {
		if x == k {
			return true
		}
	}
	return false
}

// StatusFor classifies pace by projected end-of-period attainment:
// >=100% on_track, >=85% watch, otherwise behind.
func StatusFor(projectedAttainmentPct float64) string {
	switch {
	case projectedAttainmentPct >= 100:
		return "on_track"
	case projectedAttainmentPct >= 85:
		return "watch"
	default:
		return "behind"
	}
}

// Analyze validates the panel input and computes attainment, change versus
// the previous period, end-of-period projection, funnel conversion rates
// between sequential stages and an overall capped score.
func Analyze(in PanelInput) (Summary, error) {
	if strings.TrimSpace(in.Business) == "" {
		return Summary{}, fmt.Errorf("business is required")
	}
	if strings.TrimSpace(in.Period) == "" {
		return Summary{}, fmt.Errorf("period is required")
	}
	if in.Elapsed <= 0 || in.Elapsed > 1 {
		return Summary{}, fmt.Errorf("elapsed must be in (0,1], got %v", in.Elapsed)
	}
	if len(in.Metrics) == 0 {
		return Summary{}, fmt.Errorf("at least one metric is required")
	}
	seen := map[string]bool{}
	byKey := map[string]MetricInput{}
	for _, m := range in.Metrics {
		if !validKey(m.Key) {
			return Summary{}, fmt.Errorf("unknown metric key %q (allowed: %s)", m.Key, strings.Join(FunnelOrder, ", "))
		}
		if seen[m.Key] {
			return Summary{}, fmt.Errorf("duplicate metric key %q", m.Key)
		}
		seen[m.Key] = true
		if m.Goal <= 0 {
			return Summary{}, fmt.Errorf("metric %s: goal must be > 0", m.Key)
		}
		if m.Value < 0 || m.Previous < 0 {
			return Summary{}, fmt.Errorf("metric %s: value and previous must be >= 0", m.Key)
		}
		byKey[m.Key] = m
	}

	s := Summary{Business: in.Business, Period: in.Period, Elapsed: in.Elapsed}
	scoreSum := 0.0
	best, worst := -1.0, math.Inf(1)
	// Reports follow the canonical funnel order, not input order.
	for _, key := range FunnelOrder {
		m, ok := byKey[key]
		if !ok {
			continue
		}
		att := m.Value / m.Goal * 100
		change := 0.0
		if m.Previous > 0 {
			change = (m.Value - m.Previous) / m.Previous * 100
		} else if m.Value > 0 {
			change = 100
		}
		proj := m.Value / in.Elapsed
		projAtt := proj / m.Goal * 100
		r := MetricReport{
			Key: key, Value: m.Value, Goal: m.Goal, Previous: m.Previous,
			AttainmentPct: round2(att), ChangePct: round2(change),
			Projection: round2(proj), ProjectedAttainmentPct: round2(projAtt),
			Status: StatusFor(projAtt),
		}
		s.Metrics = append(s.Metrics, r)
		scoreSum += math.Min(att, 100)
		switch r.Status {
		case "on_track":
			s.OnTrack++
		case "watch":
			s.Watch++
		default:
			s.Behind++
		}
		if att > best {
			best, s.BestKey = att, key
		}
		if att < worst {
			worst, s.WorstKey = att, key
		}
	}
	s.Score = round2(scoreSum / float64(len(s.Metrics)))

	// Funnel conversion between sequential stages present in the input.
	for i := 0; i+1 < len(s.Metrics); i++ {
		rate := 0.0
		if s.Metrics[i].Value > 0 {
			rate = s.Metrics[i+1].Value / s.Metrics[i].Value * 100
		}
		s.Funnel = append(s.Funnel, FunnelStep{
			From: s.Metrics[i].Key, To: s.Metrics[i+1].Key, RatePct: round2(rate),
		})
	}
	return s, nil
}

// DemoInput is the deterministic offline demo: a fictional neighborhood
// bakery, period 2026-12 at 55% elapsed, reference date 2026-12-17.
func DemoInput() PanelInput {
	return PanelInput{
		Business: "Padaria Horizonte (fictional)",
		Period:   "2026-12",
		Elapsed:  0.55,
		Metrics: []MetricInput{
			{Key: "reach", Value: 18400, Goal: 25000, Previous: 15200},
			{Key: "visits", Value: 3200, Goal: 5000, Previous: 2900},
			{Key: "clicks", Value: 1450, Goal: 2000, Previous: 1180},
			{Key: "calls", Value: 210, Goal: 300, Previous: 185},
			{Key: "directions", Value: 640, Goal: 900, Previous: 520},
			{Key: "conversions", Value: 128, Goal: 200, Previous: 96},
		},
	}
}
