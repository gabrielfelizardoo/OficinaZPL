package render

import (
	"image"
	"testing"

	"github.com/gabrielfelizardoo/oficinazpl/internal/zpl"
)

// Modelo ^DF/^XF: duas etiquetas com o mesmo modelo e valores diferentes têm de sair desenhadas,
// e diferentes uma da outra (dados fictícios).
func TestFormatModelDrawsEachLabel(t *testing.T) {
	text := "^XA^DFR:MODELO.ZPL^FS^FO40,40^A0N,60,60^FN1^FDpadrao^FS^XZ\n" +
		"^XA^XFR:MODELO.ZPL^FN1^FDOLA^FS^XZ\n" +
		"^XA^XFR:MODELO.ZPL^FN1^FDMUNDO^FS^XZ\n"
	doc := zpl.Parse(text)
	if len(doc.Labels) != 2 {
		t.Fatalf("esperava 2 etiquetas, veio %d", len(doc.Labels))
	}
	var imgs []image.Image
	for _, l := range doc.Labels {
		img, err := Image(Request{Preamble: l.Context, Raw: l.Raw, Label: l})
		if err != nil {
			t.Fatal(err)
		}
		if dark(img) == 0 {
			t.Fatalf("o desenho da etiqueta %d saiu em branco", l.Index+1)
		}
		imgs = append(imgs, img)
	}
	if same(imgs[0], imgs[1]) {
		t.Fatal("os dois desenhos saíram iguais, o valor do modelo não entrou")
	}
}

// dark conta os pontos escuros do desenho.
func dark(img image.Image) int {
	b := img.Bounds()
	n := 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, _ := img.At(x, y).RGBA()
			if r+g+bl < 3*0x8000 {
				n++
			}
		}
	}
	return n
}

// same diz se dois desenhos têm o mesmo tamanho e os mesmos pontos.
func same(a, b image.Image) bool {
	if a.Bounds() != b.Bounds() {
		return false
	}
	for y := a.Bounds().Min.Y; y < a.Bounds().Max.Y; y++ {
		for x := a.Bounds().Min.X; x < a.Bounds().Max.X; x++ {
			ar, ag, ab, _ := a.At(x, y).RGBA()
			br, bg, bb, _ := b.At(x, y).RGBA()
			if ar != br || ag != bg || ab != bb {
				return false
			}
		}
	}
	return true
}
