package watch

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestWatchFolder(t *testing.T) {
	dir := t.TempDir()
	var mu sync.Mutex
	var events []Event
	w, err := Start(dir, 50*time.Millisecond, func(p string) (string, error) {
		if strings.Contains(p, "ruim") {
			return "", errors.New("arquivo sem etiquetas")
		}
		return "impresso", nil
	}, func(e Event) { mu.Lock(); events = append(events, e); mu.Unlock() })
	if err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(dir, "a.zpl"), []byte("^XA^XZ"), 0o644)
	os.WriteFile(filepath.Join(dir, "ruim.txt"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(dir, "foto.jpg"), []byte("x"), 0o644)
	// Arquivos com data de um minuto atrás: já "parados" (o teste não espera 3 s).
	old := time.Now().Add(-time.Minute)
	os.Chtimes(filepath.Join(dir, "a.zpl"), old, old)
	os.Chtimes(filepath.Join(dir, "ruim.txt"), old, old)
	time.Sleep(400 * time.Millisecond)
	w.Stop()
	mu.Lock()
	defer mu.Unlock()
	if len(events) != 2 {
		t.Fatalf("esperava 2 eventos, veio %+v", events)
	}
	done, _ := os.ReadDir(filepath.Join(dir, DoneDir))
	bad, _ := os.ReadDir(filepath.Join(dir, ErrorDir))
	if len(done) != 1 || len(bad) != 2 { // arquivo + .erro.txt
		t.Fatalf("arquivos movidos errado: ok=%d erro=%d", len(done), len(bad))
	}
	if _, err := os.Stat(filepath.Join(dir, "foto.jpg")); err != nil {
		t.Fatal("arquivo de outro tipo não deveria ser mexido")
	}
}

// Arquivos que já estavam na pasta: Pending lista e SetAside move para "ignorados" sem apagar.
func TestPendingAndSetAside(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{"a.zpl", "b.zip", "nota.pdf", ".oculto.zpl"} {
		os.WriteFile(filepath.Join(dir, n), []byte("^XA^XZ"), 0o644)
	}
	if got := Pending(dir); len(got) != 2 {
		t.Fatalf("esperava 2 pendentes (a.zpl, b.zip), veio %v", got)
	}
	n, err := SetAside(dir)
	if err != nil || n != 2 {
		t.Fatalf("SetAside: %d %v", n, err)
	}
	if len(Pending(dir)) != 0 {
		t.Fatal("ainda há pendentes")
	}
	if _, err := os.Stat(filepath.Join(dir, IgnoredDir, "a.zpl")); err != nil {
		t.Fatal("a.zpl devia estar em ignorados")
	}
	if _, err := os.Stat(filepath.Join(dir, "nota.pdf")); err != nil {
		t.Fatal("arquivos que não são de etiqueta ficam onde estão")
	}
}

// recorder guarda os eventos e quantas vezes cada arquivo foi entregue para imprimir.
type recorder struct {
	mu     sync.Mutex
	events []Event
	calls  map[string]int
}

func (r *recorder) notify(e Event) { r.mu.Lock(); r.events = append(r.events, e); r.mu.Unlock() }

func (r *recorder) handler(h Handler) Handler {
	return func(p string) (string, error) {
		r.mu.Lock()
		if r.calls == nil {
			r.calls = map[string]int{}
		}
		r.calls[filepath.Base(p)]++
		r.mu.Unlock()
		return h(p)
	}
}

func okHandler(string) (string, error) { return "impresso", nil }

// newTest prepara um Watcher sem o ciclo automático: o teste chama scan() quando quer.
func newTest(t *testing.T, dir string, r *recorder, h Handler) *Watcher {
	t.Helper()
	w, err := newWatcher(dir, time.Hour, r.handler(h), r.notify)
	if err != nil {
		t.Fatal(err)
	}
	w.settleAge = 0 // os testes escrevem e verificam logo em seguida
	return w
}

func count(dir string) int {
	entries, _ := os.ReadDir(dir)
	return len(entries)
}

