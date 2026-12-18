package main

import "fmt"

// Deterministic SVG chart of the demo area score.
func graficoSVG() string {
	rep := analyze(demoInput())
	vals := rep.Hero.Values
	labels := rep.Hero.Labels
	mx := 1.0
	for _, v := range vals {
		if v > mx {
			mx = v
		}
	}
	bars := ""
	for i, v := range vals {
		h := 220 * v / mx
		x := 150 + i*260
		bars += fmt.Sprintf("<rect x=\"%d\" y=\"%.0f\" width=\"150\" height=\"%.0f\" rx=\"14\" fill=\"#22d3ee\" opacity=\"%.2f\"/>", x, 300-h, h, 0.55+0.35*float64(i))
		bars += fmt.Sprintf("<text x=\"%d\" y=\"332\" text-anchor=\"middle\" fill=\"#e7edf7\" font-size=\"17\">%s</text>", x+75, labels[i])
		bars += fmt.Sprintf("<text x=\"%d\" y=\"%.0f\" text-anchor=\"middle\" fill=\"#ffffff\" font-size=\"18\" font-weight=\"bold\">%s</text>", x+75, 286-h, fnum(v))
	}
	return "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 720 370\"><rect width=\"720\" height=\"370\" fill=\"#0a0d14\"/><text x=\"40\" y=\"46\" fill=\"#f3f6fb\" font-size=\"24\" font-weight=\"bold\">ARA 1768 — area score (Black vs White)</text>" + bars + "</svg>\n"
}
