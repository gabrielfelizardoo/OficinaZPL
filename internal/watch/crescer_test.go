package watch

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Arquivo visto crescendo entre verificações espera growAge parado antes de imprimir.
func TestArquivoQueCresceEsperaMaisParado(t *testing.T) {
	dir := t.TempDir()
	r := &recorder{}
	w := newTest(t, dir, r, okHandler)
	w.growAge = time.Hour
	path := filepath.Join(dir, "a.zpl")
	os.WriteFile(path, []byte("^XA^FDum^FS^XZ"), 0o644)
	w.scan() // primeira vez: ainda não se sabe se cresce
	os.WriteFile(path, []byte("^XA^FDum^FS^FDdois^FS^XZ"), 0o644)
	w.scan() // cresceu desde a verificação anterior
	w.scan()
	if r.calledTimes("a.zpl") != 0 {
		t.Fatalf("não deveria imprimir enquanto cresce: %+v", r.events)
	}
	w.growAge = 0 // o arquivo já ficou parado o tempo pedido
	w.scan()
	if r.calledTimes("a.zpl") != 1 {
		t.Fatalf("deveria imprimir depois de parado: %+v", r.events)
	}
}

// Arquivo que chegou de uma vez continua com settleAge: não espera growAge.
func TestArquivoQueChegouDeUmaVezNaoEspera(t *testing.T) {
	dir := t.TempDir()
	r := &recorder{}
	w := newTest(t, dir, r, okHandler)
	w.growAge = time.Hour
	os.WriteFile(filepath.Join(dir, "b.zpl"), []byte("^XA^XZ"), 0o644)
	w.scan()
	w.scan()
	if r.calledTimes("b.zpl") != 1 {
		t.Fatalf("arquivo parado deveria sair com settleAge: %+v", r.events)
	}
}

// Depois de impresso, o arquivo continua vigiado: se cresce de novo, avisa uma vez, sem imprimir.
func TestDepoisDeImpressoAvisaSeContinuaCrescendo(t *testing.T) {
	dir := t.TempDir()
	r := &recorder{}
	w := newTest(t, dir, r, okHandler)
	w.doneWatchFor = time.Hour
	os.WriteFile(filepath.Join(dir, "c.zpl"), []byte("^XA^XZ"), 0o644)
	w.scan()
	w.scan() // imprime e move para impressos
	if count(filepath.Join(dir, DoneDir)) != 1 {
		t.Fatal("deveria estar em impressos")
	}
	done := filepath.Join(dir, DoneDir, onlyName(t, filepath.Join(dir, DoneDir)))
	w.scan() // parado: nada a avisar
	if len(r.events) != 1 {
		t.Fatalf("só o OK da impressão: %+v", r.events)
	}
	appendTo(t, done, "^FDmais^FS")
	w.scan()
	w.scan()
	appendTo(t, done, "^FDainda mais^FS")
	w.scan()
	if r.calledTimes("c.zpl") != 1 {
		t.Fatal("não pode imprimir de novo sozinho")
	}
	var avisos []Event
	for _, ev := range r.events[1:] {
		avisos = append(avisos, ev)
	}
	if len(avisos) != 1 || avisos[0].OK || !strings.Contains(avisos[0].Message, "continuou sendo gravado depois de impresso: as etiquetas do fim podem não ter saído; confira") {
		t.Fatalf("aviso errado (quer 1, com OK=false): %+v", avisos)
	}
}

// Depois de doneWatchFor a vigilância acaba: crescer depois disso não avisa.
func TestDepoisDeImpressaoVigilanciaAcaba(t *testing.T) {
	dir := t.TempDir()
	r := &recorder{}
	w := newTest(t, dir, r, okHandler)
	w.doneWatchFor = 0
	os.WriteFile(filepath.Join(dir, "d.zpl"), []byte("^XA^XZ"), 0o644)
	w.scan()
	w.scan()
	done := filepath.Join(dir, DoneDir, onlyName(t, filepath.Join(dir, DoneDir)))
	appendTo(t, done, "^FDmais^FS")
	w.scan()
	if len(r.events) != 1 {
		t.Fatalf("não deveria avisar depois do prazo: %+v", r.events)
	}
}

func onlyName(t *testing.T, dir string) string {
	t.Helper()
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Fatalf("esperava 1 arquivo em %s, achei %d", dir, len(entries))
	}
	return entries[0].Name()
}

func appendTo(t *testing.T, path, s string) {
	t.Helper()
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		t.Fatal(err)
	}
	f.WriteString(s)
	f.Close()
}

// Cópia que mantém a data antiga do arquivo: a espera conta do que o app viu, não da data.
func TestArquivoQueCresceComDataAntigaEspera(t *testing.T) {
	dir := t.TempDir()
	r := &recorder{}
	w := newTest(t, dir, r, okHandler)
	w.growAge = time.Hour
	path := filepath.Join(dir, "c.zpl")
	old := time.Now().Add(-10 * time.Minute)
	os.WriteFile(path, []byte("^XA^FDum^FS^XZ"), 0o644)
	os.Chtimes(path, old, old)
	w.scan()
	os.WriteFile(path, []byte("^XA^FDum^FS^XZ^XA^FDdois^FS^XZ"), 0o644)
	os.Chtimes(path, old, old)
	w.scan()
	w.scan()
	if n := r.calledTimes("c.zpl"); n != 0 {
		t.Fatalf("imprimiu %d vez(es) enquanto o arquivo crescia", n)
	}
}
