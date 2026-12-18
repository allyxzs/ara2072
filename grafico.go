
package main

import "fmt"

// GraficoSVG is deterministic: readiness score per demo session.
func GraficoSVG() string {
	sessions := DemoSessions()
	bars := ""
	for i, s := range sessions {
		sc := SessionScore(s)
		w := sc * 5.6
		y := 70 + i*52
		bars += fmt.Sprintf("<text x=\"24\" y=\"%d\" font-family=\"sans-serif\" font-size=\"17\" fill=\"#eef1f6\">S%d</text>"+
			"<rect x=\"80\" y=\"%d\" width=\"%.1f\" height=\"28\" rx=\"9\" fill=\"#2dd4bf\" fill-opacity=\"%.2f\"/>"+
			"<text x=\"%.1f\" y=\"%d\" font-family=\"sans-serif\" font-size=\"16\" fill=\"#2dd4bf\">%.1f</text>",
			y+20, i+1, y, w, 0.45+float64(i)*0.13, 88+w, y+20, sc)
	}
	return "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 820 360\">" +
		"<rect width=\"820\" height=\"360\" rx=\"22\" fill=\"#0a0c12\"/>" +
		"<text x=\"24\" y=\"42\" font-family=\"sans-serif\" font-size=\"22\" font-weight=\"bold\" fill=\"#eef1f6\">ARA 2072 — readiness score per session (demo)</text>" +
		bars + "</svg>\n"
}
