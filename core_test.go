package main

import (
	"os"
	"strings"
	"testing"
)

func TestDemoSummary(t *testing.T) {
	r := plan(demoInput())
	if r.Summary["pets"] != 2 || r.Summary["cabin_ready"] != 1 {
		t.Fatalf("unexpected summary: %+v", r.Summary)
	}
	if r.Summary["total_water_ml"] != 670 {
		t.Fatalf("water = %v", r.Summary["total_water_ml"])
	}
	if len(r.Warnings) != 1 || r.Warnings[0] != "microchip_missing" {
		t.Fatalf("warnings = %v", r.Warnings)
	}
}

func TestGraficoDeterministic(t *testing.T) {
	if graficoSVG() != graficoSVG() || !strings.Contains(graficoSVG(), "ARA 1856") {
		t.Fatal("chart not deterministic")
	}
}

func TestReadmesLink(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(data), "README.pt-BR.md") ||
			!strings.Contains(string(data), "assets/demo.gif") {
			t.Fatalf("%s missing links/demo", f)
		}
	}
}
