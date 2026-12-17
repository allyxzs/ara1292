package main

import (
	"encoding/json"
	"fmt"
	"os"
)

var metricNames = map[string]map[string]string{
	"en": {"reach": "Reach", "visits": "Profile visits", "clicks": "Clicks", "calls": "Calls", "directions": "Directions", "conversions": "Conversions"},
	"pt": {"reach": "Alcance", "visits": "Visitas ao perfil", "clicks": "Cliques", "calls": "Ligações", "directions": "Rotas", "conversions": "Conversões"},
	"es": {"reach": "Alcance", "visits": "Visitas al perfil", "clicks": "Clics", "calls": "Llamadas", "directions": "Cómo llegar", "conversions": "Conversiones"},
}

var statusNames = map[string]map[string]string{
	"en": {"on_track": "on track", "watch": "watch", "behind": "behind"},
	"pt": {"on_track": "no ritmo", "watch": "atenção", "behind": "atrasado"},
	"es": {"on_track": "en ritmo", "watch": "atención", "behind": "atrasado"},
}

func printSummary(s Summary, lang string) {
	titles := map[string]string{
		"en": "ARA 1292 — Local Marketing Panel (demo, 2026-12-17)",
		"pt": "ARA 1292 — Painel de Marketing Local (demo, 2026-12-17)",
		"es": "ARA 1292 — Panel de Marketing Local (demo, 2026-12-17)",
	}
	fmt.Println(titles[lang])
	fmt.Printf("%s · %s · elapsed %.0f%% · score %.2f\n", s.Business, s.Period, s.Elapsed*100, s.Score)
	for _, m := range s.Metrics {
		fmt.Printf("- %-18s %8.0f / %-8.0f %6.2f%% of goal  change %+0.2f%%  projection %8.0f (%0.2f%%)  %s\n",
			metricNames[lang][m.Key], m.Value, m.Goal, m.AttainmentPct, m.ChangePct,
			m.Projection, m.ProjectedAttainmentPct, statusNames[lang][m.Status])
	}
	for _, f := range s.Funnel {
		fmt.Printf("  funnel %s -> %s: %.2f%%\n", metricNames[lang][f.From], metricNames[lang][f.To], f.RatePct)
	}
	fmt.Printf("on_track %d · watch %d · behind %d · best %s · worst %s\n",
		s.OnTrack, s.Watch, s.Behind, metricNames[lang][s.BestKey], metricNames[lang][s.WorstKey])
}

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) {
			if args[i+1] == "pt" || args[i+1] == "es" {
				return args[i+1]
			}
		}
	}
	return "en"
}

func positional(args []string) []string {
	var out []string
	for i := 0; i < len(args); i++ {
		if args[i] == "--lang" {
			i++
			continue
		}
		out = append(out, args[i])
	}
	return out
}

func main() {
	args := positional(os.Args[1:])
	lang := langArg(os.Args[1:])
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1292 1.0.0")
	case "demo":
		s, err := Analyze(DemoInput())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "panel", "painel":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1292 panel exemplo/painel.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var in PanelInput
		if err := json.Unmarshal(raw, &in); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		s, err := Analyze(in)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		s, err := Analyze(DemoInput())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if err := os.WriteFile(out, []byte(ChartSVG(s)), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | panel <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
