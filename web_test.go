package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"
)

func TestHealthAndDemo(t *testing.T) {
	mux := newMux()
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Body.String() != `{"ok":true,"agente":"ara1856","porta":18560}` {
		t.Fatalf("health = %s", rec.Body.String())
	}
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"agent":"ara1856"`) {
		t.Fatalf("demo = %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("POST", "/api/plan", strings.NewReader(demoInputJSON)))
	if rec.Code != http.StatusOK {
		t.Fatalf("plan status = %d", rec.Code)
	}
}

func TestPageTrilingualEqualKeys(t *testing.T) {
	for _, want := range []string{"localStorage", `data-lang="en"`, `data-lang="pt"`, `data-lang="es"`} {
		if !strings.Contains(paginaHTML, want) {
			t.Fatalf("page missing %s", want)
		}
	}
	start := strings.Index(paginaHTML, "/*I18N*/") + len("/*I18N*/")
	end := strings.Index(paginaHTML, "/*ENDI18N*/")
	var dict map[string]map[string]string
	if err := json.Unmarshal([]byte(paginaHTML[start:end]), &dict); err != nil {
		t.Fatal(err)
	}
	keys := func(lang string) []string {
		out := []string{}
		for k := range dict[lang] {
			out = append(out, k)
		}
		sort.Strings(out)
		return out
	}
	if strings.Join(keys("en"), ",") != strings.Join(keys("pt"), ",") ||
		strings.Join(keys("en"), ",") != strings.Join(keys("es"), ",") {
		t.Fatal("i18n key sets differ")
	}
	if len(keys("en")) < 20 {
		t.Fatal("i18n dictionary too small")
	}
}
