package main

import (
	"fmt"
	"math"
	"strings"
)

// ChartSVG renders goal-attainment bars per metric with the elapsed-pace
// line and a projection marker. Deterministic byte-for-byte.
func ChartSVG(s Summary) string {
	colors := map[string]string{"on_track": "#2dd4bf", "watch": "#facc15", "behind": "#fb7185"}
	names := metricNames["en"]
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 500" role="img" aria-label="Goal attainment by metric">` + "\n")
	b.WriteString(`<rect width="880" height="500" fill="#04202b"/><text x="40" y="46" font-family="monospace" font-size="24" font-weight="700" fill="#e6fffb">ARA 1292 — Goal attainment (%)</text>` + "\n")
	b.WriteString(fmt.Sprintf(`<text x="40" y="74" font-family="monospace" font-size="15" fill="#7dd3d8">%s · %s · score %.2f · dashed line = elapsed pace %.0f%% · tick = projection</text>`+"\n",
		s.Business, s.Period, s.Score, s.Elapsed*100))
	// scale 0..140% -> x 230..800
	x := func(pct float64) float64 { return 230 + math.Min(pct, 140)/140*570 }
	for _, g := range []float64{0, 50, 100, 140} {
		b.WriteString(fmt.Sprintf(`<line x1="%.1f" y1="96" x2="%.1f" y2="452" stroke="#155e6b" stroke-dasharray="3 6"/><text x="%.1f" y="476" font-family="monospace" font-size="13" fill="#7dd3d8">%.0f%%</text>`+"\n",
			x(g), x(g), x(g)-14, g))
	}
	b.WriteString(fmt.Sprintf(`<line x1="%.1f" y1="96" x2="%.1f" y2="452" stroke="#f0fdfa" stroke-dasharray="7 5" stroke-width="2"/>`+"\n", x(s.Elapsed*100), x(s.Elapsed*100)))
	for i, m := range s.Metrics {
		y := 108 + i*58
		b.WriteString(fmt.Sprintf(`<text x="40" y="%d" font-family="monospace" font-size="16" fill="#c9f5f2">%s</text>`, y+24, names[m.Key]))
		b.WriteString(fmt.Sprintf(`<rect x="230" y="%d" width="570" height="34" rx="10" fill="#0a3442"/>`, y))
		b.WriteString(fmt.Sprintf(`<rect x="230" y="%d" width="%.1f" height="34" rx="10" fill="%s"/>`, y, x(m.AttainmentPct)-230, colors[m.Status]))
		b.WriteString(fmt.Sprintf(`<line x1="%.1f" y1="%d" x2="%.1f" y2="%d" stroke="#ffffff" stroke-width="3"/>`, x(m.ProjectedAttainmentPct), y-4, x(m.ProjectedAttainmentPct), y+38))
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%d" font-family="monospace" font-size="15" font-weight="700" fill="#ffffff">%.2f%%</text>`+"\n", x(m.AttainmentPct)+10, y+23, m.AttainmentPct))
	}
	b.WriteString("</svg>\n")
	return b.String()
}
