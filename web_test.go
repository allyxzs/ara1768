package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

func TestHealthDemoAndPost(t *testing.T) {
	srv := httptest.NewServer(handler())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	var health map[string]any
	json.NewDecoder(resp.Body).Decode(&health)
	if health["ok"] != true || health["agente"] != "ara1768" || health["porta"] != float64(17680) {
		t.Fatalf("health = %v", health)
	}
	resp, err = http.Post(srv.URL+"/api/lab", "application/json", strings.NewReader("{}"))
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("post err=%v status=%v", err, resp)
	}
	var rep Report
	json.NewDecoder(resp.Body).Decode(&rep)
	if len(rep.Metrics) != 4 {
		t.Fatalf("metrics = %v", rep.Metrics)
	}
}
func TestI18nKeysEqual(t *testing.T) {
	re := regexp.MustCompile(`(?s)const I18N = (\{.*\});\nconst FIELDS`)
	m := re.FindStringSubmatch(paginaHTML)
	if m == nil {
		t.Fatal("I18N not found")
	}
	var dicts map[string]map[string]string
	if err := json.Unmarshal([]byte(m[1]), &dicts); err != nil {
		t.Fatal(err)
	}
	if len(dicts) != 3 || len(dicts["en"]) != len(dicts["pt"]) || len(dicts["en"]) != len(dicts["es"]) {
		t.Fatalf("dict sizes en=%d pt=%d es=%d", len(dicts["en"]), len(dicts["pt"]), len(dicts["es"]))
	}
	for k := range dicts["en"] {
		if _, ok := dicts["pt"][k]; !ok {
			t.Fatalf("pt missing %s", k)
		}
		if _, ok := dicts["es"][k]; !ok {
			t.Fatalf("es missing %s", k)
		}
	}
	if !strings.Contains(paginaHTML, "localStorage") {
		t.Fatal("missing localStorage")
	}
}
