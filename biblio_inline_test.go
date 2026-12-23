package main

import (
	"strings"
	"testing"

	"github.com/gabrielfelizardoo/oficinazpl/internal/library"
	"github.com/gabrielfelizardoo/oficinazpl/internal/render"
	"github.com/gabrielfelizardoo/oficinazpl/internal/zpl"
)

// Salva a etiqueta pela Biblioteca (Candidates) e devolve o que foi guardado, com o tamanho dela.
func candidatesOf(t *testing.T, text string) (*App, []Candidate) {
	t.Helper()
	a := &App{lib: library.Open(t.TempDir()), cands: map[string]candidate{}, sem: make(chan struct{}, 2)}
	a.files = []*fileEntry{{ID: "f1", Name: "x.zpl", Doc: zpl.Parse(text)}}
	out, err := a.Candidates("f1", nil)
	if err != nil {
		t.Fatal(err)
	}
	return a, out
}

// samePicture confere que a etiqueta original (com o contexto dela) e a guardada desenham igual.
func samePicture(t *testing.T, a *App, c Candidate, orig zpl.Label) {
	t.Helper()
	size := itemSize(a.cands[c.Key].WidthMM, a.cands[c.Key].HeightMM)
	before, err := render.Image(render.Request{Preamble: orig.Context, Raw: orig.Raw, Adjust: zpl.Adjust{Size: size}})
	if err != nil {
		t.Fatal(err)
	}
	after, err := render.Image(render.Request{Raw: a.cands[c.Key].Raw, Adjust: zpl.Adjust{Size: size}})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, _, _, found := render.ContentBox(before); !found {
		t.Fatal("o desenho de referência saiu vazio: o teste não provaria nada")
	}
	samePixels(t, before, after)
}

// Modelo com texto e código de barras, ^FH na etiqueta, e campos sem dado (sem ^FD no modelo: saem).
// Guardada sozinha, desenha igual à original, ponto a ponto.
func TestSavedModelDrawsTheSame(t *testing.T) {
	text := "^XA^DFR:MODELO.ZPL^FS^FO10,10^A0N,30,30^FN1^FS^FO10,60^BCN,60,N,N,N^FN2^FS" +
		"^FO10,150^A0N,20,20^FN3^FS^FO10,200^A0N,20,20^FDfixo^FS^XZ\n" +
		"^XA^PW400^LL240^XFR:MODELO.ZPL^FS^FN1^FH\\^FDABC^FS^FN2^FDX123^FS^XZ\n" +
		"^XA^PW400^LL240^XFR:MODELO.ZPL^FS^FN1^FDDEF^FS^FN2^FDY9^FS^XZ\n"
	a, out := candidatesOf(t, text)
	doc := zpl.Parse(text)
	if len(doc.Labels) != 2 || len(out) != 2 {
		t.Fatalf("quero 2 etiquetas e 2 diferentes, veio %d e %d", len(doc.Labels), len(out))
	}
	for _, c := range out {
		if c.Warning != "" {
			t.Fatalf("modelo gravado no arquivo não deveria avisar: %q", c.Warning)
		}
		if strings.Contains(a.cands[c.Key].Raw, "^XF") || strings.Contains(a.cands[c.Key].Raw, "^FN") {
			t.Fatalf("a etiqueta guardada ainda tem modelo ou ^FN: %s", a.cands[c.Key].Raw)
		}
	}
	samePicture(t, a, out[0], doc.Labels[0])
	samePicture(t, a, out[1], doc.Labels[1])
}

