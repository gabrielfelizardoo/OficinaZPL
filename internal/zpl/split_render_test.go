package zpl_test

import (
	"image"
	"testing"

	"github.com/gabrielfelizardoo/oficinazpl/internal/render"
	"github.com/gabrielfelizardoo/oficinazpl/internal/zpl"
)

// Desenha a etiqueta original e a que passou por Split + Compose: quando as posições não
// mudam, os pixels têm que ser iguais. (Teste de pacote externo para usar render sem ciclo.)
func sameImage(t *testing.T, a, b image.Image) bool {
	t.Helper()
	if a.Bounds() != b.Bounds() {
		t.Logf("tamanhos diferentes: %v e %v", a.Bounds(), b.Bounds())
		return false
	}
	for y := a.Bounds().Min.Y; y < a.Bounds().Max.Y; y++ {
		for x := a.Bounds().Min.X; x < a.Bounds().Max.X; x++ {
			r1, g1, b1, a1 := a.At(x, y).RGBA()
			r2, g2, b2, a2 := b.At(x, y).RGBA()
			if r1 != r2 || g1 != g2 || b1 != b2 || a1 != a2 {
				t.Logf("pixel diferente em %d,%d", x, y)
				return false
			}
		}
	}
	return true
}

func TestSplitComposeRendersLikeOriginal(t *testing.T) {
	// dados fictícios: fontes e códigos de barras trocando de estado dentro da mesma etiqueta
	raw := "^XA^CF0,40^FO20,20^A0N,40,40^FDTitulo A^FS^BY2,3,60^FO20,100^BCN,60,N,N^FD12345^FS" +
		"^FO340,20^A0N,40,40^FDTitulo B^FS^FWR^FO340,100^BCN,60,N,N^FD67890^FS^XZ"
	size := zpl.Size{WidthMM: 80, HeightMM: 50, Columns: 2}
	adj := zpl.Adjust{Size: &size}

	orig, err := render.Image(render.Request{Raw: raw, Adjust: adj})
	if err != nil {
		t.Fatal(err)
	}

	// 2 colunas: separa e junta de volta no mesmo lugar
	units := zpl.Split(raw, zpl.Columns{Count: 2, Boundary: 320, Pitch: 320})
	if len(units) != 2 {
		t.Fatalf("esperava 2 unidades, veio %d", len(units))
	}
	rows := zpl.Compose([]zpl.ComposeItem{{Raws: []string{units[0].Raw, units[1].Raw}, Name: "x"}}, size, zpl.SeparatorNone)
	if len(rows) != 1 {
		t.Fatalf("esperava 1 linha, veio %d", len(rows))
	}
	back, err := render.Image(render.Request{Raw: rows[0], Adjust: adj})
	if err != nil {
		t.Fatal(err)
	}
	if !sameImage(t, orig, back) {
		t.Fatalf("2 colunas: a imagem mudou depois de Split+Compose:\n%s", rows[0])
	}

	// 1 coluna: a etiqueta inteira passa por Split e Compose
	one := zpl.Size{WidthMM: 80, HeightMM: 50, Columns: 1}
	whole := zpl.Split(raw, zpl.Columns{Count: 1})
	rows = zpl.Compose([]zpl.ComposeItem{{Raw: whole[0].Raw, Quantity: 1}}, one, zpl.SeparatorNone)
	origOne, err := render.Image(render.Request{Raw: raw, Adjust: zpl.Adjust{Size: &one}})
	if err != nil {
		t.Fatal(err)
	}
	backOne, err := render.Image(render.Request{Raw: rows[0], Adjust: zpl.Adjust{Size: &one}})
	if err != nil {
		t.Fatal(err)
	}
	if !sameImage(t, origOne, backOne) {
		t.Fatalf("1 coluna: a imagem mudou depois de Split+Compose:\n%s", rows[0])
	}
}
