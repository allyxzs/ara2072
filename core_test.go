
package main

import (
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
)

func TestSessionScoreBoundsAndOrder(t *testing.T) {
	good := SessionScore(Session{GripN: 36, FeedbackMs: 60, SuccessRate: 0.95, Fatigue: 1})
	bad := SessionScore(Session{GripN: 8, FeedbackMs: 450, SuccessRate: 0.3, Fatigue: 9})
	if good <= bad || good > 100 || bad < 0 {
		t.Fatalf("good=%v bad=%v", good, bad)
	}
}

func TestNotebookTrendAndBest(t *testing.T) {
	r := Notebook(DemoSessions(), "en")
	joined := strings.Join(r.Lines, "\n")
	if !strings.Contains(joined, "Trend first to last: +") {
		t.Fatalf("trend missing: %s", joined)
	}
	if !strings.Contains(joined, "Best session: session 5") {
		t.Fatalf("best missing: %s", joined)
	}
	if len(r.Lines) != 7 {
		t.Fatalf("lines=%d", len(r.Lines))
	}
}

func TestLocalizedLimits(t *testing.T) {
	if !strings.Contains(strings.Join(Notebook(nil, "en").Limits, " "), "not a medical device") {
		t.Fatal("en limits")
	}
	if !strings.Contains(strings.Join(Notebook(nil, "pt").Limits, " "), "não é dispositivo médico") {
		t.Fatal("pt limits")
	}
	if !strings.Contains(strings.Join(Notebook(nil, "es").Limits, " "), "no es un dispositivo médico") {
		t.Fatal("es limits")
	}
}

func TestDemoDeterministic(t *testing.T) {
	a, b := Demo("en"), Demo("en")
	if a.Score != b.Score || strings.Join(a.Lines, "|") != strings.Join(b.Lines, "|") {
		t.Fatal("demo not deterministic")
	}
}

func TestGraficoDeterministicPalette(t *testing.T) {
	if GraficoSVG() != GraficoSVG() || !strings.Contains(GraficoSVG(), "#2dd4bf") {
		t.Fatal("grafico")
	}
}

func keysOf(seg string) []string {
	re := regexp.MustCompile(`"([A-Za-z0-9_]+)":`)
	seen := map[string]bool{}
	keys := []string{}
	for _, m := range re.FindAllStringSubmatch(seg, -1) {
		if !seen[m[1]] {
			seen[m[1]] = true
			keys = append(keys, m[1])
		}
	}
	sort.Strings(keys)
	return keys
}

func TestTrilingualPageSameKeys(t *testing.T) {
	if !strings.Contains(pagina, "localStorage") || !strings.Contains(pagina, "ara2072-lang") {
		t.Fatal("selector/localStorage missing")
	}
	en := strings.Split(strings.Split(pagina, `"en":{`)[1], `"pt":{`)[0]
	rest := strings.Split(pagina, `"pt":{`)[1]
	pt := strings.Split(rest, `"es":{`)[0]
	es := strings.Split(rest, `"es":{`)[1]
	ken, kpt, kes := keysOf(en), keysOf(pt), keysOf(es)
	if len(ken) < 10 || strings.Join(ken, ",") != strings.Join(kpt, ",") || strings.Join(ken, ",") != strings.Join(kes, ",") {
		t.Fatalf("keys en=%v pt=%v es=%v", ken, kpt, kes)
	}
}

func TestReadmesExistAndLink(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		s := string(data)
		if !strings.Contains(s, "README.pt-BR.md") || !strings.Contains(s, "README.es.md") || !strings.Contains(s, "assets/demo.gif") {
			t.Fatalf("%s links", f)
		}
	}
}
