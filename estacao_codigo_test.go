package main

import (
	"testing"

	"github.com/gabrielfelizardoo/oficinazpl/internal/designer"
	"github.com/gabrielfelizardoo/oficinazpl/internal/library"
)

// Leitor de código de barras: o código lido acha a etiqueta mesmo com as diferenças que o
// próprio EAN/UPC e o leitor trazem (verificador, 0 da frente, prefixo AIM, controles do Code 128).
func TestStationFindReadsCodesLikeThePrinter(t *testing.T) {
	a := &App{lib: library.Open(t.TempDir())}
	add := func(name, raw string) {
		t.Helper()
		if _, err := a.lib.Add(name, nil, raw, 100, 150, 1, 100); err != nil {
			t.Fatal(err)
		}
	}
	// EAN-13 salvo com 12 números (o verificador é calculado pela impressora)
	add("Caneca", "^XA^FO20,20^BY2^BEN,60,Y,N^FD400638133393^FS^XZ")
	add("Pacote", "^XA^FO20,20^BCN,60,Y,N,N^FDABC123^FS^XZ")
	add("Etiqueta 128", "^XA^FO20,20^BCN,60,Y,N,N^FDAB>8CD^FS^XZ") // >8 é FNC1, não aparece no código lido

	ok := map[string]string{
		"400638133393":    "Caneca",       // mesmo número, sem verificador
		"4006381333931":   "Caneca",       // com o verificador que a impressora desenhou
		"]E0400638133393": "Caneca",       // prefixo AIM que alguns leitores mandam
		"abc123":          "Pacote",       // sem diferença de maiúsculas
		"ABCD":            "Etiqueta 128", // código lido sem o controle FNC1
		"caneca":          "Caneca",       // pelo nome, se o código não bate
	}
	for read, want := range ok {
		li, err := a.StationFind(read)
		if err != nil || li.Name != want {
			t.Errorf("lido %q: quero %q, veio %q (%v)", read, want, li.Name, err)
		}
	}
	// verificador errado não é coincidência: nada deve casar
	if li, err := a.StationFind("4006381333932"); err == nil {
		t.Errorf("verificador errado casou com %q", li.Name)
	}
}

// Coincidência exata tem prioridade sobre a que ignora maiúsculas.
func TestStationFindExactBeforeNormalized(t *testing.T) {
	a := &App{lib: library.Open(t.TempDir())}
	if _, err := a.lib.Add("Minuscula", nil, "^XA^FO20,20^BCN,60,Y,N,N^FDab^FS^XZ", 100, 150, 1, 100); err != nil {
		t.Fatal(err)
	}
	if _, err := a.lib.Add("Maiuscula", nil, "^XA^FO20,20^BCN,60,Y,N,N^FDAB^FS^XZ", 100, 150, 1, 100); err != nil {
		t.Fatal(err)
	}
	li, err := a.StationFind("AB")
	if err != nil || li.Name != "Maiuscula" {
		t.Fatalf("o código exato deveria ganhar: %q (%v)", li.Name, err)
	}
}

// Conta do verificador com exemplos conhecidos (EAN-8 e UPC-A) e as formas que ele gera.
func TestEANFormsWithCheckDigit(t *testing.T) {
	if got := eanForms("9638507"); len(got) != 1 || got[0] != "96385074" {
		t.Fatalf("EAN-8 sem verificador: %v", got)
	}
	got := eanForms("03600029145") // UPC-A sem verificador
	if len(got) != 2 || got[0] != "036000291452" || got[1] != "0036000291452" {
		t.Fatalf("UPC-A sem verificador: %v", got)
	}
	if !validEAN("4006381333931") || validEAN("4006381333932") {
		t.Fatal("verificador do EAN-13 está errado")
	}
}

// UPC-A feito no Criador vira EAN-13 com 0 na frente; o leitor manda os 12 números.
func TestStationFindUPCAFromDesigner(t *testing.T) {
	a := &App{lib: library.Open(t.TempDir())}
	d := designer.Design{WidthMM: 60, HeightMM: 40, Elements: []designer.Element{
		{ID: "c", Type: "codigo", Symbology: "upca", Text: "036000291452", X: 2, Y: 2, HeightMM: 10, Module: 2}}}
	if _, err := a.lib.AddDesign("Importado", nil, d); err != nil {
		t.Fatal(err)
	}
	for _, c := range []string{"036000291452", "0036000291452"} {
		if it, err := a.StationFind(c); err != nil || it.Name != "Importado" {
			t.Errorf("%s: %v %v", c, it.Name, err)
		}
	}
	if _, err := a.StationFind("036000291453"); err == nil {
		t.Error("verificador errado não pode casar")
	}
}
