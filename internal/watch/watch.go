// Package watch monitora uma pasta e entrega cada arquivo novo de etiqueta para impressão.
// Usa verificação periódica (sem dependências), que funciona igual em Windows, macOS e Linux.
//
// Cada arquivo é primeiro movido para a subpasta "processando" e só então impresso. Assim
// um arquivo nunca é impresso duas vezes: se não der para movê-lo, ele não é impresso; se
// o app fechar no meio da impressão, o que sobrou em "processando" vai para "com-erro" na
// próxima vez, sem imprimir de novo.
package watch

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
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

// Motivos para não imprimir um arquivo que já saiu da pasta (vão para com-erro).
var (
	errIncomplete = errors.New("o arquivo está incompleto (falta ^XZ na última etiqueta); nada foi impresso")
	errGrew       = errors.New("o arquivo ainda estava sendo gravado: pode ter saído só uma parte; confira antes de imprimir de novo")
)

// tailBytes é quanto do fim do arquivo é lido para ver se ele está completo.
const tailBytes = 64 << 10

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
		quem := "arquivos continuam"
		if len(failed) == 1 {
			quem = "arquivo continua"
		}
		return n, fmt.Errorf("%d %s na pasta (%s): %v", len(failed), quem, strings.Join(failed, ", "), first)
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

// incState guarda desde quando um arquivo incompleto está igual.
type incState struct {
	key   fileKey
	since time.Time
}

// blockState guarda as falhas de mover um arquivo para "processando".
type blockState struct {
	since  time.Time // primeira falha
	last   time.Time // última tentativa
	warned bool      // já avisou (uma vez só)
}

// doneState guarda o tamanho de um arquivo logo depois de impresso, até o fim da vigilância.
type doneState struct {
	name  string
	size  int64
	until time.Time
}

// Watcher verifica a pasta a cada intervalo.
type Watcher struct {
	dir      string
	interval time.Duration
	handle   Handler
	notify   func(Event)
	stop     chan struct{}
	done     chan struct{}

	// Tempos: campos (e não constantes) para os testes usarem milissegundos.
	settleAge      time.Duration // idade mínima da data de modificação antes de imprimir
	incompleteWait time.Duration // quanto espera um arquivo incompleto sem mudar
	blockWarnAfter time.Duration // falhando por este tempo, avisa uma vez
	blockSlowRetry time.Duration // depois do aviso, tenta de novo com este intervalo
	growAge        time.Duration // arquivo que cresceu entre verificações espera este tempo parado
	doneWatchFor   time.Duration // depois de impresso, o arquivo é vigiado por este tempo

	mu         sync.Mutex
	seen       map[string]fileKey     // versão vista na verificação anterior
	skipped    map[string]fileKey     // arquivos deixados de lado (já avisados), até mudarem
	blocked    map[string]*blockState // arquivos que não deu para mover para "processando"
	incomplete map[string]incState    // arquivos que parecem incompletos
	growing    map[string]time.Time   // arquivos vistos crescendo e quando mudaram por último
	doneWatch  map[string]doneState   // impressos há pouco, ainda vigiados por se continuam crescendo
	gone       bool                   // a pasta não está disponível agora
	goneWarned bool                   // já avisou que ela não está disponível
	prepErr    string                 // último erro ao preparar as subpastas depois de voltar
}

// newState monta o Watcher com os tempos de uso normal (sem começar a verificar).
func newState(dir string, interval time.Duration, h Handler, notify func(Event)) *Watcher {
	return &Watcher{dir: dir, interval: interval, handle: h, notify: notify,
		stop: make(chan struct{}), done: make(chan struct{}),
		settleAge: 3 * time.Second, incompleteWait: 60 * time.Second,
		blockWarnAfter: 10 * time.Second, blockSlowRetry: 30 * time.Second,
		growAge: 15 * time.Second, doneWatchFor: 60 * time.Second,
		seen: map[string]fileKey{}, skipped: map[string]fileKey{},
		blocked: map[string]*blockState{}, incomplete: map[string]incState{},
		growing: map[string]time.Time{}, doneWatch: map[string]doneState{}}
}

