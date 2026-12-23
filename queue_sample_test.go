package main

import (
	"testing"

	"github.com/gabrielfelizardoo/oficinazpl/internal/designer"
	"github.com/gabrielfelizardoo/oficinazpl/internal/library"
	"github.com/gabrielfelizardoo/oficinazpl/internal/store"
)

// Resumo e prévia da fila usam exemplos quando a pessoa ainda não preencheu as variáveis;
// imprimir, gerar PDF e ZPL continuam exigindo os valores de verdade.
func TestQueueSummaryAndPreviewUseSampleValues(t *testing.T) {
	a := &App{settings: store.Settings{Preset: "auto", Printer: "Elgin_teste"}, lib: library.Open(t.TempDir()), sem: make(chan struct{}, 2)}
	d := designer.Design{WidthMM: 50, HeightMM: 30, Elements: []designer.Element{
		{ID: "t", Type: "texto", X: 2, Y: 2, FontMM: 3, Text: "Nome {{nome}}"},
	}}
	it, err := a.lib.AddDesign("Etiqueta nome", nil, d)
	if err != nil {
		t.Fatal(err)
	}
	queue := []QueueItem{{ID: it.ID, Quantity: 2}} // sem Vars: o nome ainda não foi digitado

	sum := a.QueueSummary(queue)
	if sum.Error != "" || sum.Units != 2 || sum.Rows != 2 {
		t.Fatalf("resumo com exemplo deveria contar 2 etiquetas sem erro: %+v", sum)
	}
	if p := a.planQueue(queue); p.Error != "" || p.Count != 2 {
		t.Fatalf("plano com exemplo deveria contar 2 sem erro: %+v", p)
	}
	if _, err := a.QueuePreview(queue, 200); err != nil {
		t.Fatalf("prévia com exemplo não deveria dar erro: %v", err)
	}
	// o caminho de impressão (e PDF/ZPL) não aceita exemplo no lugar do valor
	if _, _, _, err := a.composeQueue(queue, false); err == nil {
		t.Fatal("sem exemplo, a fila sem valor deveria dar erro")
	}
}
