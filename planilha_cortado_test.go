package main

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/gabrielfelizardoo/oficinazpl/internal/designer"
)

// Planilha com um texto que passa da etiqueta só em algumas linhas: o aviso sai com as linhas certas.
func TestPlanilhaAvisaTextoCortadoComAsLinhas(t *testing.T) {
	a := &App{sem: make(chan struct{}, 4)}
	d := designer.Design{WidthMM: 50, HeightMM: 30, Elements: []designer.Element{
		{ID: "nome", Type: "texto", X: 4, Y: 4, FontMM: 4, Text: "{{nome}}"},
	}}
	linhas := []sheetLinha{
		{line: 2, vals: designer.Values{Vars: map[string]string{"nome": "Caneca"}, EmptyOK: true}},
		{line: 3, vals: designer.Values{Vars: map[string]string{"nome": "Texto muito comprido para caber nesta etiqueta pequena"}, EmptyOK: true}},
		{line: 4, vals: designer.Values{Vars: map[string]string{"nome": "Outro texto muito comprido para caber nesta etiqueta"}, EmptyOK: true}},
	}
	var w sheetWarnings
	a.sheetClipped(d, linhas, &w)
	avisos := w.list()
	if len(avisos) != 1 {
		t.Fatalf("quero 1 aviso (com as linhas 3 e 4), veio %v", avisos)
	}
	if !strings.Contains(avisos[0], "Texto 1 não cabe na etiqueta e vai sair cortado") || !strings.Contains(avisos[0], "3") || !strings.Contains(avisos[0], "4") {
		t.Fatalf("aviso errado: %q", avisos[0])
	}
	if strings.Contains(avisos[0], " mm") {
		t.Fatalf("o aviso da planilha não leva mm (junta as linhas): %q", avisos[0])
	}
}

// Valor que cabe em todas as linhas não gera aviso.
func TestPlanilhaSemCortesNaoAvisa(t *testing.T) {
	a := &App{sem: make(chan struct{}, 4)}
	d := designer.Design{WidthMM: 50, HeightMM: 30, Elements: []designer.Element{
		{ID: "nome", Type: "texto", X: 4, Y: 4, FontMM: 4, Text: "{{nome}}"},
	}}
	var linhas []sheetLinha
	for i := 0; i < 20; i++ {
		linhas = append(linhas, sheetLinha{line: i + 2, vals: designer.Values{Vars: map[string]string{"nome": fmt.Sprintf("Item %d", i)}, EmptyOK: true}})
	}
	var w sheetWarnings
	a.sheetClipped(d, linhas, &w)
	if got := w.list(); len(got) != 0 {
		t.Fatalf("não deveria avisar: %v", got)
	}
}

// Planilha de 5.000 linhas: a medição extra não pode passar de 2 s.
func TestPlanilhaGrandeNaoDemoraDemais(t *testing.T) {
	a := &App{sem: make(chan struct{}, 4)}
	d := designer.Design{WidthMM: 50, HeightMM: 30, Elements: []designer.Element{
		{ID: "nome", Type: "texto", X: 4, Y: 4, FontMM: 4, Text: "{{nome}}"},
		{ID: "sku", Type: "texto", X: 4, Y: 18, FontMM: 3, Text: "SKU {{sku}}"},
		{ID: "ean", Type: "codigo", Symbology: "code128", X: 4, Y: 24, HeightMM: 4, Module: 1, Text: "{{ean}}"},
	}}
	var linhas []sheetLinha
	for i := 0; i < 5000; i++ {
		linhas = append(linhas, sheetLinha{line: i + 2, vals: designer.Values{Vars: map[string]string{
			"nome": fmt.Sprintf("Produto número %d com nome %s", i, strings.Repeat("x", i%17)),
			"sku":  fmt.Sprintf("SKU-%05d", i),
			"ean":  fmt.Sprintf("ABC%07d", i),
		}, EmptyOK: true}})
	}
	inicio := time.Now()
	var w sheetWarnings
	a.sheetClipped(d, linhas, &w)
	if dt := time.Since(inicio); dt > limiteTempoPlanilha {
		t.Fatalf("a medição da planilha levou %v; o limite é %v", dt, limiteTempoPlanilha)
	}
}
