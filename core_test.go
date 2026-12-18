package main

import (
	"math"
	"os"
	"strings"
	"testing"
)

func TestDemoNumbers(t *testing.T) {
	r := analyze(demoInput())
	if r.Diff != -2.5 {
		t.Fatalf("diff = %v, want -2.5", r.Diff)
	}
	if math.Abs(r.WinRate-58.333) > 0.01 || math.Abs(r.Expected-41.45) > 0.1 {
		t.Fatalf("winrate/expected = %v/%v", r.WinRate, r.Expected)
	}
	if r.Winner != "White" || r.Recommendation != "close_game" {
		t.Fatalf("winner/rec = %s/%s", r.Winner, r.Recommendation)
	}
}
func TestBoardFallbackAndClamp(t *testing.T) {
	in := demoInput()
	in.BoardSize = 15
	in.Wins = 99
	r := analyze(in)
	if r.Rows[3].V != "361" || r.WinRate != 100 {
		t.Fatalf("rows/winrate = %v/%v", r.Rows[3].V, r.WinRate)
	}
}
func TestGraficoDeterministic(t *testing.T) {
	if graficoSVG() != graficoSVG() || !strings.Contains(graficoSVG(), "#22d3ee") {
		t.Fatal("grafico not deterministic or missing palette")
	}
}
func TestReadmesLink(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, other := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif"} {
			if !strings.Contains(string(b), other) {
				t.Fatalf("%s missing %s", f, other)
			}
		}
	}
}
