package main

import (
	"math"
	"strings"
	"testing"
)

func TestDemoNumbers(t *testing.T) {
	s, err := Analyze(DemoInput())
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Metrics) != 6 || len(s.Funnel) != 5 {
		t.Fatalf("metrics=%d funnel=%d", len(s.Metrics), len(s.Funnel))
	}
	reach := s.Metrics[0]
	if reach.Key != "reach" || reach.AttainmentPct != 73.6 {
		t.Fatalf("reach %+v", reach)
	}
	if math.Abs(reach.ChangePct-21.05) > 0.01 {
		t.Fatalf("change %v", reach.ChangePct)
	}
	// projection 18400/0.55 = 33454.55 -> 133.82% of goal, on_track
	if math.Abs(reach.Projection-33454.55) > 0.01 || reach.Status != "on_track" {
		t.Fatalf("projection %+v", reach)
	}
	// funnel reach->visits 3200/18400 = 17.39%
	if s.Funnel[0].From != "reach" || s.Funnel[0].To != "visits" || math.Abs(s.Funnel[0].RatePct-17.39) > 0.01 {
		t.Fatalf("funnel %+v", s.Funnel[0])
	}
	if s.Score <= 0 || s.Score > 100 || s.BestKey == "" || s.WorstKey == "" {
		t.Fatalf("score/best/worst %+v", s)
	}
	if s.OnTrack+s.Watch+s.Behind != 6 {
		t.Fatalf("status counts %+v", s)
	}
}

func TestScoreCapAndStatus(t *testing.T) {
	s, err := Analyze(PanelInput{Business: "X", Period: "2026-12", Elapsed: 1, Metrics: []MetricInput{
		{Key: "reach", Value: 300, Goal: 100, Previous: 0},
		{Key: "visits", Value: 50, Goal: 100, Previous: 100},
	}})
	if err != nil {
		t.Fatal(err)
	}
	// capped score: (100 + 50) / 2 = 75
	if s.Score != 75 {
		t.Fatalf("score %v", s.Score)
	}
	if s.Metrics[0].ChangePct != 100 { // previous 0, value > 0
		t.Fatalf("change %v", s.Metrics[0].ChangePct)
	}
	if s.Metrics[1].Status != "behind" || s.Metrics[1].ChangePct != -50 {
		t.Fatalf("visits %+v", s.Metrics[1])
	}
	if StatusFor(100) != "on_track" || StatusFor(85) != "watch" || StatusFor(84.9) != "behind" {
		t.Fatal("status thresholds")
	}
}

func TestValidation(t *testing.T) {
	base := DemoInput()
	bad := []PanelInput{
		{Business: "", Period: "2026-12", Elapsed: 0.5, Metrics: base.Metrics},
		{Business: "X", Period: "", Elapsed: 0.5, Metrics: base.Metrics},
		{Business: "X", Period: "2026-12", Elapsed: 0, Metrics: base.Metrics},
		{Business: "X", Period: "2026-12", Elapsed: 1.5, Metrics: base.Metrics},
		{Business: "X", Period: "2026-12", Elapsed: 0.5},
		{Business: "X", Period: "2026-12", Elapsed: 0.5, Metrics: []MetricInput{{Key: "likes", Value: 1, Goal: 2}}},
		{Business: "X", Period: "2026-12", Elapsed: 0.5, Metrics: []MetricInput{{Key: "reach", Value: 1, Goal: 0}}},
		{Business: "X", Period: "2026-12", Elapsed: 0.5, Metrics: []MetricInput{{Key: "reach", Value: -1, Goal: 2}}},
		{Business: "X", Period: "2026-12", Elapsed: 0.5, Metrics: []MetricInput{{Key: "reach", Value: 1, Goal: 2, Previous: -3}}},
		{Business: "X", Period: "2026-12", Elapsed: 0.5, Metrics: []MetricInput{
			{Key: "reach", Value: 1, Goal: 2}, {Key: "reach", Value: 2, Goal: 3}}},
	}
	for i, in := range bad {
		if _, err := Analyze(in); err == nil {
			t.Fatalf("case %d should fail", i)
		}
	}
}

func TestFunnelOrderAndZero(t *testing.T) {
	// Input out of order: reports and funnel follow canonical order.
	s, err := Analyze(PanelInput{Business: "X", Period: "2026-12", Elapsed: 0.5, Metrics: []MetricInput{
		{Key: "conversions", Value: 10, Goal: 20},
		{Key: "reach", Value: 0, Goal: 100},
		{Key: "visits", Value: 5, Goal: 10},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if s.Metrics[0].Key != "reach" || s.Metrics[2].Key != "conversions" {
		t.Fatalf("order %+v", s.Metrics)
	}
	if s.Funnel[0].RatePct != 0 { // division by zero stage
		t.Fatalf("zero funnel %+v", s.Funnel[0])
	}
}

func TestGraficoDeterministic(t *testing.T) {
	s, _ := Analyze(DemoInput())
	a, b := ChartSVG(s), ChartSVG(s)
	if a != b || !strings.Contains(a, "ARA 1292") || !strings.Contains(a, "73.60%") {
		t.Fatal("grafico not deterministic/complete")
	}
}
