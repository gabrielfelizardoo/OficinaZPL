package main

import (
	"bytes"
	"testing"

	"github.com/gabrielfelizardoo/oficinazpl/internal/store"
)

// O bloco de configuração do ZebraDesigner não é etiqueta: TSPL não pode sair com uma etiqueta
// em branco a mais (cada etiqueta de verdade gera um PRINT).
func TestTSPLSkipsConfigBlock(t *testing.T) {
	cfg := "^XA~TA000~JSN^LT0^MNW^MTD^PON^PMN^LH0,0^JMA^PR4,4~SD15^JUS^LRN^CI0^XZ\n"
	lbl := "^XA^PW400^LL200^FO20,20^A0N,30,30^FDProduto A^FS^XZ\n"
	out, err := convertLanguage([]byte(cfg+lbl+lbl), store.PrinterLang{Lang: "tspl"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if n := bytes.Count(out, []byte("PRINT 1,1")); n != 2 {
		t.Fatalf("TSPL deveria imprimir 2 etiquetas, imprime %d", n)
	}
}
