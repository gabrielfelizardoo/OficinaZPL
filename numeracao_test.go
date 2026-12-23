package main

import (
	"strings"
	"testing"

	"github.com/gabrielfelizardoo/oficinazpl/internal/designer"
	"github.com/gabrielfelizardoo/oficinazpl/internal/sheet"
	"github.com/gabrielfelizardoo/oficinazpl/internal/store"
)

// Criador: o último número sai guardado na etiqueta aberta depois de imprimir, e 0 é um
// número inicial válido (0, 1, 2…).
func TestPrintDesignRemembersLastNumber(t *testing.T) {
	a, _ := newServerApp(t)
	id := addSerialLabel(t, a)
	it, _ := a.lib.Get(id)
	r := a.PrintDesign(*it.Design, 3, designer.Values{ItemID: id, SeqStart: 0, SeqDigits: 3})
	if !r.OK {
		t.Fatalf("impressão deveria dar certo: %+v", r)
	}
	if it, _ = a.lib.Get(id); it.LastSeq != 2 {
		t.Fatalf("último número: quero 2 (0, 1, 2), veio %d", it.LastSeq)
	}
	// reimprimir com um número menor não volta atrás
	a.PrintDesign(*it.Design, 1, designer.Values{ItemID: id, SeqStart: 1})
	if it, _ = a.lib.Get(id); it.LastSeq != 2 {
		t.Fatalf("o último número não pode diminuir: veio %d", it.LastSeq)
	}
}

// Impressão que falha no meio não guarda o número, e a mensagem pede para conferir.
func TestPrintDesignFailureKeepsNumberAndWarns(t *testing.T) {
	a, _ := newServerApp(t)
	id := addSerialLabel(t, a)
	it, _ := a.lib.Get(id)
	a.mu.Lock()
	a.settings.NetPrinters = []store.NetPrinter{{Name: "teste", Host: "127.0.0.1", Port: 1}} // porta fechada
	a.mu.Unlock()
	r := a.PrintDesign(*it.Design, 2, designer.Values{ItemID: id, SeqStart: 5, SeqDigits: 3})
	if r.OK {
		t.Fatal("sem impressora, a impressão não pode dar certo")
	}
	if !strings.Contains(r.Message, "confira") {
		t.Fatalf("a mensagem deveria pedir para conferir: %q", r.Message)
	}
	if it, _ = a.lib.Get(id); it.LastSeq != 0 {
		t.Fatalf("falhou: o número não pode ser guardado, veio %d", it.LastSeq)
	}
}

// Recomeçar do 1: o último número volta a 0, e a próxima impressão começa de 1.
func TestResetSeqStartsFromOne(t *testing.T) {
	a, _ := newServerApp(t)
	id := addSerialLabel(t, a)
	a.lib.SetLastSeq(id, 500)
	if r := a.ResetSeq(id); !r.OK {
		t.Fatalf("recomeçar deveria dar certo: %+v", r)
	}
	if it, _ := a.lib.Get(id); it.LastSeq != 0 {
		t.Fatalf("depois de recomeçar, o último número é 0 (próximo 1), veio %d", it.LastSeq)
	}
	if r := a.ResetSeq("nao-existe"); r.OK {
		t.Fatal("etiqueta inexistente deveria dar erro")
	}
}

// Planilha: imprimir guarda o último número na etiqueta aberta e sugere o próximo; 0 vale.
func TestSheetRemembersLastNumber(t *testing.T) {
	a, _ := newServerApp(t)
	id := addSerialLabel(t, a)
	it, _ := a.lib.Get(id)
	a.mu.Lock()
	a.sheet = &sheet.Table{Headers: []string{"Item"}, Rows: [][]string{{"x"}, {"y"}}}
	a.mu.Unlock()
	r := a.RunSheet(SheetJob{Design: *it.Design, Mapping: map[string]string{}, SeqStart: 0, SeqDigits: 3, ItemID: id, Action: "imprimir"})
	if !r.OK {
		t.Fatalf("planilha deveria imprimir: %+v", r)
	}
	if it, _ = a.lib.Get(id); it.LastSeq != 1 {
		t.Fatalf("último número: quero 1 (0 e 1), veio %d", it.LastSeq)
	}
	if r.NextSeq != 2 {
		t.Fatalf("próximo número: quero 2, veio %d", r.NextSeq)
	}
}
