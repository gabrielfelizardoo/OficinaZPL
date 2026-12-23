package designer

import (
	"image"
	"regexp"
	"strings"
	"testing"

	"github.com/gabrielfelizardoo/oficinazpl/internal/render"
	"github.com/gabrielfelizardoo/oficinazpl/internal/zpl"
)

// A8: Batch confere todas as etiquetas, não só a primeira.
func TestBatchConfereTodasAsEtiquetas(t *testing.T) {
	// 12 números valem; com {{seq}} de 1000 para cima sobra o 13º, que pede o verificador.
	d := Design{WidthMM: 60, HeightMM: 30, Elements: []Element{
		{ID: "c", Type: "codigo", Symbology: "ean13", Text: "400638133{{seq}}", X: 2, Y: 2, HeightMM: 10},
	}}
	_, probs := Batch(d, Values{SeqStart: 998, SeqDigits: 3}, 4)
	want := "etiqueta 3 (número 1000): Código de barras 1: dígito verificador errado (o certo é 5)"
	if len(probs) != 1 || probs[0].Message != want || probs[0].ElementID != "c" {
		t.Fatalf("problema da etiqueta 3 esperado %q, veio %+v", want, probs)
	}
	// só 998 e 999: nenhum problema
	if _, probs := Batch(d, Values{SeqStart: 998, SeqDigits: 3}, 2); len(probs) != 0 {
		t.Fatalf("etiquetas boas não deveriam dar problema: %+v", probs)
	}
	// se a primeira já tem problema, a mensagem sai sem prefixo (como antes)
	_, probs = Batch(d, Values{SeqStart: 1000, SeqDigits: 4}, 2)
	if len(probs) != 1 || probs[0].Message != "Código de barras 1: dígito verificador errado (o certo é 5)" {
		t.Fatalf("primeira etiqueta deveria vir sem prefixo: %+v", probs)
	}
	// sem {{seq}} não cita número, só a etiqueta
	d2 := Design{WidthMM: 60, HeightMM: 30, Elements: []Element{
		{ID: "c", Type: "codigo", Symbology: "ean13", Text: "4006381331000", X: 2, Y: 2, HeightMM: 10},
	}}
	_, probs = Batch(d2, Values{}, 3)
	if len(probs) != 1 || probs[0].Message != "Código de barras 1: dígito verificador errado (o certo é 5)" {
		t.Fatalf("sem {{seq}} a mensagem não cita número: %+v", probs)
	}
}

// A4: o exemplo de uma variável livre usada em código de barras é aceito pelo código.
func TestExemploAceitoPeloCodigo(t *testing.T) {
	d := Design{WidthMM: 60, HeightMM: 30, Elements: []Element{
		{ID: "c", Type: "codigo", Symbology: "ean13", Text: "{{ean}}", X: 2, Y: 2, HeightMM: 10},
		{ID: "t", Type: "texto", Text: "Lote {{lote}}", X: 2, Y: 14, FontMM: 3},
		{ID: "k", Type: "codigo", Symbology: "code128", Text: "{{sku}}", X: 2, Y: 24, HeightMM: 5},
	}}
	v, invented := SampleOnly(d, Values{})
	if !invented {
		t.Fatal("exemplos inventados deveriam ser sinalizados")
	}
	raw, probs := Generate(d, v)
	if len(probs) != 0 {
		t.Fatalf("o exemplo deveria ser aceito pelos códigos: %+v (vars %v)", probs, v.Vars)
	}
	if !strings.Contains(raw, "^FDLote LOTE^FS") {
		t.Fatalf("variável só de texto deveria usar o nome em maiúsculas: %s", raw)
	}
	if got := v.Vars["ean"]; len(got) != 12 {
		t.Fatalf("EAN-13 de exemplo deveria ter 12 números sem verificador, veio %q", got)
	}
	if got := v.Vars["sku"]; got != "SKU" {
		t.Fatalf("Code 128 deveria manter o nome em maiúsculas, veio %q", got)
	}
}

// Valor dado pela pessoa nunca é trocado pelo exemplo.
func TestExemploNaoTrocaValorDado(t *testing.T) {
	d := Design{WidthMM: 60, HeightMM: 30, Elements: []Element{
		{ID: "c", Type: "codigo", Symbology: "ean13", Text: "{{ean}}", X: 2, Y: 2, HeightMM: 10},
	}}
	v, invented := SampleOnly(d, Values{Vars: map[string]string{"ean": "036000291452"}})
	if invented || v.Vars["ean"] != "036000291452" {
		t.Fatalf("valor dado não pode mudar: %v (inventado=%v)", v.Vars, invented)
	}
}

