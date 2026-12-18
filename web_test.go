package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara1464"`) ||
		!strings.Contains(rec.Body.String(), `"porta":14640`) {
		t.Fatal(rec.Body.String())
	}
}

func TestDemoAndPlanAPI(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"total_satellites":528`) {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	body := `{"name":"x","planes":10,"sats_per_plane":10,"altitude_km":1200,"inclination_deg":87,"min_elevation_deg":10}`
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/plan", strings.NewReader(body)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"total_satellites":100`) {
		t.Fatal(rec.Body.String())
	}
	for _, bad := range []string{"{bad", `{"planes":0,"sats_per_plane":1,"altitude_km":550}`} {
		rec = httptest.NewRecorder()
		handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/plan", strings.NewReader(bad)))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("bad body %q -> %d", bad, rec.Code)
		}
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/plan", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatal("GET /api/plan must be 405")
	}
}

var i18nKeyRe = regexp.MustCompile(`"([a-z_]+)":`)

func dictKeys(t *testing.T, marker, end string) map[string]bool {
	t.Helper()
	start := strings.Index(pageHTML, marker)
	if start < 0 {
		t.Fatalf("dictionary %s not found", marker)
	}
	rest := pageHTML[start:]
	stop := strings.Index(rest, end)
	if stop < 0 {
		t.Fatalf("end of dictionary %s not found", marker)
	}
	keys := map[string]bool{}
	for _, m := range i18nKeyRe.FindAllStringSubmatch(rest[:stop], -1) {
		keys[m[1]] = true
	}
	return keys
}

func TestTrilingualPage(t *testing.T) {
	for _, want := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`,
		"localStorage", "ara1464-lang", "#e879f9", "/api/plan"} {
		if !strings.Contains(pageHTML, want) {
			t.Fatalf("page missing %q", want)
		}
	}
	en := dictKeys(t, "\nen: {", "\n},\npt:")
	pt := dictKeys(t, "\npt: {", "\n},\nes:")
	es := dictKeys(t, "\nes: {", "\n}\n};")
	if len(en) < 30 {
		t.Fatalf("only %d i18n keys", len(en))
	}
	for k := range en {
		if !pt[k] || !es[k] {
			t.Fatalf("key %q missing in pt/es", k)
		}
	}
	if len(pt) != len(en) || len(es) != len(en) {
		t.Fatalf("key counts en=%d pt=%d es=%d", len(en), len(pt), len(es))
	}
	// Every note code and grade the core can emit is translated in the page.
	for _, code := range []string{"note_educational", "note_bright_trails", "note_many_trails",
		"note_long_visibility", "note_sparse_coverage", "note_continuous_coverage",
		"note_polar_gap", "note_debris_mitigation", "low", "moderate", "high", "severe"} {
		if !en[code] {
			t.Fatalf("page dictionary missing %q", code)
		}
		if cliText["en"][code] == "" || cliText["pt"][code] == "" || cliText["es"][code] == "" {
			t.Fatalf("CLI dictionary missing %q", code)
		}
	}
}

func TestReadmesTrilingual(t *testing.T) {
	files := map[string][]string{
		"README.md":       {"README.pt-BR.md", "README.es.md", "assets/demo.gif", "127.0.0.1:14640"},
		"README.pt-BR.md": {"README.md", "README.es.md", "assets/demo.gif", "127.0.0.1:14640"},
		"README.es.md":    {"README.md", "README.pt-BR.md", "assets/demo.gif", "127.0.0.1:14640"},
	}
	for name, wants := range files {
		raw, err := os.ReadFile(name)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		for _, w := range wants {
			if !strings.Contains(string(raw), w) {
				t.Fatalf("%s missing %q", name, w)
			}
		}
	}
}
