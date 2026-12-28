package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gabrielfelizardoo/oficinazpl/internal/store"
	"github.com/gabrielfelizardoo/oficinazpl/internal/zpl"
)

const (
	serialHead = "^XA^PW320^LL200^FO20,20^BY2^BCN,60,Y"
	serialTail = "^FS^FO20,150^A0N,30,30^FDCaixa^FS"
)

// O arquivo que numera sozinho tem que sair igual ao mesmo trabalho com cada número escrito à mão.
func TestSerialMatchesWrittenNumbers(t *testing.T) {
	written := func(ns ...string) string {
		var b strings.Builder
		for _, n := range ns {
			b.WriteString(serialHead + "^FD" + n + serialTail + "^XZ\n")
		}
		return b.String()
	}
	cases := []struct{ name, serial, plain string }{
		{"^SN", serialHead + "^SN098,1,Y" + serialTail + "^PQ3^XZ", written("098", "099", "100")},
		{"^SF", serialHead + "^FDAB9^SF%AD,1" + serialTail + "^PQ3^XZ", written("AB9", "AC0", "AC1")},
		{"modelo gravado", "^XA^DFR:M.ZPL^FS" + strings.TrimPrefix(serialHead, "^XA") + "^SN7,1,Y" + serialTail + "^XZ\n^XA^XFR:M.ZPL^FS^PQ2^XZ", written("7", "8")},
		{"modelo com ^FN e ^SF", "^XA^DFR:M.ZPL^FS" + strings.TrimPrefix(serialHead, "^XA") + "^FN1^SFdd,1" + serialTail + "^XZ\n^XA^XFR:M.ZPL^FS^FN1^FD41^FS^PQ2^XZ", written("41", "42")},
	}
	for _, lang := range []string{"tspl", "epl"} {
		for _, c := range cases {
			size := &zpl.Size{WidthMM: 40, HeightMM: 25, Columns: 1}
			got, err := convertLanguage([]byte(c.serial), store.PrinterLang{Lang: lang}, size)
			if err != nil {
				t.Fatalf("%s %s: %v", lang, c.name, err)
			}
			want, err := convertLanguage([]byte(c.plain), store.PrinterLang{Lang: lang}, size)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got, want) {
				t.Errorf("%s %s: não saiu igual às etiquetas escritas uma a uma", lang, c.name)
			}
		}
	}
}

func TestSerialReplicates(t *testing.T) {
	out, err := convertLanguage([]byte(serialHead+"^SN1,1,Y"+serialTail+"^PQ5,0,2^XZ"), store.PrinterLang{Lang: "tspl"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(out), "PRINT 1,2") != 2 || strings.Count(string(out), "PRINT 1,1") != 1 {
		t.Fatal("esperava dois números com 2 etiquetas e um com 1")
	}
}

func TestSerialDriverPages(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "saida.pdf")
	fake := "#!/bin/sh\nfor a; do last=$a; done\ncp \"$last\" " + out + "\n"
	if err := os.WriteFile(filepath.Join(dir, "lp"), []byte(fake), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	if err := printByDriver("Fila_Teste", "Teste", []byte(serialHead+"^SN1,1,Y"+serialTail+"^PQ4,0,2^XZ")); err != nil {
		t.Fatal(err)
	}
	pdf, _ := os.ReadFile(out)
	if !bytes.Contains(pdf, []byte("/Count 4")) || bytes.Count(pdf, []byte("/Subtype /Image")) != 2 {
		t.Fatal("esperava 4 páginas com 2 desenhos diferentes")
	}
	// uma contagem que passa de zero no meio não pode soltar nada
	os.Remove(out)
	err := printByDriver("Fila_Teste", "Teste", []byte(serialHead+"^SN1,-1,Y"+serialTail+"^PQ4^XZ"))
	if err == nil || !strings.Contains(err.Error(), "abaixo de zero") {
		t.Fatalf("esperava recusa, veio %v", err)
	}
	if _, err := os.Stat(out); err == nil {
		t.Fatal("nada deveria ter ido para a impressora")
	}
}

func TestSerialPDFPages(t *testing.T) {
	var got []int
	for _, p := range pagesFor([]pdfJob{{raw: "^XA^FO1,1^SN1,1,Y^FS^PQ3^XZ"}, {raw: "^XA^PQ2^XZ"}}) {
		got = append(got, p.serial)
	}
	if fmt.Sprint(got) != "[0 1 2 0 0]" {
		t.Fatalf("passos do PDF: %v", got)
	}
}

func TestSerialLimits(t *testing.T) {
	for _, c := range []struct{ raw, want string }{
		{"^XA^PW320^LL200^FO1,1^A0N,30^SN1,1,Y^FS^PQ99999999^XZ", "10.000"},
		{"^XA^PW1200^LL2400^FO1,1^A0N,30^SN1,1,Y^FS^PQ9000^XZ", "imprima em partes"},
	} {
		_, err := convertLanguage([]byte(c.raw), store.PrinterLang{Lang: "tspl"}, nil)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: esperava recusa, veio %v", c.raw, err)
		}
	}
}

func BenchmarkSerial100(b *testing.B) {
	data := []byte("^XA^PW800^LL1200^FO50,50^BY3^BCN,200,Y^SN000001,1,Y^FS^FO50,400^A0N,80,80^FDCaixa^FS^PQ100^XZ")
	for b.Loop() {
		if _, err := convertLanguage(data, store.PrinterLang{Lang: "tspl"}, nil); err != nil {
			b.Fatal(err)
		}
	}
}