// B17: célula vazia opcional vira texto vazio, sem ^FD vazio.
func TestCelulaVaziaOpcional(t *testing.T) {
	d := Design{WidthMM: 60, HeightMM: 30, Elements: []Element{
		{ID: "t", Type: "texto", Text: "{{obs}}", X: 2, Y: 2, FontMM: 3},
		{ID: "u", Type: "texto", Text: "Fixo", X: 2, Y: 12, FontMM: 3},
	}}
	// sem EmptyOK, valor vazio continua faltando
	if _, probs := Generate(d, Values{Vars: map[string]string{"obs": ""}}); len(probs) != 1 {
		t.Fatalf("sem EmptyOK deveria faltar o valor: %+v", probs)
	}
	raw, probs := Generate(d, Values{Vars: map[string]string{"obs": ""}, EmptyOK: true})
	if len(probs) != 0 {
		t.Fatalf("célula vazia opcional não é problema: %+v", probs)
	}
	if strings.Contains(raw, "^FD^FS") || strings.Count(raw, "^FO") != 1 {
		t.Fatalf("texto vazio não deveria gerar comando: %s", raw)
	}
	// nome que nem está em Vars continua faltando
	if _, probs := Generate(d, Values{Vars: map[string]string{}, EmptyOK: true}); len(probs) != 1 {
		t.Fatalf("variável ausente continua faltando: %+v", probs)
	}
	// código vazio continua sendo problema
	dc := Design{WidthMM: 60, HeightMM: 30, Elements: []Element{
		{ID: "c", Type: "codigo", Symbology: "code128", Text: "{{obs}}", X: 2, Y: 2, HeightMM: 10},
	}}
	if _, probs := Generate(dc, Values{Vars: map[string]string{"obs": ""}, EmptyOK: true}); len(probs) != 1 {
		t.Fatalf("código de barras vazio deveria continuar sendo problema: %+v", probs)
	}
}

// M11: Code 128 aceita ^, ~, _ e > (com ^FH e o escape >0).
func TestCode128Especiais(t *testing.T) {
	mk := func(sym, data string) string {
		d := Design{WidthMM: 60, HeightMM: 30, Elements: []Element{
			{ID: "c", Type: "codigo", Symbology: sym, Text: data, X: 2, Y: 2, HeightMM: 10, Module: 2},
		}}
		raw, probs := Generate(d, Values{})
		if len(probs) != 0 {
			t.Fatalf("%s %q: %+v", sym, data, probs)
		}
		return raw
	}
	special := mk("code128", "AB^C~D>E")
	if !strings.Contains(special, "^FH^FDAB_5EC_7ED>0E^FS") {
		t.Fatalf("dados especiais deveriam ir em ^FH com >0: %s", special)
	}
	plain := mk("code128", "LOTE-A12")
	if strings.Contains(plain, "^FH") || !strings.Contains(plain, "^FDLOTE-A12^FS") {
		t.Fatalf("dados comuns deveriam sair como antes: %s", plain)
	}
	if got := mk("code128", "ABCD>E"); !strings.Contains(got, "^FDABCD>0E^FS") || strings.Contains(got, "^FH") {
		t.Fatalf("> sem ^FH deveria virar >0: %s", got)
	}
	// Quebra de linha dentro de código continua virando espaço.
	if got := mk("code128", "A\nB"); !strings.Contains(got, "^FDA B^FS") {
		t.Fatalf("quebra de linha deveria virar espaço: %s", got)
	}

	// Desenho: "AB^C~D>E" tem de sair igual ao ZPL escrito à mão com os mesmos dados codificados,
	// e diferente de "ABCD>E".
	img := func(raw string) image.Image {
		i, err := render.Image(render.Request{Raw: raw, Adjust: zpl.Adjust{Size: &zpl.Size{WidthMM: 60, HeightMM: 30}}})
		if err != nil {
			t.Fatalf("não desenhou: %v", err)
		}
		return i
	}
	handmade := "^XA^CI28^PW480^LL240^LH0,0\n^FO16,16^BY2,3^BCN,80,N,N,N^FH^FDAB_5EC_7ED>0E^FS\n^XZ"
	a, b := img(special), img(handmade)
	if !sameImage(a, b) {
		t.Fatal("a imagem de AB^C~D>E deveria ser a do ZPL escrito à mão com a mesma codificação")
	}
	if sameImage(a, img(mk("code128", "ABCD>E"))) {
		t.Fatal("AB^C~D>E não pode ser igual a ABCD>E")
	}
}

// M11: DataMatrix com ~ no dado usa um escape que não está nos dados.
func TestDataMatrixComTil(t *testing.T) {
	d := Design{WidthMM: 60, HeightMM: 30, Elements: []Element{
		{ID: "c", Type: "codigo", Symbology: "datamatrix", Text: "PECA~1_X", X: 2, Y: 2, HeightMM: 10, Module: 2},
	}}
	raw, probs := Generate(d, Values{})
	if len(probs) != 0 {
		t.Fatalf("%+v", probs)
	}
	got := zpl.FieldTexts(raw)
	if len(got) != 1 || got[0] != "PECA~1_X" {
		t.Fatalf("o dado do DataMatrix deveria voltar igual, veio %q: %s", got, raw)
	}
	// o ^BX leva o escape no 7º parâmetro, diferente de ~ (que está no dado)
	if !regexp.MustCompile(`\^BXN,[^^]*,,,,[^~^]\^FH\^FD`).MatchString(raw) {
		t.Fatalf("com ~ no dado, o ^BX deveria dizer um escape que não é ~: %s", raw)
	}
}

