package main

import "fmt"

// ChartSVG renders fill % per SKU from the demo, deterministically.
func ChartSVG() string {
	s, _ := Analyze(DemoItems())
	bars := ""
	for i, it := range s.Items {
		w := int(460 * min(it.FillPct, 150) / 150)
		color := "#5b8cff"
		if it.FillPct < 40 {
			color = "#f43f5e"
		} else if it.FillPct < 75 {
			color = "#f59e0b"
		} else if it.FillPct > 130 {
			color = "#a855f7"
		}
		bars += fmt.Sprintf("<text x=\"24\" y=\"%d\" fill=\"#f4f6fb\" font-size=\"15\">%s</text>"+
			"<rect x=\"170\" y=\"%d\" width=\"%d\" height=\"22\" rx=\"7\" fill=\"%s\"/>"+
			"<text x=\"%d\" y=\"%d\" fill=\"#5b8cff\" font-size=\"14\">%.0f%%</text>\n",
			84+i*40, it.Name, 67+i*40, w, color, 182+w, 84+i*40, it.FillPct)
	}
	h := 104 + len(s.Items)*40
	return fmt.Sprintf("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"760\" height=\"%d\" viewBox=\"0 0 760 %d\">\n"+
		"<rect width=\"760\" height=\"%d\" fill=\"#050b1d\"/>\n"+
		"<text x=\"24\" y=\"40\" fill=\"#5b8cff\" font-size=\"22\" font-weight=\"bold\">ARA 1212 · fill vs target by SKU (%%)</text>\n%s</svg>\n",
		h, h, h, bars)
}
