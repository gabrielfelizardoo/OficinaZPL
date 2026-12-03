//go:build !windows

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Impressão pelo driver no Mac/Linux: troca o comando "lp" por um falso que guarda o PDF e os
// parâmetros, sem imprimir nada de verdade.
func TestPrintByDriverCUPS(t *testing.T) {
	dir := t.TempDir()
	fake := "#!/bin/sh\necho \"$@\" > " + dir + "/args\nfor a; do last=$a; done\ncp \"$last\" " + dir + "/saida.pdf\n"
	if err := os.WriteFile(filepath.Join(dir, "lp"), []byte(fake), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	a := "^XA^PW800^LL1200^FO50,50^A0N,60,60^FDPedido A^FS^XZ"
	b := "^XA^PW800^LL1200^FO50,50^A0N,60,60^FDPedido B^FS^XZ"
	if err := printByDriver("Fila_Teste", "Teste", []byte(a+"\n"+b+"\n"+a)); err != nil {
		t.Fatal(err)
	}
	args, _ := os.ReadFile(filepath.Join(dir, "args"))
	for _, want := range []string{"-d Fila_Teste", "media=Custom.100x150mm", "fit-to-page"} {
		if !strings.Contains(string(args), want) {
			t.Fatalf("lp sem %q: %s", want, args)
		}
	}
	pdf, _ := os.ReadFile(filepath.Join(dir, "saida.pdf"))
	if !bytes.Contains(pdf, []byte("/Count 3")) {
		t.Fatal("esperava 3 páginas")
	}
	if n := bytes.Count(pdf, []byte("/Subtype /Image")); n != 2 {
		t.Fatalf("etiqueta repetida devia ser reaproveitada: %d imagens", n)
	}
	if err := printByDriver("Fila_Teste", "Teste", []byte("~JC^XA^JUS^XZ")); err == nil {
		t.Fatal("calibração no modo PDF devia avisar")
	}
}
