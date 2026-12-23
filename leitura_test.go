package main

import (
	"strings"
	"testing"

	"github.com/gabrielfelizardoo/oficinazpl/internal/designer"
)

func TestAvisosDeLeitura(t *testing.T) {
	cod := func(sym, text string, x float64, mod int) designer.Element {
		return designer.Element{ID: "c", Type: "codigo", X: x, Y: 5, Symbology: sym, Text: text, HeightMM: 10, Module: mod, ShowText: true}
	}
	txt := func(x, y float64) designer.Element {
		return designer.Element{ID: "t", Type: "texto", X: x, Y: y, FontMM: 3, Text: "Nome"}
	}
	moldura := designer.Element{ID: "m", Type: "caixa", X: 1, Y: 1, W: 58, H: 38, Thickness: 0.3}
	qr := func(size int) designer.Element {
		return designer.Element{ID: "q", Type: "qr", X: 10, Y: 10, Text: "https://loja.com.br", QRSize: size}
	}
	for nome, c := range map[string]struct {
		els  []designer.Element
		quer string // "" = nenhum aviso
	}{
		"bem colocado":        {[]designer.Element{cod("code128", "123456", 6, 2), txt(6, 25)}, ""},
		"moldura em volta":    {[]designer.Element{cod("ean13", "789100031550", 8, 2), moldura}, ""},
		"texto em cima":       {[]designer.Element{cod("code128", "123456", 6, 2), txt(10, 8)}, "Texto 2 está em cima do código"},
		"texto colado":        {[]designer.Element{cod("code128", "1", 25, 2), txt(17.2, 8)}, "falta espaço em branco entre ele e Texto 2"},
		"perto da borda":      {[]designer.Element{cod("code128", "123456", 0.4, 2)}, "está muito perto da borda"},
		"barra fina":          {[]designer.Element{cod("code128", "123456", 6, 1)}, "barra muito fina"},
		"EAN-13 como nasce":   {[]designer.Element{cod("ean13", "789100031550", 4, 2)}, ""},
		"QR pequeno":          {[]designer.Element{qr(2)}, "QR code pequeno"},
		"QR do tamanho comum": {[]designer.Element{qr(3)}, ""},
	} {
		a := &App{sem: make(chan struct{}, 2)}
		p, err := a.RenderDesign(designer.Design{WidthMM: 60, HeightMM: 40, Elements: c.els}, designer.Values{})
		if err != nil {
			t.Fatal(nome, err)
		}
		var msgs []string
		for _, x := range p.Problems {
			if !x.Warning {
				t.Errorf("%s: aviso de leitura não pode impedir a impressão: %s", nome, x.Message)
			}
			msgs = append(msgs, x.Message)
		}
		junto := strings.Join(msgs, " | ")
		if (c.quer == "" && junto != "") || (c.quer != "" && (len(msgs) != 1 || !strings.Contains(junto, c.quer))) {
			t.Errorf("%s: quero %q, veio %q", nome, c.quer, junto)
		}
	}
}