// Imagem ampliada (2x e 3x2): guardada como o próprio desenho, igual ponto a ponto.
func TestSavedMagnifiedImageDrawsTheSame(t *testing.T) {
	for _, cmd := range []string{"^XGR:LOGO.GRF,2,2", "^XGR:LOGO.GRF,3,2"} {
		text := "~DGR:LOGO.GRF,4,1,FF81BDFF\n^XA^PW400^LL240^FO10,10" + cmd + "^FS^XZ\n"
		a, out := candidatesOf(t, text)
		if len(out) != 1 {
			t.Fatalf("%s: quero 1 etiqueta, veio %d", cmd, len(out))
		}
		if c := out[0]; c.Warning != "" || strings.Contains(a.cands[c.Key].Raw, "^XG") {
			t.Fatalf("%s: a imagem deveria ir dentro da etiqueta: %+v %s", cmd, c, a.cands[c.Key].Raw)
		}
		samePicture(t, a, out[0], zpl.Parse(text).Labels[0])
	}
}

// Imagem redefinida entre duas etiquetas: cada uma guarda a própria imagem.
func TestSavedImageRedefinedBetweenLabels(t *testing.T) {
	text := "~DGR:LOGO.GRF,4,1,FF81BDFF\n^XA^PW400^LL240^FO10,10^XGR:LOGO.GRF,2,2^FS^XZ\n" +
		"~DGR:LOGO.GRF,4,1,00FF00FF\n^XA^PW400^LL240^FO10,10^XGR:LOGO.GRF,2,2^FS^XZ\n"
	a, out := candidatesOf(t, text)
	if len(out) != 2 {
		t.Fatalf("imagens diferentes deveriam dar 2 etiquetas, veio %d", len(out))
	}
	doc := zpl.Parse(text)
	samePicture(t, a, out[0], doc.Labels[0])
	samePicture(t, a, out[1], doc.Labels[1])
}

// Imagem ou modelo que não está no arquivo (fica gravado na impressora): salva como está, com aviso.
func TestSavedPrinterReferenceWarns(t *testing.T) {
	for _, text := range []string{
		"^XA^PW400^LL240^FO10,10^XGFORA.GRF,2,2^FS^XZ\n",
		"^XA^PW400^LL240^FO10,10^XGFORA.GRF,1,1^FS^XZ\n",
		"^XA^PW400^LL240^XFNAO.ZPL^FS^FN1^FDabc^FS^XZ\n",
	} {
		_, out := candidatesOf(t, text)
		if len(out) != 1 || out[0].Warning == "" {
			t.Fatalf("%q: quero 1 etiqueta com aviso, veio %+v", text, out)
		}
	}
}

// Arquivo comum: a etiqueta guardada é a mesma de antes (Split da etiqueta sem mudança).
func TestPlainLabelSavedAsBefore(t *testing.T) {
	text := "^XA^PW400^LL240^FO10,10^A0N,30,30^FDabc^FS^XZ\n"
	_, out := candidatesOf(t, text)
	doc := zpl.Parse(text)
	a := &App{lib: library.Open(t.TempDir()), cands: map[string]candidate{}, sem: make(chan struct{}, 2)}
	a.files = []*fileEntry{{ID: "f1", Name: "x.zpl", Doc: doc}}
	a.Candidates("f1", nil)
	want := zpl.Split(zpl.InlineGraphics(doc.Labels[0].Raw, doc.Labels[0].Context), zpl.Columns{Count: 1})[0].Raw
	if len(out) != 1 || out[0].Warning != "" || a.cands[out[0].Key].Raw != want {
		t.Fatalf("arquivo comum mudou: %+v %q (quero %q)", out, a.cands[out[0].Key].Raw, want)
	}
}

