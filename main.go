package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func printSummary(s Summary, lang string) {
	titles := map[string]string{
		"en": "ARA 1212 Inventory Panel — demo (fictional shelves) (2026-12-17)",
		"pt": "ARA 1212 Painel de Estoque — demo (prateleiras fictícias) (2026-12-17)",
		"es": "ARA 1212 Panel de Inventario — demo (estanterías ficticias) (2026-12-17)"}
	fmt.Println(titles[lang])
	for _, it := range s.Items {
		fmt.Printf("- %-14s shelf %s  fill %5.0f%%  turns %5.1f/y  value %8.2f  %s\n",
			it.Name, it.Shelf, it.FillPct, it.Turns, it.StockValue, it.Status)
	}
	for _, sh := range s.Shelves {
		fmt.Printf("shelf %s: fill %.0f%% (%d SKUs)\n", sh.Shelf, sh.FillPct, sh.SKUs)
	}
	fmt.Printf("fill rate %.1f%% · %d/%d on target · dead stock value %.2f\n",
		s.FillRatePct, s.OnTarget, len(s.Items), s.DeadStockValue)
}

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) && (args[i+1] == "pt" || args[i+1] == "es") {
			return args[i+1]
		}
	}
	return "en"
}

func main() {
	args := os.Args[1:]
	lang := langArg(args)
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	asJSON := false
	for _, a := range args {
		if a == "--json" {
			asJSON = true
		}
	}
	emit := func(s Summary) {
		if asJSON {
			raw, _ := json.MarshalIndent(s, "", "  ")
			fmt.Println(string(raw))
		} else {
			printSummary(s, lang)
		}
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1212 1.0.0")
	case "demo":
		s, err := Analyze(DemoItems())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		emit(s)
	case "panel", "painel":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1212 panel exemplo/prateleiras.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var req panelRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		s, err := Analyze(req.Items)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		emit(s)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG()), 0o644); err != nil {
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
		fmt.Fprintln(os.Stderr, "commands: demo | panel <file.json> | grafico [out.svg] | serve | --version [--lang en|pt|es]")
		os.Exit(2)
	}
}
