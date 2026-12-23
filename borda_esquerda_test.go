package main

import (
	"strings"
	"testing"

	"github.com/gabrielfelizardoo/oficinazpl/internal/designer"
	"github.com/gabrielfelizardoo/oficinazpl/internal/render"
	"github.com/gabrielfelizardoo/oficinazpl/internal/zpl"
)

// EAN-13 encostado na borda esquerda perde o primeiro número (ele fica à esquerda das barras):
// tem de sair aviso, e a caixa devolvida tem de começar antes da etiqueta.
func TestEAN13NaBordaEsquerdaAvisa(t *testing.T) {
	a := &App{sem: make(chan struct{}, 4)}
	d := designer.Design{WidthMM: 50, HeightMM: 30, Elements: []designer.Element{
		{ID: "ean", Type: "codigo", Symbology: "ean13", X: 0, Y: 5, Text: "7890000000017", HeightMM: 12, Module: 2, ShowText: true},
	}}
	p, err := a.RenderDesign(d, designer.Values{})
	if err != nil {
		t.Fatal(err)
	}
	var achou bool
	for _, pr := range p.Problems {
		if pr.Warning && strings.Contains(pr.Message, "o primeiro número do código passa") && strings.Contains(pr.Message, "borda esquerda") {
			achou = true
		}
	}
	if !achou {
		t.Fatalf("faltou o aviso do primeiro número na borda esquerda: %+v", p.Problems)
	}
	if b := p.Boxes[0]; b.X >= 0 {
		t.Fatalf("a caixa deveria começar antes da etiqueta (x negativo): %+v", b)
	}
}

// Com o código afastado da borda não há aviso.
func TestEAN13AfastadoDaBordaNaoAvisa(t *testing.T) {
	a := &App{sem: make(chan struct{}, 4)}
	d := designer.Design{WidthMM: 50, HeightMM: 30, Elements: []designer.Element{
		{ID: "ean", Type: "codigo", Symbology: "ean13", X: 6, Y: 5, Text: "7890000000017", HeightMM: 12, Module: 2, ShowText: true},
	}}
	p, err := a.RenderDesign(d, designer.Values{})
	if err != nil {
		t.Fatal(err)
	}
	for _, pr := range p.Problems {
		if pr.Warning {
			t.Fatalf("aviso indevido: %+v", pr)
		}
	}
}

// Texto de várias linhas sem largura escolhida: a medição deslocada tem de usar a largura da
// etiqueta real, então dá a mesma caixa que o desenho dentro da etiqueta.
func TestMedicaoDeslocadaUsaLarguraDaEtiqueta(t *testing.T) {
	d := designer.Design{WidthMM: 60, HeightMM: 40, Elements: []designer.Element{
		{ID: "t", Type: "texto", X: 10, Y: 5, FontMM: 3, Text: "uma linha comprida o bastante\ncurta"},
	}}
	sample := designer.Sample(d, designer.Values{})
	// medição na própria etiqueta (sem deslocar nada)
	raw := designer.GenerateOnly(d, sample, "t")
	size := d.UnitSize()
	im, err := render.Image(render.Request{Raw: raw, Adjust: zpl.Adjust{Size: &size}})
	if err != nil {
		t.Fatal(err)
	}
	x, y, w, h, ok := render.ContentBox(im)
	if !ok {
		t.Fatal("o texto deveria aparecer")
	}
	got, _ := medeNaBorda(d, sample, d.Elements[0])
	if !got.found || got.x != x || got.y != y || got.w != w || got.h != h {
		t.Fatalf("medição deslocada diferente da real: quero %v %v %v %v, veio %+v", x, y, w, h, got)
	}
}

// EAN-13 com x de 0 a 2 mm: sempre aviso do primeiro número.
func TestEAN13PertoDaBordaEsquerdaAvisaEmTodosOsX(t *testing.T) {
	for _, x := range []float64{0, 1, 2} {
		a := &App{sem: make(chan struct{}, 4)}
		d := designer.Design{WidthMM: 50, HeightMM: 30, Elements: []designer.Element{
			{ID: "ean", Type: "codigo", Symbology: "ean13", X: x, Y: 5, Text: "7890000000017", HeightMM: 12, Module: 2, ShowText: true},
		}}
		p, err := a.RenderDesign(d, designer.Values{})
		if err != nil {
			t.Fatal(err)
		}
		var achou bool
		for _, pr := range p.Problems {
			achou = achou || (pr.Warning && strings.Contains(pr.Message, "primeiro número"))
		}
		if !achou {
			t.Fatalf("x=%v: faltou o aviso: %+v", x, p.Problems)
		}
	}
}

// Texto que passa da borda de cima avisa "de cima".
func TestTextoPassaDaBordaDeCimaAvisa(t *testing.T) {
	a := &App{sem: make(chan struct{}, 4)}
	d := designer.Design{WidthMM: 50, HeightMM: 30, Elements: []designer.Element{
		{ID: "t", Type: "texto", X: 4, Y: -3, FontMM: 6, Text: "Caneca"},
	}}
	p, err := a.RenderDesign(d, designer.Values{})
	if err != nil {
		t.Fatal(err)
	}
	for _, pr := range p.Problems {
		if pr.Warning && strings.Contains(pr.Message, "borda de cima") {
			return
		}
	}
	t.Fatalf("faltou o aviso de borda de cima: %+v", p.Problems)
}
