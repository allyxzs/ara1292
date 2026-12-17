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
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara1292"`) ||
		!strings.Contains(rec.Body.String(), `"porta":12920`) {
		t.Fatal(rec.Body.String())
	}
}

func TestDemoAndPanel(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Padaria Horizonte") ||
		!strings.Contains(rec.Body.String(), `"score"`) {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	body := `{"business":"Loja X","period":"2026-12","elapsed":0.5,"metrics":[{"key":"reach","value":500,"goal":1000,"previous":400},{"key":"visits","value":100,"goal":200,"previous":80}]}`
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/panel", strings.NewReader(body)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"attainment_pct":50`) {
		t.Fatal(rec.Body.String())
	}
	for _, bad := range []string{"{bad", `{"business":"X","period":"2026-12","elapsed":2,"metrics":[{"key":"reach","value":1,"goal":2}]}`} {
		rec = httptest.NewRecorder()
		handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/panel", strings.NewReader(bad)))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("bad panel should 400: %s", bad)
		}
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/panel", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatal("GET panel should 405")
	}
}

func i18nKeys(t *testing.T, lang string) map[string]bool {
	t.Helper()
	re := regexp.MustCompile(`(?s)\b` + lang + `:\{(.*?)\}`)
	m := re.FindStringSubmatch(pageHTML)
	if m == nil {
		t.Fatalf("dictionary %s not found", lang)
	}
	keys := map[string]bool{}
	for _, km := range regexp.MustCompile(`(\w+):"`).FindAllStringSubmatch(m[1], -1) {
		keys[km[1]] = true
	}
	return keys
}

func TestTrilingualPage(t *testing.T) {
	for _, want := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`,
		"localStorage", "ara1292-lang", "document.documentElement.lang",
		"Local Marketing Panel", "Painel de Marketing Local", "Panel de Marketing Local"} {
		if !strings.Contains(pageHTML, want) {
			t.Fatalf("page missing %q", want)
		}
	}
	en, pt, es := i18nKeys(t, "en"), i18nKeys(t, "pt"), i18nKeys(t, "es")
	if len(en) < 25 {
		t.Fatalf("too few i18n keys: %d", len(en))
	}
	for k := range en {
		if !pt[k] || !es[k] {
			t.Fatalf("key %q missing in pt/es", k)
		}
	}
	if len(pt) != len(en) || len(es) != len(en) {
		t.Fatalf("key counts en=%d pt=%d es=%d", len(en), len(pt), len(es))
	}
}

func TestTrilingualReadmes(t *testing.T) {
	files := []string{"README.md", "README.pt-BR.md", "README.es.md"}
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for _, link := range files {
			if !strings.Contains(string(raw), "("+link+")") {
				t.Fatalf("%s does not link %s", f, link)
			}
		}
		if !strings.Contains(string(raw), "assets/demo.gif") {
			t.Fatalf("%s missing demo.gif", f)
		}
	}
}
