package main

import (
	"image"
	"strings"
	"testing"

	"github.com/gabrielfelizardoo/oficinazpl/internal/library"
	"github.com/gabrielfelizardoo/oficinazpl/internal/render"
	"github.com/gabrielfelizardoo/oficinazpl/internal/zpl"
)

// Imagem que estava só na definição de fora da etiqueta (~DG) continua saindo quando a etiqueta
// é salva sozinha: o ^XG vira o próprio gráfico (^GFA), e o desenho fica igual ponto a ponto.
// (O desenho só lê ~DG com nome de dispositivo, como R:LOGO.GRF.)
func TestInlineGraphicsDrawsTheSame(t *testing.T) {
	ctx := "~DGR:LOGO.GRF,4,1,FF81BDFF\n" // 8 x 4 pontos
	label := "^XA^FO10,10^XGR:LOGO.GRF,1,1^FS^XZ"
	size := &zpl.Size{WidthMM: 50, HeightMM: 30, Columns: 1}
	before, err := render.Image(render.Request{Raw: ctx + label, Adjust: zpl.Adjust{Size: size}})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, _, _, found := render.ContentBox(before); !found {
		t.Fatal("o desenho de referência saiu vazio: o teste não provaria nada")
	}
	after, err := render.Image(render.Request{Raw: zpl.InlineGraphics(label, ctx), Adjust: zpl.Adjust{Size: size}})
	if err != nil {
		t.Fatal(err)
	}
	samePixels(t, before, after)
}

func samePixels(t *testing.T, a, b image.Image) {
	t.Helper()
	if a.Bounds() != b.Bounds() {
		t.Fatalf("tamanhos diferentes: %v e %v", a.Bounds(), b.Bounds())
	}
	diff := 0
	for y := a.Bounds().Min.Y; y < a.Bounds().Max.Y; y++ {
		for x := a.Bounds().Min.X; x < a.Bounds().Max.X; x++ {
			ra, ga, ba, aa := a.At(x, y).RGBA()
			rb, gb, bb, ab := b.At(x, y).RGBA()
			if ra != rb || ga != gb || ba != bb || aa != ab {
				diff++
			}
		}
	}
	if diff > 0 {
		t.Fatalf("%d pontos diferentes entre o gráfico de fora e o da etiqueta", diff)
	}
}

// Troca de texto: o ^XG vira ^GFA com o total de bytes duas vezes (t,t,w) e os dados da definição;
// fator diferente de 1, ou sem definição, fica como está.
func TestInlineGraphicsText(t *testing.T) {
	ctx := "~DGR:LOGO.GRF,4,1,FF81BDFF"
	cases := map[string]string{
		"^XA^XGR:LOGO.GRF,1,1^FS^XZ":  "^XA^GFA,4,4,1,FF81BDFF^FS^XZ",
		"^XA^XGR:LOGO.GRF^FS^XZ":      "^XA^GFA,4,4,1,FF81BDFF^FS^XZ",
		"^XA^XGR:LOGO.GRF,2,2^FS^XZ":  "^XA^XGR:LOGO.GRF,2,2^FS^XZ",
		"^XA^XGR:OUTRO.GRF,1,1^FS^XZ": "^XA^XGR:OUTRO.GRF,1,1^FS^XZ",
	}
	for in, want := range cases {
		if got := zpl.InlineGraphics(in, ctx); got != want {
			t.Errorf("InlineGraphics(%q): quero %q, veio %q", in, want, got)
		}
	}
	if got := zpl.InlineGraphics("^XA^XGR:LOGO.GRF,1,1^XZ", ""); got != "^XA^XGR:LOGO.GRF,1,1^XZ" {
		t.Errorf("sem definição o ^XG fica: %s", got)
	}
}

// Ao salvar da biblioteca (Candidates), a etiqueta sai com o gráfico dentro, não com o ^XG solto.
func TestCandidatesKeepGraphicInside(t *testing.T) {
	a := &App{lib: library.Open(t.TempDir()), cands: map[string]candidate{}, sem: make(chan struct{}, 2)}
	doc := zpl.Parse("~DGR:LOGO.GRF,4,1,FF81BDFF\n^XA^FO10,10^XGR:LOGO.GRF,1,1^FS^XZ\n")
	a.files = []*fileEntry{{ID: "f1", Name: "logo.zpl", Doc: doc}}
	out, err := a.Candidates("f1", nil)
	if err != nil || len(out) != 1 {
		t.Fatalf("uma etiqueta: %v %+v", err, out)
	}
	raw := a.cands[out[0].Key].Raw
	if strings.Contains(raw, "^XG") || !strings.Contains(raw, "^GFA,4,4,1,FF81BDFF") {
		t.Fatalf("a etiqueta salva deveria levar o gráfico dentro: %q", raw)
	}
}

// A impressora aceita o nome curto do gráfico (~DGLOGO e ^XGLOGO); a prévia também tem de mostrar.
func TestPreviewShowsGraphicWithShortName(t *testing.T) {
	doc := zpl.Parse("~DGLOGO,8,2,FFFFFFFFFFFFFFFF\n^XA^PW160^LL160^FO16,16^XGLOGO,1,1^FS^XZ")
	l := doc.Labels[0]
	img, err := render.Image(render.Request{Preamble: l.Context, Raw: l.Raw, Label: l})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, w, h, ok := render.ContentBox(img); !ok || w != 2 || h != 0.5 {
		t.Fatalf("desenho: %v x %v mm (achou %v), esperava 2 x 0,5", w, h, ok)
	}
}