// Um pânico ao imprimir vira erro: o arquivo vai para com-erro e os próximos continuam.
func TestHandlerPanicDoesNotStopWatching(t *testing.T) {
	dir := t.TempDir()
	r := &recorder{}
	w := newTest(t, dir, r, func(p string) (string, error) {
		if strings.Contains(p, "pane") {
			panic("índice fora do limite")
		}
		return "impresso", nil
	})
	os.WriteFile(filepath.Join(dir, "pane.zpl"), []byte("^XA^XZ"), 0o644)
	os.WriteFile(filepath.Join(dir, "b.zpl"), []byte("^XA^XZ"), 0o644)
	w.scan()
	w.scan()
	if len(r.events) != 2 || r.calls["pane.zpl"] != 1 || r.calls["b.zpl"] != 1 {
		t.Fatalf("eventos %+v, chamadas %v", r.events, r.calls)
	}
	for _, e := range r.events {
		if e.File == "pane.zpl" && (e.OK || !strings.Contains(e.Message, "inesperado")) {
			t.Fatalf("pânico deveria virar erro: %+v", e)
		}
	}
	if count(filepath.Join(dir, ErrorDir)) != 2 || count(filepath.Join(dir, DoneDir)) != 1 || count(filepath.Join(dir, ProcessingDir)) != 0 {
		t.Fatal("arquivos no lugar errado")
	}
}

// O arquivo vai para processando/ antes de imprimir. Se não der para mover, não imprime: tenta
// de novo a cada verificação, avisa uma vez depois de um tempo e, depois disso, tenta com
// intervalo maior. Consertada a subpasta, imprime normalmente.
func TestBlockedFileRetriedAndWarnedOnce(t *testing.T) {
	dir := t.TempDir()
	r := &recorder{}
	var inProcessing bool
	w := newTest(t, dir, r, func(p string) (string, error) {
		inProcessing = filepath.Base(filepath.Dir(p)) == ProcessingDir
		return "impresso", nil
	})
	w.blockWarnAfter = 40 * time.Millisecond
	w.blockSlowRetry = 150 * time.Millisecond
	proc := filepath.Join(dir, ProcessingDir)
	os.Remove(proc)
	os.WriteFile(proc, []byte("não é pasta"), 0o644)
	file := filepath.Join(dir, "a.zpl")
	os.WriteFile(file, []byte("^XA^XZ"), 0o644)
	w.scan()
	w.scan() // tenta e falha; ainda cedo para avisar
	if len(r.events) != 0 {
		t.Fatalf("não deveria avisar logo na primeira falha: %+v", r.events)
	}
	time.Sleep(50 * time.Millisecond)
	w.scan() // passou do prazo de aviso: avisa
	w.scan()
	w.scan()
	if len(r.calls) != 0 {
		t.Fatalf("não deveria imprimir sem mover antes: %v", r.calls)
	}
	if len(r.events) != 1 || r.events[0].OK || !strings.Contains(r.events[0].Message, "continuo tentando") {
		t.Fatalf("deveria avisar uma vez só: %+v", r.events)
	}
	if _, err := os.Stat(file); err != nil {
		t.Fatal("o arquivo deveria continuar onde estava")
	}
	// Consertada a subpasta, mas ainda no intervalo maior: não tenta.
	os.Remove(proc)
	w.scan()
	if len(r.calls) != 0 {
		t.Fatal("antes do intervalo maior não deveria tentar de novo")
	}
	time.Sleep(160 * time.Millisecond)
	w.scan()
	if r.calls["a.zpl"] != 1 || !inProcessing || count(filepath.Join(dir, DoneDir)) != 1 {
		t.Fatalf("deveria imprimir uma vez, de dentro de processando: %v", r.calls)
	}
}

