package zpl

import "testing"

// Modelo gravado (^XF) vira o próprio conteúdo: cada ^FN recebe o dado da etiqueta (com o ^FH dela).
func TestExpandFormatsFillsFields(t *testing.T) {
	ctx := "^XA^DFR:MODELO.ZPL^FS^FO10,10^A0N,30,30^FN1^FDpadrao^FS^FO10,60^BCN,80,Y,N,N^FN2^FS^XZ"
	raw := "^XA^XFR:MODELO.ZPL^FS^FN1^FH\\^FDABC^FS^FN2^FDX123^FS^PQ2^XZ"
	want := "^XA^FO10,10^A0N,30,30^FH\\^FDABC^FS^FO10,60^BCN,80,Y,N,N^FDX123^FS^PQ2^XZ"
	if got := ExpandFormats(raw, ctx); got != want {
		t.Fatalf("quero\n%s\nveio\n%s", want, got)
	}
}

// ^FN sem dado: vale o ^FD que o modelo já traz; sem ^FD, o elemento inteiro sai.
func TestExpandFormatsFieldWithoutData(t *testing.T) {
	ctx := "^XA^DFR:MODELO.ZPL^FS^FO10,10^A0N,30,30^FN1^FDpadrao^FS^FO10,60^A0N,30,30^FN2^FS^XZ"
	raw := "^XA^XFR:MODELO.ZPL^FS^FN1^FS^XZ"
	want := "^XA^FO10,10^A0N,30,30^FDpadrao^FS^XZ"
	if got := ExpandFormats(raw, ctx); got != want {
		t.Fatalf("quero\n%s\nveio\n%s", want, got)
	}
}

// ^FN com nome entre aspas (^FN1"rótulo") conta pelo número.
func TestExpandFormatsQuotedName(t *testing.T) {
	ctx := "^XA^DFR:MODELO.ZPL^FS^FO10,10^A0N,30,30^FN1^FS^XZ"
	raw := "^XA^XFR:MODELO.ZPL^FS^FN1\"rótulo\"^FDNOME^FS^XZ"
	want := "^XA^FO10,10^A0N,30,30^FDNOME^FS^XZ"
	if got := ExpandFormats(raw, ctx); got != want {
		t.Fatalf("quero\n%s\nveio\n%s", want, got)
	}
}

// Nome do modelo segue defKey: "MODELO.ZPL" acha "R:MODELO.ZPL".
func TestExpandFormatsNameRule(t *testing.T) {
	ctx := "^XA^DFR:MODELO.ZPL^FS^FO1,1^FDx^FS^XZ"
	if got := ExpandFormats("^XA^XFMODELO^FS^XZ", ctx); got != "^XA^FO1,1^FDx^FS^XZ" {
		t.Fatalf("nome sem extensão não achou o modelo: %s", got)
	}
}

// Sem o modelo no contexto, a etiqueta fica como está.
func TestExpandFormatsMissingModel(t *testing.T) {
	raw := "^XA^XFR:OUTRO.ZPL^FS^FN1^FDabc^FS^XZ"
	if got := ExpandFormats(raw, "^XA^DFR:MODELO.ZPL^FS^FO1,1^FDx^FS^XZ"); got != raw {
		t.Fatalf("sem modelo a etiqueta deveria ficar igual: %s", got)
	}
}

// Modelo dentro de modelo: o de dentro também é trocado, e o campo dele recebe o dado.
func TestExpandFormatsNested(t *testing.T) {
	ctx := "^XA^DFR:A.ZPL^FS^XFR:B.ZPL^FS^XZ^XA^DFR:B.ZPL^FS^FO5,5^A0N,30,30^FN1^FS^XZ"
	raw := "^XA^XFR:A.ZPL^FS^FN1^FDhi^FS^XZ"
	want := "^XA^FO5,5^A0N,30,30^FDhi^FS^XZ"
	if got := ExpandFormats(raw, ctx); got != want {
		t.Fatalf("quero\n%s\nveio\n%s", want, got)
	}
}

// Etiqueta sem ^XF não muda nada.
func TestExpandFormatsPlainLabelUnchanged(t *testing.T) {
	raw := "^XA^FO10,10^FDabc^FS^XZ"
	if got := ExpandFormats(raw, "^XA^DFR:MODELO.ZPL^FS^XZ"); got != raw {
		t.Fatalf("etiqueta comum mudou: %s", got)
	}
}
