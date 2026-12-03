// Package watch monitora uma pasta e entrega cada arquivo novo de etiqueta para impressão.
// Usa verificação periódica (sem dependências), que funciona igual em Windows, macOS e Linux.
package watch

import (
	"fmt"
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
	DoneDir    = "impressos"
	ErrorDir   = "com-erro"
	IgnoredDir = "ignorados" // arquivos que já estavam na pasta e a pessoa mandou deixar de lado
)

// Pending lista os arquivos de etiqueta que estão na pasta agora (seriam impressos ao monitorar).
func Pending(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || strings.HasPrefix(name, ".") || !Extensions[strings.ToLower(filepath.Ext(name))] {
			continue
		}
		out = append(out, name)
	}
	return out
}

// SetAside move os arquivos pendentes para a subpasta "ignorados" (nada é apagado).
func SetAside(dir string) (int, error) {
	files := Pending(dir)
	if len(files) == 0 {
		return 0, nil
	}
	if err := os.MkdirAll(filepath.Join(dir, IgnoredDir), 0o755); err != nil {
		return 0, err
	}
	n := 0
	for _, name := range files {
		if os.Rename(filepath.Join(dir, name), filepath.Join(dir, IgnoredDir, name)) == nil {
			n++
		}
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
}

// Start começa a monitorar. notify recebe cada evento (pode ser nil).
func Start(dir string, interval time.Duration, h Handler, notify func(Event)) (*Watcher, error) {
	st, err := os.Stat(dir)
	if err != nil || !st.IsDir() {
		return nil, fmt.Errorf("a pasta %q não existe", dir)
	}
	for _, sub := range []string{DoneDir, ErrorDir} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0o755); err != nil {
			return nil, fmt.Errorf("não consegui criar a pasta %q: %v", sub, err)
		}
	}
	w := &Watcher{dir: dir, interval: interval, handle: h, notify: notify, stop: make(chan struct{}), done: make(chan struct{}), seen: map[string]int64{}}
	go w.loop()
	return w, nil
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
	t := time.NewTicker(w.interval)
	defer t.Stop()
	for {
		w.scan()
		select {
		case <-w.stop:
			return
		case <-t.C:
		}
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
		if e.IsDir() || strings.HasPrefix(name, ".") || !Extensions[strings.ToLower(filepath.Ext(name))] {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		current[name] = true
		w.mu.Lock()
		prev, known := w.seen[name]
		w.seen[name] = info.Size()
		w.mu.Unlock()
		if !known || prev != info.Size() || info.Size() == 0 {
			continue
		}
		w.process(name)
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
	w.mu.Unlock()
}

func (w *Watcher) process(name string) {
	path := filepath.Join(w.dir, name)
	msg, err := w.handle(path)
	ev := Event{Time: time.Now().Format("15:04:05"), File: name, OK: err == nil, Message: msg}
	stamp := time.Now().Format("20060102-150405")
	if err != nil {
		ev.Message = err.Error()
		dest := filepath.Join(w.dir, ErrorDir, stamp+"_"+name)
		_ = os.Rename(path, dest)
		_ = os.WriteFile(dest+".erro.txt", []byte(err.Error()+"\n"), 0o644)
	} else {
		_ = os.Rename(path, filepath.Join(w.dir, DoneDir, stamp+"_"+name))
	}
	if w.notify != nil {
		w.notify(ev)
	}
}
