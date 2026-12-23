package main

import (
	"testing"

	"github.com/gabrielfelizardoo/oficinazpl/internal/zpl"
)

// Rolo de 2 colunas: a largura de uma etiqueta sai do pitch (LabelWidthMM), não de um chute
// de 2,5 mm a menos que a metade do rolo.
func TestUnitSizeUsesLabelWidthOfColumns(t *testing.T) {
	size := &zpl.Size{WidthMM: 100, HeightMM: 150, Columns: 2, PitchMM: 50}
	w, h := unitSize(zpl.Label{}, zpl.Columns{}, size, true)
	if want := size.LabelWidthMM(); w != want {
		t.Fatalf("largura da etiqueta: quero %v (LabelWidthMM), veio %v", want, w)
	}
	if h != 150 {
		t.Fatalf("altura: quero 150, veio %v", h)
	}
}
