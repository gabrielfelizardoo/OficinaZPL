package watch

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// countEvents conta os eventos cuja mensagem tem o trecho pedido.
func (r *recorder) countEvents(sub string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	n := 0
	for _, e := range r.events {
		if strings.Contains(e.Message, sub) {
			n++
		}
	}
	return n
}

// calledTimes diz quantas vezes o Handler recebeu o arquivo.
func (r *recorder) calledTimes(name string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.calls[name]
}

// waitFor espera a condição (até 3 s) e falha se ela não acontecer.
func waitFor(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatal("tempo esgotado esperando a condição")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// Arquivo de data recente não é impresso até a data ficar parada (settleAge).
func TestRecentFileWaitsForAge(t *testing.T) {
	dir := t.TempDir()
	r := &recorder{}
	w := newTest(t, dir, r, okHandler)
	w.settleAge = time.Hour
	os.WriteFile(filepath.Join(dir, "a.zpl"), []byte("^XA^XZ"), 0o644)
	w.scan()
	w.scan()
	if r.calledTimes("a.zpl") != 0 {
		t.Fatal("arquivo recente não deveria sair ainda")
	}
	w.settleAge = 0
	w.scan()
	if r.calledTimes("a.zpl") != 1 {
		t.Fatalf("deveria imprimir depois da idade: %v", r.calls)
	}
}

// Data do futuro ou de mais de um dia atrás vale só a comparação entre verificações.
func TestOddModTimeOnlyComparison(t *testing.T) {
	dir := t.TempDir()
	r := &recorder{}
	w := newTest(t, dir, r, okHandler)
	w.settleAge = time.Hour
	future := filepath.Join(dir, "futuro.zpl")
	old := filepath.Join(dir, "antigo.zpl")
	os.WriteFile(future, []byte("^XA^XZ"), 0o644)
	os.WriteFile(old, []byte("^XA^XZ"), 0o644)
	os.Chtimes(future, time.Now().Add(time.Hour), time.Now().Add(time.Hour))
	os.Chtimes(old, time.Now().Add(-48*time.Hour), time.Now().Add(-48*time.Hour))
	w.scan()
	w.scan()
	if r.calledTimes("futuro.zpl") != 1 || r.calledTimes("antigo.zpl") != 1 {
		t.Fatalf("datas estranhas deveriam valer só a comparação: %v", r.calls)
	}
}

// .zpl incompleto (sem ^XZ depois do último ^XA) espera o tempo sem mudar e vai para com-erro,
// sem imprimir.
func TestIncompleteZPLGoesToErrorAfterWait(t *testing.T) {
	dir := t.TempDir()
	r := &recorder{}
	w := newTest(t, dir, r, okHandler)
	w.incompleteWait = 50 * time.Millisecond
	os.WriteFile(filepath.Join(dir, "a.zpl"), []byte("^XA^FDx^FS"), 0o644)
	w.scan()
	w.scan()
	if r.calledTimes("a.zpl") != 0 {
		t.Fatal("não deveria imprimir arquivo incompleto")
	}
	time.Sleep(60 * time.Millisecond)
	w.scan()
	if r.calledTimes("a.zpl") != 0 {
		t.Fatal("arquivo incompleto nunca deve ir para o Handler")
	}
	if len(r.events) != 1 || r.events[0].OK || !strings.Contains(r.events[0].Message, "nada foi impresso") {
		t.Fatalf("evento errado: %+v", r.events)
	}
	if count(filepath.Join(dir, ErrorDir)) != 2 { // arquivo + .erro.txt
		t.Fatal("deveria estar em com-erro")
	}
}

// Arquivo incompleto que muda reinicia a espera: quando fica completo, é impresso.
func TestIncompleteThenCompleteIsPrinted(t *testing.T) {
	dir := t.TempDir()
	r := &recorder{}
	w := newTest(t, dir, r, okHandler)
	w.incompleteWait = time.Hour
	w.growAge = 0 // o arquivo cresceu (regra nova: 15 s parado); aqui o teste quer só ver a impressão depois de completo
	file := filepath.Join(dir, "a.zpl")
	os.WriteFile(file, []byte("^XA^FDx"), 0o644)
	w.scan()
	w.scan()
	os.WriteFile(file, []byte("^XA^FDx^FS^XZ"), 0o644)
	w.scan()
	w.scan()
	if r.calledTimes("a.zpl") != 1 {
		t.Fatalf("deveria imprimir quando ficou completo: %v %+v", r.calls, r.events)
	}
}

// Arquivo que cresce durante a impressão vai para com-erro com o aviso de gravação.
func TestGrowingWhilePrintingGoesToError(t *testing.T) {
	dir := t.TempDir()
	r := &recorder{}
	w := newTest(t, dir, r, func(p string) (string, error) {
		f, err := os.OpenFile(p, os.O_WRONLY|os.O_APPEND, 0)
		if err != nil {
			return "", err
		}
		f.WriteString("^FDmais^FS")
		f.Close()
		return "impresso", nil
	})
	os.WriteFile(filepath.Join(dir, "a.zpl"), []byte("^XA^XZ"), 0o644)
	w.scan()
	w.scan()
	if len(r.events) != 1 || r.events[0].OK || !strings.Contains(r.events[0].Message, "ainda estava sendo gravado") {
		t.Fatalf("evento errado: %+v", r.events)
	}
	if count(filepath.Join(dir, ErrorDir)) != 2 || count(filepath.Join(dir, DoneDir)) != 0 {
		t.Fatal("deveria estar em com-erro, não em impressos")
	}
}

// .zip que não abre espera o tempo e depois segue para o Handler, que explica o problema.
func TestBrokenZipWaitsThenGoesToHandler(t *testing.T) {
	dir := t.TempDir()
	r := &recorder{}
	w := newTest(t, dir, r, func(p string) (string, error) {
		return "", os.ErrInvalid
	})
	w.incompleteWait = 50 * time.Millisecond
	os.WriteFile(filepath.Join(dir, "a.zip"), []byte("não é zip"), 0o644)
	w.scan()
	w.scan()
	if r.calledTimes("a.zip") != 0 {
		t.Fatal("zip que não abre deveria esperar antes")
	}
	time.Sleep(60 * time.Millisecond)
	w.scan()
	if r.calledTimes("a.zip") != 1 {
		t.Fatalf("depois da espera deveria ir ao Handler: %v", r.calls)
	}
}

// UTF-16 não é confundido com arquivo incompleto (bytes zero são ignorados).
func TestUTF16CompleteCheck(t *testing.T) {
	dir := t.TempDir()
	utf16 := func(s string) []byte {
		var b []byte
		for _, c := range []byte(s) {
			b = append(b, c, 0)
		}
		return b
	}
	full := filepath.Join(dir, "cheio.zpl")
	part := filepath.Join(dir, "parcial.zpl")
	os.WriteFile(full, utf16("^XA^FDx^FS^XZ"), 0o644)
	os.WriteFile(part, utf16("^XA^FDx"), 0o644)
	if !complete(full, "cheio.zpl") {
		t.Fatal("UTF-16 completo deveria estar completo")
	}
	if complete(part, "parcial.zpl") {
		t.Fatal("UTF-16 sem ^XZ deveria estar incompleto")
	}
}

// Só o fim do arquivo é olhado: um ^XA sem ^XZ depois, no fim, marca como incompleto mesmo
// com um arquivo grande na frente.
func TestCompleteLooksAtTheTail(t *testing.T) {
	dir := t.TempDir()
	filler := bytes.Repeat([]byte("a"), 200<<10)
	bad := filepath.Join(dir, "grande.zpl")
	os.WriteFile(bad, append(append([]byte("^XA^XZ"), filler...), []byte("^XA^FDy")...), 0o644)
	if complete(bad, "grande.zpl") {
		t.Fatal("último ^XA sem ^XZ deveria marcar incompleto")
	}
}

// Arquivos de sistema (.DS_Store, Thumbs.db, desktop.ini) que sobraram em processando/ não
// geram aviso nem são movidos; a etiqueta ao lado vai para com-erro.
func TestSystemFilesStayInProcessing(t *testing.T) {
	dir := t.TempDir()
	r := &recorder{}
	w := newTest(t, dir, r, okHandler)
	proc := filepath.Join(dir, ProcessingDir)
	for _, n := range []string{".DS_Store", "Thumbs.db", "desktop.ini", "x.zpl"} {
		os.WriteFile(filepath.Join(proc, n), []byte("^XA^XZ"), 0o644)
	}
	w.recoverStale()
	if len(r.events) != 1 || r.events[0].File != "x.zpl" {
		t.Fatalf("só x.zpl deveria gerar aviso: %+v", r.events)
	}
	for _, n := range []string{".DS_Store", "Thumbs.db", "desktop.ini"} {
		if _, err := os.Stat(filepath.Join(proc, n)); err != nil {
			t.Fatalf("%s deveria ficar em processando", n)
		}
	}
	if count(filepath.Join(dir, ErrorDir)) != 2 { // x.zpl + .erro.txt
		t.Fatal("x.zpl deveria ir para com-erro")
	}
}

// Ao desligar no meio da pasta, o arquivo que está imprimindo termina e os seguintes ficam.
func TestStopMidFolderKeepsTheRest(t *testing.T) {
	dir := t.TempDir()
	r := &recorder{}
	var w *Watcher
	w = newTest(t, dir, r, func(p string) (string, error) {
		close(w.stop) // pede para parar enquanto imprime o primeiro
		return "impresso", nil
	})
	for _, n := range []string{"a.zpl", "b.zpl", "c.zpl"} {
		os.WriteFile(filepath.Join(dir, n), []byte("^XA^XZ"), 0o644)
	}
	w.scan()
	w.scan()
	if len(r.calls) != 1 || r.calledTimes("a.zpl") != 1 {
		t.Fatalf("só o primeiro deveria ser impresso: %v", r.calls)
	}
	for _, n := range []string{"b.zpl", "c.zpl"} {
		if _, err := os.Stat(filepath.Join(dir, n)); err != nil {
			t.Fatalf("%s deveria continuar na pasta", n)
		}
	}
}

// Start continua recusando pasta inexistente.
func TestStartStillRefusesMissingFolder(t *testing.T) {
	if _, err := Start(filepath.Join(t.TempDir(), "nao-existe"), time.Hour, okHandler, nil); err == nil {
		t.Fatal("Start deveria recusar pasta inexistente")
	}
}

// StartWaiting: pasta que não existe ao começar avisa uma vez, espera, e começa quando ela volta
// (criando as subpastas). Não cria a pasta sozinho.
func TestStartWaitingBeginsWhenFolderComesBack(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "monitorada")
	r := &recorder{}
	w, err := StartWaiting(dir, 10*time.Millisecond, r.handler(okHandler), r.notify)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Stop()
	waitFor(t, func() bool { return r.countEvents("não está disponível") == 1 })
	if !w.Waiting() {
		t.Fatal("deveria estar esperando a pasta")
	}
	time.Sleep(30 * time.Millisecond)
	if _, err := os.Stat(dir); err == nil {
		t.Fatal("não deveria criar a pasta que falta")
	}
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-time.Minute)
	os.WriteFile(filepath.Join(dir, "a.zpl"), []byte("^XA^XZ"), 0o644)
	os.Chtimes(filepath.Join(dir, "a.zpl"), old, old)
	waitFor(t, func() bool { return r.calledTimes("a.zpl") == 1 })
	w.Stop()
	if w.Waiting() {
		t.Fatal("não deveria estar esperando depois que a pasta voltou")
	}
	if r.countEvents("voltou") != 1 || r.countEvents("não está disponível") != 1 {
		t.Fatalf("avisos erraram: %+v", r.events)
	}
	if count(filepath.Join(dir, DoneDir)) != 1 || count(filepath.Join(dir, ProcessingDir)) != 0 {
		t.Fatal("subpastas ou impressão no lugar errado")
	}
}

// Pasta que some no meio: avisa uma vez, não recria a pasta, e volta a monitorar quando ela volta.
func TestFolderDisappearingWarnsOnce(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "monitorada")
	os.Mkdir(dir, 0o755)
	r := &recorder{}
	w, err := StartWaiting(dir, 10*time.Millisecond, r.handler(okHandler), r.notify)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Stop()
	os.RemoveAll(dir)
	waitFor(t, func() bool { return w.Waiting() })
	time.Sleep(100 * time.Millisecond)
	if n := r.countEvents("não está disponível"); n != 1 {
		t.Fatalf("deveria avisar uma vez só, avisou %d", n)
	}
	if _, err := os.Stat(dir); err == nil {
		t.Fatal("não deveria recriar a pasta que sumiu")
	}
	os.Mkdir(dir, 0o755)
	waitFor(t, func() bool { return !w.Waiting() })
	if r.countEvents("voltou") != 1 {
		t.Fatalf("deveria avisar a volta uma vez: %+v", r.events)
	}
	if _, err := os.Stat(filepath.Join(dir, ProcessingDir)); err != nil {
		t.Fatal("subpastas deveriam ser criadas quando a pasta volta")
	}
}
