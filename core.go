package main

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
)

// ARA 1856 Pet Travel Planner — domain core (standard library only).

type Pet struct {
	Name       string  `json:"name"`
	Species    string  `json:"species"`
	WeightKg   float64 `json:"weight_kg"`
	CarrierLCm float64 `json:"carrier_l_cm"`
	CarrierWCm float64 `json:"carrier_w_cm"`
	CarrierHCm float64 `json:"carrier_h_cm"`
	Vaccinated bool    `json:"vaccinated"`
	Microchip  bool    `json:"microchip"`
}

type Input struct {
	TripHours     float64 `json:"trip_hours"`
	TempC         float64 `json:"temp_c"`
	International float64 `json:"international"`
	Items         []Pet   `json:"items"`
}

type Row struct {
	Name   string  `json:"name"`
	Value  float64 `json:"value"`
	Detail string  `json:"detail"`
}

type Result struct {
	Agent    string             `json:"agent"`
	Summary  map[string]float64 `json:"summary"`
	Order    []string           `json:"-"`
	Items    []Row              `json:"items"`
	Warnings []string           `json:"warnings"`
}

// MarshalJSON keeps summary keys in the declared metric order.
func (r Result) MarshalJSON() ([]byte, error) {
	summary := "{"
	for i, k := range r.Order {
		if i > 0 {
			summary += ","
		}
		summary += fmt.Sprintf("%q:%s", k, num(r.Summary[k]))
	}
	summary += "}"
	items, _ := json.Marshal(r.Items)
	warnings, _ := json.Marshal(r.Warnings)
	if r.Warnings == nil {
		warnings = []byte("[]")
	}
	return []byte(fmt.Sprintf(`{"agent":"ara1856","summary":%s,"items":%s,"warnings":%s}`,
		summary, items, warnings)), nil
}

func num(x float64) string {
	if x == math.Trunc(x) {
		return fmt.Sprintf("%d", int64(x))
	}
	return fmt.Sprintf("%g", x)
}

func pyfloat(x float64) string {
	if x == math.Trunc(x) {
		return fmt.Sprintf("%.1f", x)
	}
	return fmt.Sprintf("%g", x)
}

func r1(x float64) float64 { return math.Round(x*10) / 10 }

var metricOrder = []string{"pets", "cabin_ready", "total_water_ml", "breaks_needed", "avg_readiness", "documents_needed"}

const demoInputJSON = `{"trip_hours": 6.5, "temp_c": 24, "international": 1, "items": [{"name": "Milo", "species": "dog", "weight_kg": 6.2, "carrier_l_cm": 52, "carrier_w_cm": 34, "carrier_h_cm": 24, "vaccinated": true, "microchip": true}, {"name": "Luna", "species": "cat", "weight_kg": 4.1, "carrier_l_cm": 45, "carrier_w_cm": 30, "carrier_h_cm": 22, "vaccinated": true, "microchip": false}]}`

func demoInput() Input {
	var in Input
	_ = json.Unmarshal([]byte(demoInputJSON), &in)
	return in
}

func plan(in Input) Result {
	intl := in.International >= 1
	cabin, water, docs := 0.0, 0.0, 0.0
	scoreSum := 0.0
	seen := map[string]bool{}
	rows := []Row{}
	for _, p := range in.Items {
		vol := p.CarrierLCm * p.CarrierWCm * p.CarrierHCm / 1000
		space := 0.0
		if p.WeightKg > 0 {
			space = vol / p.WeightKg
		}
		if p.WeightKg <= 8 && p.CarrierLCm <= 55 && p.CarrierWCm <= 40 && p.CarrierHCm <= 23 {
			cabin++
		}
		wml := math.Round(p.WeightKg * 10 * in.TripHours)
		water += wml
		score := 100.0
		if !p.Vaccinated {
			score -= 25
			seen["not_vaccinated"] = true
		}
		if intl && !p.Microchip {
			score -= 20
			seen["microchip_missing"] = true
		}
		if space < 4 {
			score -= 15
			seen["carrier_tight"] = true
		}
		if in.TempC > 28 || in.TempC < 5 {
			score -= 10
			seen["temp_risk"] = true
		}
		if score < 0 {
			score = 0
		}
		scoreSum += score
		docs++
		if intl {
			docs += 2
		}
		rows = append(rows, Row{Name: p.Name, Value: score,
			Detail: fmt.Sprintf("%s · %s L · %s ml", p.Species, pyfloat(r1(vol)), num(wml))})
	}
	avg := 0.0
	if len(in.Items) > 0 {
		avg = math.Round(scoreSum / float64(len(in.Items)))
	}
	breaks := math.Ceil(in.TripHours/3) - 1
	if breaks < 0 {
		breaks = 0
	}
	warnings := []string{}
	for _, code := range []string{"not_vaccinated", "microchip_missing", "carrier_tight", "temp_risk"} {
		if seen[code] {
			warnings = append(warnings, code)
		}
	}
	sort.Strings([]string{}) // keep sort imported for future ordering helpers
	return Result{
		Agent: "ara1856",
		Summary: map[string]float64{
			"pets": float64(len(in.Items)), "cabin_ready": cabin,
			"total_water_ml": water, "breaks_needed": breaks,
			"avg_readiness": avg, "documents_needed": docs,
		},
		Order: metricOrder, Items: rows, Warnings: warnings,
	}
}
