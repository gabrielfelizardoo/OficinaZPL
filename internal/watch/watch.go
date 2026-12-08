// Package watch monitora uma pasta e entrega cada arquivo novo de etiqueta para impressão.
// Usa verificação periódica (sem dependências), que funciona igual em Windows, macOS e Linux.
//
// Cada arquivo é primeiro movido para a subpasta "processando" e só então impresso. Assim
// um arquivo nunca é impresso duas vezes: se não der para movê-lo, ele não é impresso; se
// o app fechar no meio da impressão, o que sobrou em "processando" vai para "com-erro" na
// próxima vez, sem imprimir de novo.
package watch

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Extensões aceitas.
var Extensions = map[string]bool{".zpl": true, ".txt": true, ".prn": true, ".zip": true}

// Pastas criadas dentro da pasta monitorada para guardar o que já foi processado.
const (
	DoneDir       = "impressos"
	ErrorDir      = "com-erro"
	IgnoredDir    = "ignorados"   // arquivos que já estavam na pasta e a pessoa mandou deixar de lado
	ProcessingDir = "processando" // arquivo sendo impresso agora
)

// isLabelName diz se o nome é de um arquivo de etiqueta (pela extensão, sem os ocultos).
func isLabelName(name string) bool {
	return !strings.HasPrefix(name, ".") && Extensions[strings.ToLower(filepath.Ext(name))]
}

// Pending lista os arquivos de etiqueta que estão na pasta agora (seriam impressos ao monitorar).
// Só entram arquivos comuns: atalhos (links), filas e dispositivos ficam de fora.
func Pending(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if e.Type().IsRegular() && isLabelName(e.Name()) {
			out = append(out, e.Name())
		}
	}
	return out
}

// SetAside move os arquivos pendentes para a subpasta "ignorados" (nada é apagado).
// Se algum não puder ser movido, devolve erro: ele seria impresso ao ligar a pasta.
func SetAside(dir string) (int, error) {
	files := Pending(dir)
	if len(files) == 0 {
		return 0, nil
	}
	n := 0
	var failed []string
	var first error
	for _, name := range files {
		if _, err := moveInto(dir, filepath.Join(dir, name), IgnoredDir, name); err != nil {
			failed = append(failed, name)
			if first == nil {
				first = err
			}
			continue
		}
		n++
	}
	if len(failed) > 0 {
		return n, fmt.Errorf("%d arquivo(s) continuam na pasta (%s): %v", len(failed), strings.Join(failed, ", "), first)
	}
	return n, nil
}

// Handler imprime o arquivo e devolve uma mensagem para o registro.
type Handler func(path string) (string, error)

// Event é uma linha do registro da pasta monitorada.
type Event struct {
	Time    string `json:"time"`
	File    string `json:"file"`
	OK      bool   `json:"ok"`
	Message string `json:"message"`
}

// fileKey identifica uma versão do arquivo: se mudar, ele é tentado de novo.
type fileKey struct {
	size int64
	mod  time.Time
	mode fs.FileMode
}

func keyOf(info fs.FileInfo) fileKey {
	return fileKey{size: info.Size(), mod: info.ModTime(), mode: info.Mode()}
}

// Watcher verifica a pasta a cada intervalo.
type Watcher struct {
	dir      string
	interval time.Duration
	handle   Handler
	notify   func(Event)
	stop     chan struct{}
	done     chan struct{}
	mu       sync.Mutex
	seen     map[string]int64
	skipped  map[string]fileKey // arquivos deixados de lado (já avisados), até mudarem
}

// Start começa a monitorar. notify recebe cada evento (pode ser nil).
func Start(dir string, interval time.Duration, h Handler, notify func(Event)) (*Watcher, error) {
	w, err := newWatcher(dir, interval, h, notify)
	if err != nil {
		return nil, err
	}
	go w.loop()
	return w, nil
}

