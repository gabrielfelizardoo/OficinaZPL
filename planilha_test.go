package main

import (
	"strings"
	"testing"

	"github.com/gabrielfelizardoo/oficinazpl/internal/designer"
	"github.com/gabrielfelizardoo/oficinazpl/internal/sheet"
)

// Nome do separador: a variável do primeiro texto do desenho que está ligada a uma coluna;
// sem nenhuma, a primeira coluna ligada em ordem alfabética (sempre a mesma escolha).
func TestSheetNameVarIsDeterministic(t *testing.T) {
	d := designer.Design{WidthMM: 50, HeightMM: 30, Elements: []designer.Element{
		{ID: "c", Type: "codigo", Text: "{{sku}}"},
		{ID: "t1", Type: "texto", Text: "{{cidade}} {{nome}}"},
	}}
	mapping := map[string]string{"sku": "SKU", "nome": "Nome", "cidade": "Cidade"}
	for i := 0; i < 20; i++ { // o mapa do Go muda de ordem a cada volta: a escolha não pode mudar
		if got := sheetNameVar(d, mapping); got != "cidade" {
			t.Fatalf("o primeiro texto com variável ligada é {{cidade}}, veio %q", got)
		}
	}
	noText := designer.Design{WidthMM: 50, HeightMM: 30, Elements: []designer.Element{{ID: "c", Type: "codigo", Text: "{{sku}}"}}}
	// ordem pelo nome da coluna: "Preço" vem antes de "SKU"
	if got := sheetNameVar(noText, map[string]string{"sku": "SKU", "preco": "Preço"}); got != "preco" {
		t.Fatalf("sem texto, a primeira coluna em ordem alfabética é Preço: veio %q", got)
	}
}

// Célula com erro (#N/D) numa coluna usada: não imprime, e a mensagem diz a linha e a coluna.
func TestSheetErrorCellStopsWithLine(t *testing.T) {
	a, _ := newServerApp(t)
	id := addSerialLabel(t, a)
	it, _ := a.lib.Get(id)
	a.mu.Lock()
	a.sheet = &sheet.Table{Headers: []string{"Item", "Preço"}, Rows: [][]string{{"x", "10"}, {"y", "#N/D"}}}
	a.mu.Unlock()
	r := a.RunSheet(SheetJob{Design: *it.Design, Mapping: map[string]string{"preco": "Preço"}, Action: "contar"})
	if r.OK || !strings.Contains(r.Message, "linha 3 da planilha: a coluna Preço tem o erro #N/D") {
		t.Fatalf("erro de célula com a linha: %+v", r)
	}
	if r.Warnings == nil {
		t.Fatal("warnings nunca é nulo")
	}
}

// Célula vazia numa coluna ligada é texto vazio (não falta valor).
func TestSheetEmptyCellIsOK(t *testing.T) {
	a, _ := newServerApp(t)
	id := addSerialLabel(t, a)
	it, _ := a.lib.Get(id)
	a.mu.Lock()
	a.sheet = &sheet.Table{Headers: []string{"Obs"}, Rows: [][]string{{""}, {"ok"}}}
	a.mu.Unlock()
	r := a.RunSheet(SheetJob{Design: *it.Design, Mapping: map[string]string{"nome": "Obs"}, Action: "contar"})
	if !r.OK {
		t.Fatalf("célula vazia deveria sair como texto vazio: %+v", r)
	}
}

// Avisos iguais de linhas diferentes viram uma entrada só; linhas escondidas e de quantidade
// zero também são avisadas.
func TestSheetWarningsAreGrouped(t *testing.T) {
	a, _ := newServerApp(t)
	d := designer.Design{WidthMM: 50, HeightMM: 30, Elements: []designer.Element{
		{ID: "t", Type: "texto", X: 2, Y: 2, FontMM: 3, Text: "{{descrição}}"}, // acento: não é variável
	}}
	it, _ := a.lib.AddDesign("Com aviso", nil, d)
	a.mu.Lock()
	a.sheet = &sheet.Table{Headers: []string{"Qtd", "Item"}, Rows: [][]string{{"1", "a"}, {"1", "b"}, {"0", "c"}}, Hidden: 2}
	a.mu.Unlock()
	r := a.RunSheet(SheetJob{Design: *it.Design, Mapping: map[string]string{"x": "Item"}, QtyColumn: "Qtd", Action: "contar"})
	if !r.OK {
		t.Fatalf("contagem deveria dar certo (só avisos): %+v", r)
	}
	var naoVar, zero, hidden int
	for _, w := range r.Warnings {
		switch {
		case strings.Contains(w, "não é uma variável"):
			naoVar++
		case strings.Contains(w, "quantidade vazia ou zero"):
			zero++
		case strings.Contains(w, "escondida"):
			hidden++
		}
	}
	if naoVar != 1 || zero != 1 || hidden != 1 {
		t.Fatalf("avisos: quero 1 de cada (agrupados), veio %v", r.Warnings)
	}
}
