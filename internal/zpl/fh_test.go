package zpl

import (
	"strings"
	"testing"
)

// ^FH\ troca o indicador de _ para \: o título "Pre\87o" vira "Pre" + byte 0x87 + "o".
func TestFHBackslashIndicatorDecodes(t *testing.T) {
	got := FieldTexts("^XA^CI28^FO10,10^FH\\^FDPre\\87o^FS^XZ")
	if len(got) != 1 || got[0] != "Preço" {
		t.Fatalf("^FH\\ não decodificou: %q", got)
	}
}

// Só o campo com ^FH é decodificado: "Lote_41" sem ^FH fica como está, mesmo com outro campo com ^FH.
func TestFHOnlyDecodesItsOwnField(t *testing.T) {
	got := FieldTexts("^XA^FO1,1^FDLote_41^FS^FO1,20^FH^FDPre_41^FS^XZ")
	if len(got) != 2 || got[0] != "Lote_41" || got[1] != "PreA" {
		t.Fatalf("decodificou campo errado: %q", got)
	}
}

// Editar um campo ^FH\ escreve com \ (inclusive escapando a própria \) e mantém o indicador.
func TestEditBackslashFHField(t *testing.T) {
	raw := "^XA^CI28^FO10,10^A0N,20,20^FH\\^FDTitulo^FS^XZ"
	idx := Fields(raw)[0].Index
	out, err := SetTexts(raw, map[int]string{idx: "Lote_7 ação"})
	if err != nil {
		t.Fatal(err)
	}
	if got := FieldTexts(out); len(got) != 1 || got[0] != "Lote_7 ação" {
		t.Fatalf("ida e volta do texto com acento falhou: %q (%s)", got, out)
	}
	if !strings.Contains(out, "^FH\\") {
		t.Fatalf("o indicador \\ deveria continuar: %s", out)
	}
	out, _ = SetTexts(raw, map[int]string{idx: "a\\b"})
	if got := FieldTexts(out); len(got) != 1 || got[0] != "a\\b" {
		t.Fatalf("a barra invertida não voltou igual: %q (%s)", got, out)
	}
}

func TestEncodeFHWithIndicator(t *testing.T) {
	if got := EncodeFHWith("a\\b_c", '\\'); got != "a\\5Cb_c" {
		t.Fatalf("EncodeFHWith com \\: %q", got)
	}
	if got := EncodeFH("a_b"); got != "a_5Fb" {
		t.Fatalf("EncodeFH mudou: %q", got)
	}
}