func newWatcher(dir string, interval time.Duration, h Handler, notify func(Event)) (*Watcher, error) {
	st, err := os.Stat(dir)
	if err != nil || !st.IsDir() {
		return nil, fmt.Errorf("a pasta %q não existe", dir)
	}
	for _, sub := range []string{ProcessingDir, DoneDir, ErrorDir} {
		if _, err := subdir(dir, sub); err != nil {
			return nil, err
		}
	}
	return &Watcher{dir: dir, interval: interval, handle: h, notify: notify,
		stop: make(chan struct{}), done: make(chan struct{}),
		seen: map[string]int64{}, skipped: map[string]fileKey{}}, nil
}

// Stop para de monitorar e espera o ciclo atual terminar.
func (w *Watcher) Stop() {
	if w == nil {
		return
	}
	select {
	case <-w.stop:
	default:
		close(w.stop)
	}
	<-w.done
}

func (w *Watcher) loop() {
	defer close(w.done)
	w.safely(w.recoverStale)
	t := time.NewTicker(w.interval)
	defer t.Stop()
	for {
		w.safely(w.scan)
		select {
		case <-w.stop:
			return
		case <-t.C:
		}
	}
}

// safely roda f sem deixar um erro inesperado derrubar o app; a pasta continua monitorada.
func (w *Watcher) safely(f func()) {
	defer func() {
		if p := recover(); p != nil {
			w.emit(Event{Time: now(), OK: false, Message: fmt.Sprintf("erro inesperado ao verificar a pasta (%v)", p)})
		}
	}()
	f()
}

func (w *Watcher) emit(ev Event) {
	if w.notify == nil {
		return
	}
	defer func() { _ = recover() }()
	w.notify(ev)
}

func now() string { return time.Now().Format("15:04:05") }

// recoverStale tira de "processando" o que ficou lá quando o app fechou no meio de uma
// impressão. Esses arquivos vão para "com-erro" sem imprimir: parte das etiquetas pode já
// ter saído, e só a pessoa sabe se deve imprimir de novo.
func (w *Watcher) recoverStale() {
	proc := filepath.Join(w.dir, ProcessingDir)
	entries, err := os.ReadDir(proc)
	if err != nil {
		return
	}
	const note = "o app fechou enquanto este arquivo era impresso; confira as etiquetas antes de imprimir de novo"
	for _, e := range entries {
		name := e.Name()
		ev := Event{Time: now(), File: name, OK: false, Message: "Não foi impresso de novo: " + note + "."}
		dest, err := moveInto(w.dir, filepath.Join(proc, name), ErrorDir, stamp()+"_"+name)
		if err != nil {
			ev.Message += fmt.Sprintf(" Ele continua em %q (%v).", ProcessingDir, err)
		} else {
			writeNote(dest, note)
		}
		w.emit(ev)
	}
}

// scan processa os arquivos cujo tamanho não mudou desde a última verificação
// (assim não pega arquivo que ainda está sendo gravado).
func (w *Watcher) scan() {
	entries, err := os.ReadDir(w.dir)
	if err != nil {
		return
	}
	current := map[string]bool{}
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !isLabelName(name) {
			continue
		}
		info, err := e.Info() // não segue atalhos
		if err != nil {
			continue
		}
		current[name] = true
		key := keyOf(info)
		w.mu.Lock()
		old, skip := w.skipped[name]
		w.mu.Unlock()
		if skip && old == key {
			continue
		}
		if !info.Mode().IsRegular() {
			w.skip(name, key)
			w.emit(Event{Time: now(), File: name, OK: false,
				Message: "Não foi impresso: não é um arquivo comum (atalho, fila ou dispositivo). Ele fica onde está."})
			continue
		}
		w.mu.Lock()
		prev, known := w.seen[name]
		w.seen[name] = info.Size()
		w.mu.Unlock()
		if !known || prev != info.Size() || info.Size() == 0 {
			continue
		}
		w.process(name, key)
		w.mu.Lock()
		delete(w.seen, name)
		w.mu.Unlock()
	}
	w.mu.Lock()
	for name := range w.seen {
		if !current[name] {
			delete(w.seen, name)
		}
	}
	for name := range w.skipped {
		if !current[name] {
			delete(w.skipped, name)
		}
	}
	w.mu.Unlock()
}