// Start começa a monitorar. Recusa pasta inexistente. notify recebe cada evento (pode ser nil).
func Start(dir string, interval time.Duration, h Handler, notify func(Event)) (*Watcher, error) {
	w, err := newWatcher(dir, interval, h, notify)
	if err != nil {
		return nil, err
	}
	go w.loop()
	return w, nil
}

// StartWaiting é como Start, mas se a pasta não estiver disponível (HD externo, rede fora do ar)
// não falha: fica tentando até ela voltar. Se ela sumir depois, também espera. Não cria a pasta.
func StartWaiting(dir string, interval time.Duration, h Handler, notify func(Event)) (*Watcher, error) {
	w := newState(dir, interval, h, notify)
	if st, err := os.Stat(dir); err == nil && st.IsDir() {
		if err := w.ensureDirs(); err != nil {
			return nil, err
		}
	} else {
		w.gone = true // o primeiro ciclo avisa
	}
	go w.loop()
	return w, nil
}

func newWatcher(dir string, interval time.Duration, h Handler, notify func(Event)) (*Watcher, error) {
	st, err := os.Stat(dir)
	if err != nil || !st.IsDir() {
		return nil, fmt.Errorf("a pasta %q não existe", dir)
	}
	w := newState(dir, interval, h, notify)
	if err := w.ensureDirs(); err != nil {
		return nil, err
	}
	return w, nil
}

