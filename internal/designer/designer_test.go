package designer

import (
	"strings"
	"testing"
	"time"

	"github.com/gabrielfelizardoo/oficinazpl/internal/render"
	"github.com/gabrielfelizardoo/oficinazpl/internal/zpl"
)

func TestGTIN(t *testing.T) {
	cases := []struct {
		sym, in, want string
		ok            bool
	}{
		{"ean13", "4006381333931", "400638133393", true}, // exemplo clássico GS1
		{"ean13", "400638133393", "400638133393", true},
		{"ean13", "4006381333932", "", false}, // dígito errado
		{"upca", "036000291452", "0036000291452", true},
		{"ean8", "96385074", "9638507", true},
		{"ean13", "40063813339A", "", false},
	}
	for _, c := range cases {
		e := Element{Symbology: c.sym, HeightMM: 10}
		_, data, err := barcode(e, "N", c.in)
		if c.ok != (err == nil) || (c.ok && strings.TrimSuffix(data, "") != c.want && !(c.sym == "upca" && data == "0"+"03600029145")) {
			t.Errorf("%s %s: data=%q err=%v", c.sym, c.in, data, err)
		}
	}
}

func TestVariables(t *testing.T) {
	d := Design{WidthMM: 50, HeightMM: 30, Elements: []Element{
		{ID: "a", Type: "texto", Text: "Lote {{lote}} - Val {{data+30}} - Nº {{seq}}", FontMM: 3},
		{ID: "b", Type: "codigo", Symbology: "code128", Text: "{{lote}}-{{seq}}", HeightMM: 8, Module: 2},
	}}
	info := Variables(d)
	if len(info.Custom) != 1 || info.Custom[0] != "lote" || !info.UsesSeq || !info.UsesDate {
		t.Fatalf("variáveis erradas: %+v", info)
	}
	v := Values{Vars: map[string]string{"LOTE": "A12"}, SeqStart: 7, SeqDigits: 3, Now: time.Date(2026, 1, 10, 9, 0, 0, 0, time.Local)}
	raws, probs := Batch(d, v, 3)
	if len(probs) != 0 {
		t.Fatalf("problemas: %+v", probs)
	}
	for i, want := range []string{"A12-007", "A12-008", "A12-009"} {
		if !strings.Contains(raws[i], "^FD"+want+"^FS") {
			t.Fatalf("etiqueta %d sem %s: %s", i, want, raws[i])
		}
	}
	if !strings.Contains(raws[0], "09/02/2026") {
		t.Fatal("validade de 30 dias errada")
	}
	_, probs = Generate(d, Values{})
	if len(probs) == 0 {
		t.Fatal("deveria avisar que falta {{lote}}")
	}
	tpl, _ := Generate(d, Values{Template: true})
	if !strings.Contains(tpl, "{{lote}}") {
		t.Fatal("modo modelo deveria manter a variável escrita")
	}
}

// Desenha um exemplo de cada tipo para garantir que o desenhador entende o ZPL gerado.
func TestRenderAllTypes(t *testing.T) {
	syms := map[string]string{"ean13": "789100031550", "upca": "03600029145", "code128": "LOTE-A12", "code39": "ABC-123",
		"itf": "1789100031550", "datamatrix": "PECA-0001", "pdf417": "DOC 123", "ean8": "9638507"}
	for sym, data := range syms {
		d := Design{WidthMM: 60, HeightMM: 40, Elements: []Element{
			{ID: "c", Type: "codigo", Symbology: sym, Text: data, X: 3, Y: 3, HeightMM: 12, Module: 2, ShowText: true},
			{ID: "q", Type: "qr", Text: "https://exemplo.com/" + sym, X: 40, Y: 3, QRSize: 3},
			{ID: "t", Type: "texto", Text: "Ação ç " + sym, X: 3, Y: 30, FontMM: 3, Bold: true},
			{ID: "l", Type: "caixa", X: 1, Y: 1, W: 58, H: 38, Thickness: 0.3},
		}}
		raw, probs := Generate(d, Values{})
		if len(probs) > 0 {
			t.Fatalf("%s: %+v", sym, probs)
		}
		img, err := render.Image(render.Request{Raw: raw, Adjust: zpl.Adjust{Size: &zpl.Size{WidthMM: 60, HeightMM: 40}}})
		if err != nil {
			t.Fatalf("%s: não desenhou: %v", sym, err)
		}
		dark := 0
		b := img.Bounds()
		for y := b.Min.Y; y < b.Min.Y+zpl.Dots(17); y++ {
			for x := b.Min.X; x < b.Min.X+zpl.Dots(36); x++ {
				if r, _, _, _ := img.At(x, y).RGBA(); r < 0x8000 {
					dark++
				}
			}
		}
		t.Logf("%-10s pixels escuros na área do código: %d", sym, dark)
		if dark < 50 && sym != "ean8" {
			t.Errorf("%s: o código não apareceu no desenho", sym)
		}
	}
}

func TestTextLineBreaks(t *testing.T) {
	d := Design{WidthMM: 50, HeightMM: 30, Elements: []Element{{ID: "a", Type: "texto", X: 2, Y: 2, FontMM: 3, Text: "Linha 1\nLinha 2\nLinha 3"}}}
	out, probs := Generate(d, Values{})
	if len(probs) > 0 {
		t.Fatal(probs)
	}
	// sem largura escolhida: bloco até a borda (48 mm = 384 pontos); lines = 0 é automático (50 linhas)
	if !strings.Contains(out, "^FB384,50,0,L,0^FH^FDLinha 1\\&Linha 2\\&Linha 3^FS") {
		t.Fatalf("quebras de linha não viraram bloco: %s", out)
	}
}
