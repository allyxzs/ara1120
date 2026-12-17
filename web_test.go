package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestHealthDemoAnalyze(t *testing.T) {
	srv := httptest.NewServer(Handler())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	var health map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&health)
	resp.Body.Close()
	if health["ok"] != true || health["agente"] != "ara1120" || health["porta"] != float64(11200) {
		t.Fatalf("health %v", health)
	}
	resp, _ = http.Get(srv.URL + "/api/demo")
	var demo Analysis
	_ = json.NewDecoder(resp.Body).Decode(&demo)
	resp.Body.Close()
	if demo.Summary.Days != 14 {
		t.Fatalf("demo days %d", demo.Summary.Days)
	}
	resp, _ = http.Post(srv.URL+"/api/analyze", "application/json",
		strings.NewReader(`{"checkins":[{"date":"2026-12-17","anxiety":5,"sleepHours":7}]}`))
	if resp.StatusCode != 200 {
		t.Fatalf("analyze status %d", resp.StatusCode)
	}
	resp.Body.Close()
	resp, _ = http.Post(srv.URL+"/api/analyze", "application/json", strings.NewReader("{nope"))
	if resp.StatusCode != 400 {
		t.Fatalf("bad json status %d, want 400", resp.StatusCode)
	}
	resp.Body.Close()
	resp, _ = http.Get(srv.URL + "/nope")
	if resp.StatusCode != 404 {
		t.Fatalf("404 expected, got %d", resp.StatusCode)
	}
	resp.Body.Close()
}

func TestI18nDictionariesSameKeys(t *testing.T) {
	var dicts map[string]map[string]string
	if err := json.Unmarshal([]byte(dicionariosJSON), &dicts); err != nil {
		t.Fatal(err)
	}
	if len(dicts) != 3 {
		t.Fatalf("languages %d", len(dicts))
	}
	for lang, d := range dicts {
		if len(d) != len(dicts["en"]) {
			t.Fatalf("%s has %d keys, en has %d", lang, len(d), len(dicts["en"]))
		}
		for k, v := range d {
			if strings.TrimSpace(v) == "" {
				t.Fatalf("%s.%s empty", lang, k)
			}
			if _, ok := dicts["en"][k]; !ok {
				t.Fatalf("%s.%s missing in en", lang, k)
			}
		}
	}
	if !strings.Contains(dicts["en"]["crisis"], "emergency") ||
		!strings.Contains(dicts["pt"]["crisis"], "emergência") ||
		!strings.Contains(dicts["es"]["crisis"], "emergencia") {
		t.Fatal("crisis notice missing in a language")
	}
}

func TestPageSelectorDefaultNoCDN(t *testing.T) {
	html := PaginaHTML()
	for _, lang := range []string{"en", "pt", "es"} {
		if !strings.Contains(html, `data-lang="`+lang+`"`) {
			t.Fatalf("selector missing %s", lang)
		}
	}
	if !strings.Contains(html, `localStorage.getItem("ara1120-lang") || "en"`) {
		t.Fatal("EN default / localStorage missing")
	}
	if !strings.Contains(html, `localStorage.setItem("ara1120-lang"`) {
		t.Fatal("preference save missing")
	}
	if !strings.Contains(html, `<html lang="en">`) {
		t.Fatal("html lang en missing")
	}
	if strings.Contains(html, "https://") || strings.Contains(html, "http://") {
		t.Fatal("external resource/CDN in page")
	}
	// embedded i18n JSON in the served HTML parses with 3 languages
	m := regexp.MustCompile(`(?s)<script id="i18n-data" type="application/json">(.*?)</script>`).FindStringSubmatch(html)
	if m == nil {
		t.Fatal("i18n JSON not embedded")
	}
	var embedded map[string]map[string]string
	if err := json.Unmarshal([]byte(m[1]), &embedded); err != nil || len(embedded) != 3 {
		t.Fatalf("embedded i18n: %v %d langs", err, len(embedded))
	}
	_ = io.Discard
}

func TestReadmesLinkEachOther(t *testing.T) {
	files := []string{"README.md", "README.pt-BR.md", "README.es.md"}
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		text := string(data)
		head := text
		if len(head) > 1200 {
			head = head[:1200]
		}
		for _, other := range files {
			if other != f && !strings.Contains(head, other) {
				t.Fatalf("%s must link %s at the top", f, other)
			}
		}
		if !strings.Contains(text, "assets/demo.gif") || !strings.Contains(text, "127.0.0.1:11200") {
			t.Fatalf("%s missing demo.gif or port", f)
		}
	}
}