// ensureDirs cria as subpastas de trabalho (nunca a pasta monitorada em si).
func (w *Watcher) ensureDirs() error {
	for _, sub := range []string{ProcessingDir, DoneDir, ErrorDir} {
		if _, err := subdir(w.dir, sub); err != nil {
			return err
		}
	}
	return nil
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

// Waiting diz se a pasta não está disponível agora e o monitor está esperando ela voltar.
func (w *Watcher) Waiting() bool {
	if w == nil {
		return false
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.gone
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

// stopping diz se o app está desligando: o scan para antes do próximo arquivo.
func (w *Watcher) stopping() bool {
	select {
	case <-w.stop:
		return true
	default:
		return false
	}
}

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
		if isSystemFile(name) {
			continue // lixo do sistema (.DS_Store, Thumbs.db): não é etiqueta, fica onde está
		}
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

// isSystemFile diz se o nome é arquivo oculto ou de sistema (não é etiqueta).
func isSystemFile(name string) bool {
	return strings.HasPrefix(name, ".") || strings.EqualFold(name, "Thumbs.db") || strings.EqualFold(name, "desktop.ini")
}

// scan processa os arquivos que não mudaram desde a verificação anterior e cuja data de
// modificação já está parada (assim não pega arquivo que ainda está sendo gravado).
func (w *Watcher) scan() {
	entries, err := os.ReadDir(w.dir)
	if err != nil {
		w.dirGone()
		return
	}
	if !w.dirBack() {
		return
	}
	w.checkDone()
	current := map[string]bool{}
	for _, e := range entries {
		if w.stopping() {
			return // o que está na pasta fica para a próxima vez
		}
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
		w.seen[name] = key
		// Visto crescendo: ainda está sendo gravado e espera mais parado. A conta é pelo relógio do
		// app, porque há cópia que mantém a data antiga do arquivo. De 0 para cheio não conta: é o
		// arquivo que foi criado vazio e gravado logo depois.
		last, grew := w.growing[name]
		if known && prev.size > 0 && (key.size > prev.size || (grew && prev != key)) {
			last, grew = time.Now(), true
			w.growing[name] = last
		}
		w.mu.Unlock()
		if !known || prev != key || key.size == 0 || !settled(key.mod, time.Now(), w.settleAge) ||
			(grew && time.Since(last) < w.growAge) {
			continue
		}
		path := filepath.Join(w.dir, name)
		var pre error
		if complete(path, name) {
			w.clearIncomplete(name)
		} else {
			if time.Since(w.incompleteSince(name, key)) < w.incompleteWait {
				continue
			}
			if !isZip(name) { // o .zip vai ao Handler, que explica o problema
				pre = errIncomplete
			}
		}
		if !w.dueToTry(name) {
			continue
		}
		if w.process(name, key, pre) {
			w.mu.Lock()
			delete(w.seen, name)
			delete(w.growing, name)
			w.mu.Unlock()
		}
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
	for name := range w.blocked {
		if !current[name] {
			delete(w.blocked, name)
		}
	}
	for name := range w.incomplete {
		if !current[name] {
			delete(w.incomplete, name)
		}
	}
	for name := range w.growing {
		if !current[name] {
			delete(w.growing, name)
		}
	}
	w.mu.Unlock()
}

// watchDone começa a vigiar um arquivo recém-impresso: se ele ainda crescer, a pessoa é avisada.
func (w *Watcher) watchDone(name, dest string) {
	st, err := os.Lstat(dest)
	if err != nil {
		return
	}
	w.mu.Lock()
	w.doneWatch[dest] = doneState{name: name, size: st.Size(), until: time.Now().Add(w.doneWatchFor)}
	w.mu.Unlock()
}

// checkDone olha os arquivos impressos há pouco. Se ainda cresceram (o programa seguiu gravando
// no mesmo arquivo), avisa uma vez. Nunca imprime de novo: só avisa.
func (w *Watcher) checkDone() {
	w.mu.Lock()
	watched := make(map[string]doneState, len(w.doneWatch))
	for p, st := range w.doneWatch {
		watched[p] = st
	}
	w.mu.Unlock()
	for dest, ds := range watched {
		st, err := os.Lstat(dest)
		if !time.Now().Before(ds.until) || err != nil || !st.Mode().IsRegular() {
			w.mu.Lock()
			delete(w.doneWatch, dest)
			w.mu.Unlock()
			continue
		}
		if st.Size() > ds.size {
			w.mu.Lock()
			delete(w.doneWatch, dest)
			w.mu.Unlock()
			w.emit(Event{Time: now(), File: ds.name, OK: false, Message: fmt.Sprintf(
				"o arquivo %s continuou sendo gravado depois de impresso: as etiquetas do fim podem não ter saído; confira", ds.name)})
		}
	}
}

// settled diz se a data de modificação já tem a idade pedida. Data do futuro, ou de mais de um
// dia atrás, não conta: vale só a comparação de tamanho e data entre verificações.
func settled(mod, t time.Time, age time.Duration) bool {
	if mod.After(t) || t.Sub(mod) > 24*time.Hour {
		return true
	}
	return t.Sub(mod) >= age
}

func isZip(name string) bool { return strings.EqualFold(filepath.Ext(name), ".zip") }

// complete diz se o arquivo parece inteiro. .zip: o archive/zip precisa abrir. Os outros
// (.zpl, .txt, .prn): depois do último ^XA tem de haver um ^XZ. Lê só o fim do arquivo e ignora
// bytes zero (arquivos em UTF-16). Se não der para ler, deixa passar: o Handler explica o erro.
func complete(path, name string) bool {
	if isZip(name) {
		zr, err := zip.OpenReader(path)
		if err != nil {
			return false
		}
		_ = zr.Close()
		return true
	}
	f, err := os.Open(path)
	if err != nil {
		return true
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return true
	}
	off := st.Size() - tailBytes
	if off < 0 {
		off = 0
	}
	buf := make([]byte, st.Size()-off)
	n, err := f.ReadAt(buf, off)
	if err != nil && !errors.Is(err, io.EOF) {
		return true
	}
	tail := bytes.ToUpper(bytes.ReplaceAll(buf[:n], []byte{0}, nil))
	xa := bytes.LastIndex(tail, []byte("^XA"))
	if xa < 0 {
		return true
	}
	return bytes.Contains(tail[xa:], []byte("^XZ"))
}

// incompleteSince devolve desde quando o arquivo está incompleto e igual (começa a contar agora,
// se ele mudou ou é a primeira vez que se vê incompleto).
func (w *Watcher) incompleteSince(name string, key fileKey) time.Time {
	w.mu.Lock()
	defer w.mu.Unlock()
	st, ok := w.incomplete[name]
	if !ok || st.key != key {
		st = incState{key: key, since: time.Now()}
		w.incomplete[name] = st
	}
	return st.since
}

func (w *Watcher) clearIncomplete(name string) {
	w.mu.Lock()
	delete(w.incomplete, name)
	w.mu.Unlock()
}

// dueToTry diz se é hora de tentar mover o arquivo de novo: em toda verificação até avisar
// da falha; depois, só a cada blockSlowRetry.
func (w *Watcher) dueToTry(name string) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	b := w.blocked[name]
	if b == nil || !b.warned {
		return true
	}
	return time.Since(b.last) >= w.blockSlowRetry
}

// noteBlocked registra uma falha de mover o arquivo; avisa uma vez, depois de blockWarnAfter.
func (w *Watcher) noteBlocked(name string, err error) {
	t := time.Now()
	w.mu.Lock()
	b := w.blocked[name]
	if b == nil {
		b = &blockState{since: t}
		w.blocked[name] = b
	}
	b.last = t
	warn := !b.warned && t.Sub(b.since) >= w.blockWarnAfter
	if warn {
		b.warned = true
	}
	w.mu.Unlock()
	if warn {
		w.emit(Event{Time: now(), File: name, OK: false, Message: fmt.Sprintf(
			"ainda não consegui mover o arquivo para a subpasta %q (%v); continuo tentando. Ele fica onde está e só é impresso depois de movido.",
			ProcessingDir, err)})
	}
}

func (w *Watcher) clearBlocked(name string) {
	w.mu.Lock()
	delete(w.blocked, name)
	w.mu.Unlock()
}

// dirGone avisa uma vez que a pasta sumiu; enquanto ela estiver assim, não faz mais nada.
func (w *Watcher) dirGone() {
	w.mu.Lock()
	if !w.gone {
		w.gone = true
		w.goneWarned = false
		w.seen = map[string]fileKey{}
		w.skipped = map[string]fileKey{}
		w.blocked = map[string]*blockState{}
		w.incomplete = map[string]incState{}
		w.growing = map[string]time.Time{}
	}
	warn := !w.goneWarned
	w.goneWarned = true
	w.mu.Unlock()
	if warn {
		w.emit(Event{Time: now(), OK: false, Message: fmt.Sprintf(
			"a pasta %q não está disponível; vou continuar assim que ela voltar", w.dir)})
	}
}

// dirBack, se a pasta voltou, cria as subpastas, tira o que ficou em "processando" e avisa.
// Devolve false se a pasta ainda não pode ser usada.
func (w *Watcher) dirBack() bool {
	w.mu.Lock()
	gone := w.gone
	w.mu.Unlock()
	if !gone {
		return true
	}
	if err := w.ensureDirs(); err != nil {
		w.mu.Lock()
		again := w.prepErr != err.Error()
		w.prepErr = err.Error()
		w.mu.Unlock()
		if again {
			w.emit(Event{Time: now(), OK: false, Message: fmt.Sprintf(
				"a pasta %q voltou, mas não consegui preparar as subpastas: %v", w.dir, err)})
		}
		return false
	}
	w.mu.Lock()
	w.gone, w.goneWarned, w.prepErr = false, false, ""
	w.mu.Unlock()
	w.recoverStale()
	w.emit(Event{Time: now(), OK: true, Message: fmt.Sprintf("a pasta %q voltou; continuo monitorando", w.dir)})
	return true
}

func (w *Watcher) skip(name string, key fileKey) {
	w.mu.Lock()
	w.skipped[name] = key
	delete(w.seen, name)
	w.mu.Unlock()
}

// process tira o arquivo da pasta e imprime. Se pre não for nil, é o motivo para não imprimir
// (o arquivo vai para com-erro mesmo assim). Devolve true se o arquivo saiu da pasta.
func (w *Watcher) process(name string, key fileKey, pre error) bool {
	claimed, err := moveInto(w.dir, filepath.Join(w.dir, name), ProcessingDir, name)
	if err != nil {
		// Sem mover não imprime: senão o mesmo arquivo sairia de novo a cada verificação.
		w.noteBlocked(name, err)
		return false
	}
	w.clearBlocked(name)
	var msg string
	if st, lerr := os.Lstat(claimed); lerr != nil || !st.Mode().IsRegular() {
		err = errors.New("não é um arquivo comum")
	} else if pre != nil {
		err = pre
	} else {
		msg, err = w.run(claimed)
		if st, lerr := os.Lstat(claimed); err == nil && lerr == nil && st.Size() > key.size {
			err = errGrew
		}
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
	case sub == DoneDir:
		w.watchDone(name, dest)
	}
	w.emit(ev)
	return true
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
