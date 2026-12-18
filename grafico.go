package main

import (
	"fmt"
	"math"
	"strings"
)

// graficoSVG renders the deterministic chart from the demo result.
func graficoSVG() string {
	r := plan(demoInput())
	max := 1.0
	for _, row := range r.Items {
		max = math.Max(max, math.Abs(row.Value))
	}
	height := 90 + len(r.Items)*46
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="880" height="%d" viewBox="0 0 880 %d">`, height, height)
	fmt.Fprintf(&b, `<rect width="880" height="%d" fill="#0b0e14"/>`, height)
	fmt.Fprintf(&b, `<text x="24" y="40" fill="#f9a8d4" font-size="24" font-weight="bold">ARA 1856 — Pet Travel Planner</text>`)
	for i, row := range r.Items {
		y := 70 + i*46
		w := math.Max(8, math.Abs(row.Value)/max*480)
		fmt.Fprintf(&b, `<text x="24" y="%d" fill="#e8ecf3" font-size="15">%s</text>`, y+20, row.Name)
		fmt.Fprintf(&b, `<rect x="300" y="%d" width="%.1f" height="26" rx="13" fill="#f9a8d4"/>`, y, w)
		fmt.Fprintf(&b, `<text x="%.1f" y="%d" fill="#c6cdd9" font-size="14">%s</text>`, 308+w, y+19, row.Detail)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