// Se não der para mover para impressos/ depois de imprimir, o arquivo fica em processando/
// e não é impresso de novo; ao ligar de novo, vai para com-erro sem imprimir.
func TestNotReprintedWhenItCannotBeMovedAfterPrinting(t *testing.T) {
	dir := t.TempDir()
	r := &recorder{}
	w := newTest(t, dir, r, okHandler)
	done := filepath.Join(dir, DoneDir)
	os.Remove(done)
	os.WriteFile(done, []byte("não é pasta"), 0o644)
	os.WriteFile(filepath.Join(dir, "a.zpl"), []byte("^XA^XZ"), 0o644)
	for i := 0; i < 5; i++ {
		w.scan()
	}
	if r.calls["a.zpl"] != 1 {
		t.Fatalf("deveria imprimir uma vez só: %v", r.calls)
	}
	if _, err := os.Stat(filepath.Join(dir, ProcessingDir, "a.zpl")); err != nil {
		t.Fatal("deveria ter ficado em processando")
	}
	if len(r.events) != 1 || !strings.Contains(r.events[0].Message, ProcessingDir) {
		t.Fatalf("evento deveria dizer onde o arquivo ficou: %+v", r.events)
	}
	os.Remove(done)
	w2 := newTest(t, dir, r, okHandler)
	w2.recoverStale()
	w2.scan()
	w2.scan()
	if r.calls["a.zpl"] != 1 {
		t.Fatalf("não deveria imprimir de novo: %v", r.calls)
	}
	bad, _ := filepath.Glob(filepath.Join(dir, ErrorDir, "*_a.zpl*"))
	if len(bad) != 2 || count(filepath.Join(dir, ProcessingDir)) != 0 { // arquivo + .erro.txt
		t.Fatalf("deveria ir para com-erro com o motivo: %v", bad)
	}
}

// O ciclo automático também trata o que sobrou em processando/ ao começar.
func TestStaleProcessingGoesToErrorOnStart(t *testing.T) {
	dir := t.TempDir()
	os.Mkdir(filepath.Join(dir, ProcessingDir), 0o755)
	os.WriteFile(filepath.Join(dir, ProcessingDir, "meio.zpl"), []byte("^XA^XZ"), 0o644)
	r := &recorder{}
	w, err := Start(dir, 20*time.Millisecond, r.handler(okHandler), r.notify)
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(150 * time.Millisecond)
	w.Stop()
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.calls) != 0 || len(r.events) != 1 || r.events[0].OK {
		t.Fatalf("não deveria imprimir: %v %+v", r.calls, r.events)
	}
	if count(filepath.Join(dir, ErrorDir)) != 2 {
		t.Fatal("deveria estar em com-erro com o motivo")
	}
}

// Nomes repetidos não sobrescrevem nada.
func TestSameNameDoesNotOverwrite(t *testing.T) {
	dir := t.TempDir()
	r := &recorder{}
	w := newTest(t, dir, r, okHandler)
	os.WriteFile(filepath.Join(dir, ProcessingDir, "a.zpl"), []byte("antigo"), 0o644)
	os.WriteFile(filepath.Join(dir, "a.zpl"), []byte("^XA^XZ"), 0o644)
	w.scan()
	w.scan()
	if r.calls["a (2).zpl"] != 1 {
		t.Fatalf("deveria imprimir com outro nome: %v", r.calls)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, ProcessingDir, "a.zpl")); string(b) != "antigo" {
		t.Fatal("arquivo que já estava lá foi sobrescrito")
	}
	os.Mkdir(filepath.Join(dir, IgnoredDir), 0o755)
	os.WriteFile(filepath.Join(dir, IgnoredDir, "b.zpl"), []byte("antigo"), 0o644)
	os.WriteFile(filepath.Join(dir, "b.zpl"), []byte("novo"), 0o644)
	if n, err := SetAside(dir); err != nil || n != 1 {
		t.Fatalf("SetAside: %d %v", n, err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, IgnoredDir, "b.zpl")); string(b) != "antigo" {
		t.Fatal("SetAside sobrescreveu um arquivo")
	}
}

// Se ignorados/ não puder ser usado, SetAside avisa (senão os arquivos seriam impressos).
func TestSetAsideReportsFailure(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, IgnoredDir), []byte("não é pasta"), 0o644)
	os.WriteFile(filepath.Join(dir, "a.zpl"), []byte("^XA^XZ"), 0o644)
	if n, err := SetAside(dir); err == nil || n != 0 {
		t.Fatalf("deveria falhar: %d %v", n, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "a.zpl")); err != nil {
		t.Fatal("o arquivo deveria continuar na pasta")
	}
}
