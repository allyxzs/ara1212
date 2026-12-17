package main

import (
	"os"
	"strings"
	"testing"
)

func TestDemoPanel(t *testing.T) {
	s, err := Analyze(DemoItems())
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Items) != 12 || len(s.Shelves) != 4 {
		t.Fatalf("items=%d shelves=%d", len(s.Items), len(s.Shelves))
	}
	if s.FillRatePct <= 0 || s.FillRatePct > 100 {
		t.Fatalf("fill rate %v", s.FillRatePct)
	}
	if s.DeadStockValue <= 0 {
		t.Fatal("expected dead stock (cocoa/nuts idle 90+ days)")
	}
}

func TestStatusesAndTurns(t *testing.T) {
	s, err := Analyze([]Item{
		{"X", "X low", "A", 10, 100, 5, 2, 1},
		{"Y", "Y over", "A", 200, 100, 5, 2, 1},
		{"Z", "Z dead", "B", 50, 100, 0, 10, 200},
	})
	if err != nil {
		t.Fatal(err)
	}
	if s.Items[0].Status != "critical" || s.Items[1].Status != "excess" || s.Items[2].Status != "dead" {
		t.Fatalf("statuses %+v", s.Items)
	}
	if s.DeadStockValue != 500 {
		t.Fatalf("dead value %v", s.DeadStockValue)
	}
}

func TestValidation(t *testing.T) {
	if _, err := Analyze(nil); err == nil {
		t.Fatal("empty should fail")
	}
	if _, err := Analyze([]Item{{"X", "X", "A", 1, 0, 1, 1, 0}}); err == nil {
		t.Fatal("target 0 should fail")
	}
}

func TestChartDeterministic(t *testing.T) {
	if ChartSVG() != ChartSVG() || !strings.Contains(ChartSVG(), "A1 Coffee") {
		t.Fatal("chart not deterministic / missing SKU")
	}
}

func TestTrilingualPage(t *testing.T) {
	keys := []string{"demo", "reload", "rows", "note", "colName", "colValue", "colDetail", "colStatus", "st_ok", "st_warn", "st_critical", "st_excess", "st_reorder", "st_unstable", "st_stable", "st_bottleneck", "st_dead", "lang", "loading", "title", "subtitle", "heroTitle", "heroHint", "k1", "k2", "k3", "k4"}
	for _, k := range keys {
		if n := strings.Count(pageHTML, "\""+k+"\":"); n != 3 {
			t.Fatalf("key %s appears %d times, want 3 (en/pt/es)", k, n)
		}
	}
	for _, frag := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`,
		`localStorage.getItem("ara1212-lang")`, `localStorage.setItem("ara1212-lang"`,
		`||"en"`, "document.documentElement.lang",
		"Inventory Panel", "Painel de Estoque", "Panel de Inventario"} {
		if !strings.Contains(pageHTML, frag) {
			t.Fatalf("page missing %s", frag)
		}
	}
}

func TestReadmesLinkEachOther(t *testing.T) {
	for _, name := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, other := range []string{"README.md", "README.pt-BR.md", "README.es.md",
			"assets/demo.gif", "assets/print.png", "assets/grafico.svg"} {
			if !strings.Contains(string(raw), other) {
				t.Fatalf("%s missing %s", name, other)
			}
		}
	}
}
