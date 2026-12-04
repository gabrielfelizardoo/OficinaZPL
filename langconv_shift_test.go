package main

import (
	"fmt"
	"testing"

	"github.com/gabrielfelizardoo/oficinazpl/internal/zpl"
)

// O ajuste de posição do painel (^LS/^LT) precisa mover o desenho mandado como imagem.
func TestLabelMonoAppliesPositionAdjust(t *testing.T) {
	first := func(raw string) (int, int) {
		doc := zpl.Parse(raw)
		m, err := labelMono(doc.Preamble, doc.Labels[0])
		if err != nil {
			t.Fatal(err)
		}
		for y := 0; y < m.H; y++ {
			for x := 0; x < m.W; x++ {
				if m.At(x, y) {
					return x, y
				}
			}
		}
		return -1, -1
	}
	base := "^XA^PW320^LL200%s^FO40,40^GB40,40,40^FS^XZ"
	x0, y0 := first(fmt.Sprintf(base, ""))
	x1, y1 := first(fmt.Sprintf(base, "^LT-16^LS-24"))
	if x1-x0 != 24 || y1-y0 != -16 {
		t.Fatalf("deslocamento errado: de (%d,%d) para (%d,%d)", x0, y0, x1, y1)
	}
}