func (w *Watcher) skip(name string, key fileKey) {
	w.mu.Lock()
	w.skipped[name] = key
	delete(w.seen, name)
	w.mu.Unlock()
}

func (w *Watcher) process(name string, key fileKey) {
	claimed, err := moveInto(w.dir, filepath.Join(w.dir, name), ProcessingDir, name)
	if err != nil {
		// Sem mover não imprime: senão o mesmo arquivo sairia de novo a cada verificação.
		w.skip(name, key)
		w.emit(Event{Time: now(), File: name, OK: false, Message: fmt.Sprintf(
			"Não foi impresso: não consegui movê-lo para a subpasta %q (%v). Ele fica onde está e só é tentado de novo se for alterado.",
			ProcessingDir, err)})
		return
	}
	var msg string
	if st, lerr := os.Lstat(claimed); lerr != nil || !st.Mode().IsRegular() {
		err = errors.New("não é um arquivo comum")
	} else {
		msg, err = w.run(claimed)
	}
	ev := Event{Time: now(), File: name, OK: err == nil, Message: msg}
	sub := DoneDir
	if err != nil {
		ev.Message = err.Error()
		sub = ErrorDir
	}
	dest, merr := moveInto(w.dir, claimed, sub, stamp()+"_"+name)
	switch {
	case merr != nil:
		// Fica em "processando", que nunca é impresso.
		ev.Message += fmt.Sprintf(" (o arquivo ficou na subpasta %q: %v)", ProcessingDir, merr)
	case err != nil:
		writeNote(dest, err.Error())
	}
	w.emit(ev)
}

// run chama o Handler; se ele entrar em pânico, vira erro e o arquivo vai para "com-erro".
func (w *Watcher) run(path string) (msg string, err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("erro inesperado ao imprimir (%v)", p)
		}
	}()
	return w.handle(path)
}

func stamp() string { return time.Now().Format("20060102-150405") }

// subdir garante que dir/sub existe e é uma pasta de verdade, não um atalho para outro lugar.
func subdir(dir, sub string) (string, error) {
	p := filepath.Join(dir, sub)
	if err := os.Mkdir(p, 0o755); err != nil && !errors.Is(err, fs.ErrExist) {
		return "", fmt.Errorf("não consegui criar a pasta %q: %v", sub, err)
	}
	st, err := os.Lstat(p)
	if err != nil {
		return "", fmt.Errorf("não consegui abrir a pasta %q: %v", sub, err)
	}
	if !st.IsDir() {
		return "", fmt.Errorf("%q dentro da pasta monitorada não é uma pasta comum (é um atalho ou um arquivo); renomeie ou apague para continuar", sub)
	}
	return p, nil
}

// moveInto move src para dir/sub com o nome pedido, sem sobrescrever nada: se o nome já
// existir, acrescenta (2), (3)… antes da extensão.
func moveInto(dir, src, sub, name string) (string, error) {
	d, err := subdir(dir, sub)
	if err != nil {
		return "", err
	}
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)
	for i := 1; i <= 1000; i++ {
		dest := filepath.Join(d, name)
		if i > 1 {
			dest = filepath.Join(d, fmt.Sprintf("%s (%d)%s", base, i, ext))
		}
		if _, err := os.Lstat(dest); !errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err := os.Rename(src, dest); err != nil {
			return "", err
		}
		return dest, nil
	}
	return "", fmt.Errorf("arquivos demais com o nome %q em %q", name, sub)
}

// writeNote grava o motivo do erro ao lado do arquivo. Só cria arquivo novo: nunca escreve
// por cima de outro nem através de um atalho.
func writeNote(dest, msg string) {
	f, err := os.OpenFile(dest+".erro.txt", os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return
	}
	_, _ = f.WriteString(msg + "\n")
	_ = f.Close()
}
