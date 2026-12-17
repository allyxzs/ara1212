// core.go — ARA 1212 Inventory Panel: fill rate, turns, dead stock, shelves.
package main

import (
	"fmt"
	"math"
	"sort"
)

type Item struct {
	SKU          string  `json:"sku"`
	Name         string  `json:"name"`
	Shelf        string  `json:"shelf"`
	OnHand       float64 `json:"onHand"`
	Target       float64 `json:"target"`
	DemandPerDay float64 `json:"demandPerDay"`
	UnitCost     float64 `json:"unitCost"`
	LastMoveDays float64 `json:"lastMoveDays"`
}
type ItemResult struct {
	SKU        string  `json:"sku"`
	Name       string  `json:"name"`
	Shelf      string  `json:"shelf"`
	FillPct    float64 `json:"fillPct"`
	Turns      float64 `json:"turns"`
	StockValue float64 `json:"stockValue"`
	Status     string  `json:"status"`
}
type ShelfResult struct {
	Shelf   string  `json:"shelf"`
	FillPct float64 `json:"fillPct"`
	SKUs    int     `json:"skus"`
}
type KPI struct {
	K string `json:"k"`
	V string `json:"v"`
}
type Row struct {
	Name   string  `json:"name"`
	Value  string  `json:"value"`
	Detail string  `json:"detail"`
	Status string  `json:"status"`
	Fill   float64 `json:"fill"`
}
type Summary struct {
	Date           string        `json:"date"`
	Items          []ItemResult  `json:"items"`
	Shelves        []ShelfResult `json:"shelves"`
	FillRatePct    float64       `json:"fillRatePct"`
	DeadStockValue float64       `json:"deadStockValue"`
	OnTarget       int           `json:"onTarget"`
	KPIs           []KPI         `json:"kpis"`
	Rows           []Row         `json:"rows"`
}

func r2(x float64) float64 { return math.Round(x*100) / 100 }

func Analyze(items []Item) (Summary, error) {
	if len(items) == 0 {
		return Summary{}, fmt.Errorf("no items: expected {\"items\":[...]}")
	}
	var out []ItemResult
	var rows []Row
	var sumCapped, sumTarget, dead float64
	onTarget := 0
	shelfAgg := map[string][3]float64{} // capped, target, count
	for _, it := range items {
		if it.SKU == "" || it.Name == "" || it.Target <= 0 || it.OnHand < 0 {
			return Summary{}, fmt.Errorf("%s: sku/name required, target>0, onHand>=0", it.SKU)
		}
		fill := it.OnHand / it.Target * 100
		turns := 0.0
		if it.OnHand > 0 {
			turns = it.DemandPerDay * 365 / it.OnHand
		}
		status := "ok"
		switch {
		case it.LastMoveDays >= 90 && it.OnHand > 0:
			status = "dead"
			dead += it.OnHand * it.UnitCost
		case fill < 40:
			status = "critical"
		case fill < 75:
			status = "warn"
		case fill > 130:
			status = "excess"
		}
		if fill >= 75 && fill <= 130 {
			onTarget++
		}
		sumCapped += math.Min(it.OnHand, it.Target)
		sumTarget += it.Target
		agg := shelfAgg[it.Shelf]
		agg[0] += math.Min(it.OnHand, it.Target)
		agg[1] += it.Target
		agg[2]++
		shelfAgg[it.Shelf] = agg
		out = append(out, ItemResult{it.SKU, it.Name, it.Shelf, r2(fill), r2(turns),
			r2(it.OnHand * it.UnitCost), status})
		rows = append(rows, Row{it.Name, fmt.Sprintf("%.0f%%", fill),
			fmt.Sprintf("%s · shelf %s · turns %.1f/y", it.SKU, it.Shelf, turns), status, fill})
	}
	var shelves []ShelfResult
	for name, agg := range shelfAgg {
		shelves = append(shelves, ShelfResult{name, r2(agg[0] / agg[1] * 100), int(agg[2])})
	}
	sort.Slice(shelves, func(i, j int) bool { return shelves[i].Shelf < shelves[j].Shelf })
	fillRate := r2(sumCapped / sumTarget * 100)
	return Summary{
		Date: "2026-12-17", Items: out, Shelves: shelves, FillRatePct: fillRate,
		DeadStockValue: r2(dead), OnTarget: onTarget,
		KPIs: []KPI{{"k1", fmt.Sprintf("%.0f%%", fillRate)}, {"k2", fmt.Sprintf("%d", len(items))},
			{"k3", fmt.Sprintf("%.0f", dead)}, {"k4", fmt.Sprintf("%d/%d", onTarget, len(items))}},
		Rows: rows,
	}, nil
}

func DemoItems() []Item {
	return []Item{
		{"A1", "A1 Coffee", "A", 460, 500, 20, 18.5, 1},
		{"A2", "A2 Rice", "A", 180, 400, 20, 24, 2},
		{"A3", "A3 Olive oil", "A", 354, 300, 5, 42, 6},
		{"B1", "B1 Pasta", "B", 608, 800, 40, 6.2, 1},
		{"B2", "B2 Beans", "B", 155, 500, 30, 9.8, 3},
		{"B3", "B3 Sugar", "B", 606, 600, 20, 5.4, 4},
		{"C1", "C1 Flour", "C", 272, 400, 20, 4.9, 5},
		{"C2", "C2 Tea", "C", 435, 300, 5, 11, 40},
		{"C3", "C3 Salt", "C", 352, 400, 8, 2.1, 9},
		{"D1", "D1 Cocoa", "D", 108, 200, 4, 27, 120},
		{"D2", "D2 Honey", "D", 194, 200, 6, 15, 7},
		{"D3", "D3 Nuts", "D", 52, 200, 7, 31, 150},
	}
}