// Casos em que a ordem dos comandos decide o desenho: ^CI28 e ^LH antes do ^XF, ^CI28 só no dado,
// dois modelos com o mesmo campo, imagem com ^FT e margem em branco, e linha de 2 colunas.
func TestSavedModelKeepsOrderAndState(t *testing.T) {
	modelo := "^XA^DFR:M.ZPL^FS^FO10,10^A0N,30,30^FN1^FS^FO10,60^A0N,20,20^FDfixo^FS^XZ\n"
	outro := "^XA^DFR:N.ZPL^FS^FO10,120^A0N,40,40^FN1^FS^XZ\n"
	dois := "^XA^DFR:C.ZPL^FS^FO10,10^A0N,30,30^FN1^FS^FO410,10^A0N,30,30^FN2^FS^XZ\n"
	for nome, text := range map[string]string{
		"CI antes":      modelo + "^XA^CI28^PW400^LL240^LH40,30^XFR:M.ZPL^FS^FN1^FDMAÇÃ É^FS^XZ\n",
		"CI no dado":    modelo + "^XA^PW400^LL240^XFR:M.ZPL^FS^CI28^FN01^FDMAÇÃ É^FS^XZ\n",
		"dois modelos":  modelo + outro + "^XA^PW400^LL240^XFR:M.ZPL^FS^XFR:N.ZPL^FS^FN1^FDABC^FS^XZ\n",
		"campo sem par": modelo + "^XA^PW400^LL240^XFR:M.ZPL^FS^FN1^FDABC^FS^FN9^FDSOBRA^FS^XZ\n",
		"imagem com FT": "~DGR:L.GRF,16,2,FFFFFFFFFFFF00000000000000000000\n^XA^PW400^LL240^FT50,150^XGR:L.GRF,3,3^FS^XZ\n",
		"imagem curta":  "~DGR:L.GRF,4,1,FF81BDFF\n^XA^PW400^LL240^FO10,10^XGR:L.GRF,2,2^FS^FO10,60^A0N,30,30^FDx^FS^XZ\n",
	} {
		a, out := candidatesOf(t, text)
		if len(out) != 1 || out[0].Warning != "" {
			t.Fatalf("%s: %+v", nome, out)
		}
		t.Log(nome, a.cands[out[0].Key].Raw)
		samePicture(t, a, out[0], zpl.Parse(text).Labels[0])
	}
	// contra a etiqueta escrita à mão, sem modelo
	for nome, c := range map[string][2]string{
		"acento e margem": {"^XA^CI28^LH40,30^XFR:M.ZPL^FS^FN1^FDMAÇÃ É^FS^XZ", "^XA^CI28^LH40,30^FO10,10^A0N,30,30^FDMAÇÃ É^FS^FO10,60^A0N,20,20^FDfixo^FS^XZ"},
		"acento no dado":  {"^XA^XFR:M.ZPL^FS^CI28^FN1^FDMAÇÃ É^FS^XZ", "^XA^CI28^FO10,10^A0N,30,30^FDMAÇÃ É^FS^FO10,60^A0N,20,20^FDfixo^FS^XZ"},
		"valor padrão":    {"^XA^XFR:P.ZPL^FS^XZ", "^XA^FO10,10^A0N,30,30^FDPADRAO^FS^XZ"},
	} {
		padrao := "^XA^DFR:P.ZPL^FS^FO10,10^A0N,30,30^FN1^FDPADRAO^FS^XZ\n"
		size := zpl.Adjust{Size: itemSize(50, 30)}
		got, err := render.Image(render.Request{Preamble: modelo + padrao, Raw: c[0], Adjust: size})
		if err != nil {
			t.Fatal(nome, err)
		}
		want, err := render.Image(render.Request{Raw: c[1], Adjust: size})
		if err != nil {
			t.Fatal(nome, err)
		}
		samePixels(t, want, got)
	}
	a, out := candidatesOf(t, modelo+outro+"^XA^XFR:M.ZPL^FS^XFR:N.ZPL^FS^FN1^FDABC^FS^XZ\n")
	if n := strings.Count(a.cands[out[0].Key].Raw, "^FDABC"); n != 2 {
		t.Fatalf("o dado deveria ir para os dois modelos, foi para %d", n)
	}
	a, out = candidatesOf(t, dois+"^XA^PW800^LL240^XFR:C.ZPL^FS^FN1^FDCANECA^FS^FN2^FDCANECA^FS^XZ\n")
	if len(out) != 1 || out[0].Count != 2 || strings.Count(a.cands[out[0].Key].Raw, "^FDCANECA") != 1 {
		t.Fatalf("linha de 2 colunas com modelo deveria dar 1 etiqueta que aparece 2 vezes: %+v", out)
	}
}