// M10 e B10: avisos não impedem a etiqueta e não entram em Generate.
func TestAvisos(t *testing.T) {
	d := Design{WidthMM: 60, HeightMM: 30, Elements: []Element{
		{ID: "a", Type: "codigo", Symbology: "ean13", Text: "036000291452", X: 2, Y: 2, HeightMM: 10},
		{ID: "b", Type: "codigo", Symbology: "ean13", Text: "{{ean}}", X: 2, Y: 14, HeightMM: 10},
		{ID: "c", Type: "codigo", Symbology: "code128", Text: "036000291452", X: 2, Y: 24, HeightMM: 5},
		{ID: "d", Type: "texto", Text: "Produto {{descrição}} e {{nome cliente}}", X: 2, Y: 26, FontMM: 3},
		{ID: "e", Type: "texto", Text: "Data {{data+30}} {{lote}}", X: 2, Y: 28, FontMM: 3},
	}}
	v := Values{Vars: map[string]string{"ean": "036000291452", "lote": "L1"}}
	warns := Warnings(d, v)
	if len(warns) != 4 {
		t.Fatalf("avisos esperados: 2 de EAN e 2 de variável; vieram %+v", warns)
	}
	seen := map[string]bool{}
	for _, w := range warns {
		if !w.Warning {
			t.Fatalf("aviso sem Warning=true: %+v", w)
		}
		seen[w.ElementID+" "+w.Message] = true
	}
	wantEAN := "Código de barras 1: tem 12 números: parece um EAN-13 que perdeu o zero da frente (0XXXXXXXXXXXX). Confira o código."
	if !seen["a "+wantEAN] {
		t.Fatalf("aviso de EAN sem zero da frente não veio: %+v", warns)
	}
	wantEAN2 := "Código de barras 2: tem 12 números: parece um EAN-13 que perdeu o zero da frente (0XXXXXXXXXXXX). Confira o código."
	if !seen["b "+wantEAN2] {
		t.Fatalf("aviso de EAN com variável não veio: %+v", warns)
	}
	wantVar := "Texto 4: {{descrição}} não é uma variável: use só letras sem acento, números e _ (ex.: {{descricao}})"
	if !seen["d "+wantVar] {
		t.Fatalf("aviso de variável inválida não veio: %+v", warns)
	}
	if !seen["d Texto 4: {{nome cliente}} não é uma variável: use só letras sem acento, números e _ (ex.: {{nome_cliente}})"] {
		t.Fatalf("sugestão com espaço errada: %+v", warns)
	}
	// Code 128 com número de UPC não avisa; EAN-13 com 12 números que não formam UPC não avisa
	if _, probs := Generate(d, v); len(probs) != 0 {
		t.Fatalf("avisos não podem virar problemas: %+v", probs)
	}
	ok := Design{WidthMM: 60, HeightMM: 30, Elements: []Element{
		{ID: "a", Type: "codigo", Symbology: "ean13", Text: "400638133393", X: 2, Y: 2, HeightMM: 10},
	}}
	if got := Warnings(ok, Values{}); len(got) != 0 {
		t.Fatalf("não deveria avisar: %+v", got)
	}
}

// M9: nome do elemento como Generate escreve.
func TestElementLabel(t *testing.T) {
	d := Design{Elements: []Element{
		{ID: "a", Type: "texto"}, {ID: "b", Type: "codigo"}, {ID: "c", Type: "texto"},
	}}
	if got := d.ElementLabel("b"); got != "Código de barras 2" {
		t.Fatalf("veio %q", got)
	}
	if got := d.ElementLabel("nao-existe"); got != "" {
		t.Fatalf("id inexistente deveria dar vazio: %q", got)
	}
}

func sameImage(a, b image.Image) bool {
	if a.Bounds() != b.Bounds() {
		return false
	}
	bd := a.Bounds()
	for y := bd.Min.Y; y < bd.Max.Y; y++ {
		for x := bd.Min.X; x < bd.Max.X; x++ {
			ra, ga, ba, _ := a.At(x, y).RGBA()
			rb, gb, bb, _ := b.At(x, y).RGBA()
			if ra != rb || ga != gb || ba != bb {
				return false
			}
		}
	}
	return true
}

// {{…}} inválido também avisa em QR code e código de barras.
func TestAvisoVariavelInvalidaNoQR(t *testing.T) {
	d := Design{WidthMM: 60, HeightMM: 40, Elements: []Element{{ID: "q", Type: "qr", Text: "https://x/{{código}}", QRSize: 4}}}
	w := Warnings(d, Values{})
	if len(w) != 1 || !w[0].Warning || !strings.Contains(w[0].Message, "{{codigo}}") {
		t.Fatalf("avisos: %+v", w)
	}
}
