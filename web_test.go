package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthDemoPanel(t *testing.T) {
	h := handler()
	for _, tc := range []struct{ method, path, body, want string }{
		{"GET", "/api/health", "", `"agente":"ara1212"`},
		{"GET", "/api/demo", "", `"fillRatePct"`},
		{"POST", "/api/panel", `{"items":[{"sku":"X","name":"X","shelf":"A","onHand":50,"target":100,"demandPerDay":5,"unitCost":2,"lastMoveDays":1}]}`, `"fillPct":50`},
		{"GET", "/", "", "Inventory Panel"},
	} {
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), tc.want) {
			t.Fatalf("%s %s -> %d %s", tc.method, tc.path, rec.Code, rec.Body.String())
		}
	}
}
