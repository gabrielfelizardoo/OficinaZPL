package main

import (
	"strings"
	"testing"

	"github.com/gabrielfelizardoo/oficinazpl/internal/designer"
)

// Elemento que passa da borda da etiqueta gera um aviso (a etiqueta sai mesmo assim), e a caixa
// que volta para a tela fica dentro da etiqueta. Elemento que cabe não gera aviso.
func TestRenderDesignWarnsElementPastEdge(t *testing.T) {
	a := &App{sem: make(chan struct{}, 4)}
	d := designer.Design{WidthMM: 50, HeightMM: 30, Elements: []designer.Element{
		{ID: "ok", Type: "texto", X: 2, Y: 2, FontMM: 3, Text: "Caneca"},
		{ID: "longo", Type: "texto", X: 30, Y: 20, FontMM: 6, Text: "Texto muito comprido para caber"},
	}}
	p, err := a.RenderDesign(d, designer.Values{})
	if err != nil {
		t.Fatal(err)
	}
	var warns []designer.Problem
	for _, pr := range p.Problems {
		if pr.Warning {
			warns = append(warns, pr)
		}
	}
	if len(warns) != 1 || warns[0].ElementID != "longo" || !strings.Contains(warns[0].Message, "passa") || !strings.Contains(warns[0].Message, "borda direita") {
		t.Fatalf("aviso de borda: quero 1 no elemento longo, veio %+v", warns)
	}
	// a caixa é a área real do desenho, mesmo a parte que passa da etiqueta
	for _, b := range p.Boxes {
		if b.ID == "longo" && b.X+b.W <= d.WidthMM {
			t.Fatalf("a caixa devolvida para a tela deveria mostrar o desenho todo, inclusive o que passa da borda: %+v", b)
		}
	}
}

// Texto de várias linhas que cabe na etiqueta não ganha aviso de borda por causa do quadro maior.
func TestRenderDesignWrappedTextNoFalseWarning(t *testing.T) {
	a := &App{sem: make(chan struct{}, 2)}
	d := designer.Design{WidthMM: 50, HeightMM: 40, Elements: []designer.Element{
		{ID: "t", Type: "texto", X: 2, Y: 2, FontMM: 4, Text: "Primeira linha bem comprida que quebra na borda\nsegunda"}}}
	out, err := a.RenderDesign(d, designer.Values{})
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range out.Problems {
		if strings.Contains(p.Message, "direita") {
			t.Fatalf("aviso falso: %+v", p)
		}
	}
}
