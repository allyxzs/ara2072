
package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara2072"`) ||
		!strings.Contains(rec.Body.String(), "20720") {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
}

func TestNotebookPostSingle(t *testing.T) {
	body := strings.NewReader(`{"grip_n":26,"feedback_ms":120,"success_rate":0.79,"fatigue":4,"lang":"pt"}`)
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/notebook", body))
	if rec.Code != http.StatusOK {
		t.Fatalf("code %d", rec.Code)
	}
	var r Resultado
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if r.Score <= 0 || !strings.Contains(strings.Join(r.Limits, " "), "não é dispositivo médico") {
		t.Fatalf("%+v", r)
	}
}

func TestDemoEndpoint(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo?lang=es", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "sesiones") {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
}
