package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/gabrielfelizardoo/oficinazpl/internal/backup"
	"github.com/gabrielfelizardoo/oficinazpl/internal/designer"
	"github.com/gabrielfelizardoo/oficinazpl/internal/files"
	"github.com/gabrielfelizardoo/oficinazpl/internal/library"
	"github.com/gabrielfelizardoo/oficinazpl/internal/pdf"
	"github.com/gabrielfelizardoo/oficinazpl/internal/printer"
	"github.com/gabrielfelizardoo/oficinazpl/internal/render"
	"github.com/gabrielfelizardoo/oficinazpl/internal/server"
	"github.com/gabrielfelizardoo/oficinazpl/internal/sheet"
	"github.com/gabrielfelizardoo/oficinazpl/internal/store"
	"github.com/gabrielfelizardoo/oficinazpl/internal/update"
	"github.com/gabrielfelizardoo/oficinazpl/internal/watch"
	"github.com/gabrielfelizardoo/oficinazpl/internal/zpl"
)

// Version é preenchida na compilação (-ldflags "-X main.Version=...").
var Version = "dev"

type fileEntry struct {
	ID   string
	Name string
	Doc  *zpl.Document
}

type candidate struct {
	Raw      string
	WidthMM  float64
	HeightMM float64
	Columns  int
	PitchMM  float64
}

// App é a ponte entre a interface e o resto do programa.
type App struct {
	ctx        context.Context
	mu         sync.Mutex
	files      []*fileEntry
	nextID     int
	store      *store.Store
	lib        *library.Library
	settings   store.Settings
	cache      *render.Cache
	cands      map[string]candidate
	pending    []string
	sem        chan struct{}
	watcher    *watch.Watcher
	watchLog   []watch.Event
	srv        *server.Server
	pendingPDF []string
	sheet      *sheet.Table
	// printing conta impressões em andamento (a atualização espera elas terminarem).
	printing atomic.Int32
	release  *update.Release
	// bridge é a integração com sites (API em 127.0.0.1).
	bridge bridgeState
	// bprint é o modo Browser Print (portas 9100 e 9101 em 127.0.0.1).
	bprint browserPrintState
	// bkp faz as cópias de segurança (biblioteca + preferências).
	bkp *backup.Manager
	// pickedBackup é a última cópia escolhida na janela do sistema (fora da lista).
	pickedBackup string
	// pickedWatchDir é a última pasta escolhida na janela do sistema para monitorar.
	pickedWatchDir string
	// seqMu junta ler o último número de série, imprimir e gravar o novo num passo só:
	// o computador e o celular imprimindo ao mesmo tempo não repetem números.
	seqMu sync.Mutex
	// usedBefore: as preferências já existiam ao abrir (não é a primeira vez neste computador).
	usedBefore bool
}

func NewApp() *App {
	st := store.Open()
	n := runtime.NumCPU()
	if n > 4 {
		n = 4
	}
	a := &App{
		store:      st,
		usedBefore: st.HasSettings(), // antes de seedLibrary, que grava as preferências
		lib:        library.Open(st.Dir()),
		settings:   st.LoadSettings(),
		cache:      render.NewCache(400),
		cands:      map[string]candidate{},
		sem:        make(chan struct{}, n),
	}
	a.seedLibrary()
	a.bkp = backup.New(st.Dir(), Version)
	a.bkp.SetExtra(a.settings.BackupExtraDir)
	a.lib.SetOnSave(a.bkp.Changed)
	st.SetOnSave(a.bkp.Changed)
	return a
}

func (a *App) startup(ctx context.Context) {
	// A cópia do dia sai só quando a janela abre de verdade (gerar as ligações com o
	// "wails generate" também cria o App, e não pode mexer nos dados de ninguém).
	go a.bkp.EnsureDaily()
	a.mu.Lock()
	a.ctx = ctx
	pending := a.pending
	a.pending = nil
	a.mu.Unlock()
	if len(pending) > 0 {
		a.AddPaths(pending)
	}
	a.mu.Lock()
	watchOn := a.settings.WatchEnabled
	a.mu.Unlock()
	if watchOn {
		_ = a.startWatch()
	}
	a.mu.Lock()
	srvOn := a.settings.ServerEnabled
	a.mu.Unlock()
	if srvOn {
		_ = a.startServer()
	}
	a.mu.Lock()
	bridgeOn := a.settings.BridgeEnabled
	a.mu.Unlock()
	if bridgeOn {
		_ = a.startBridge()
	}
	a.mu.Lock()
	bprintOn := a.settings.BrowserPrintEnabled
	a.mu.Unlock()
	if bprintOn {
		_ = a.startBrowserPrint()
	}
}

// shutdown fecha a pasta monitorada e o servidor ao sair.
func (a *App) shutdown(ctx context.Context) {
	a.stopWatch()
	a.stopServer()
	a.stopBridge()
	a.stopBrowserPrint()
	_, _ = a.bkp.Flush() // a última alteração não espera os 2 minutos
}

// OpenFromOS recebe arquivos abertos pelo sistema (ícone do app, "Abrir com", 2ª instância).
func (a *App) OpenFromOS(paths []string) {
	var valid []string
	for _, p := range paths {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			valid = append(valid, p)
		}
	}
	if len(valid) == 0 {
		return
	}
	// PDFs são desenhados pela interface (pdf.js); os demais são lidos aqui.
	var pdfs, others []string
	for _, p := range valid {
		if strings.EqualFold(filepath.Ext(p), ".pdf") {
			pdfs = append(pdfs, p)
		} else {
			others = append(others, p)
		}
	}
	a.mu.Lock()
	if a.ctx == nil {
		a.pending = append(a.pending, others...)
		a.pendingPDF = append(a.pendingPDF, pdfs...)
		a.mu.Unlock()
		return
	}
	a.mu.Unlock()
	if len(others) > 0 {
		wruntime.EventsEmit(a.ctx, "arquivos", a.AddPaths(others))
	}
	if len(pdfs) > 0 {
		wruntime.EventsEmit(a.ctx, "pdfs", pdfs)
	}
	wruntime.WindowUnminimise(a.ctx)
	wruntime.WindowShow(a.ctx)
}

// ---------- tipos trocados com a interface ----------

type Result struct {
	OK      bool   `json:"ok"`
	Message string `json:"message"`
	ID      string `json:"id,omitempty"` // o que foi criado, quando cria algo
}

func ok(msg string, args ...any) Result { return Result{OK: true, Message: fmt.Sprintf(msg, args...)} }
func fail(msg string, args ...any) Result {
	return Result{OK: false, Message: fmt.Sprintf(msg, args...)}
}

type FileView struct {
	ID      string      `json:"id"`
	Name    string      `json:"name"`
	Labels  []zpl.Label `json:"labels"`
	Columns int         `json:"columns"`
	Rows    int         `json:"rows"`
	Units   int         `json:"units"`
	Unique  int         `json:"unique"`
	HasSize bool        `json:"hasSize"`
}

type Selection struct {
	FileID  string `json:"fileId"`
	Indices []int  `json:"indices"`
}

type JobSummary struct {
	Rows       int `json:"rows"`
	Separators int `json:"separators"`
}

// ---------- arquivos ----------

func (a *App) ChooseFiles() Result {
	paths, err := wruntime.OpenMultipleFilesDialog(a.ctx, wruntime.OpenDialogOptions{
		Title:   "Abrir etiquetas",
		Filters: []wruntime.FileFilter{{DisplayName: "Etiquetas ZPL (*.zpl, *.txt, *.prn, *.zip)", Pattern: "*.zpl;*.txt;*.prn;*.zip"}},
	})
	if err != nil {
		return fail("não consegui abrir a janela de arquivos: %v", err)
	}
	if len(paths) == 0 {
		return ok("")
	}
	return a.AddPaths(paths)
}

func (a *App) AddPaths(paths []string) Result {
	var added, skipped []string
	for _, p := range paths {
		loaded, sk := files.Load(p)
		skipped = append(skipped, sk...)
		for _, l := range loaded {
			doc := zpl.Parse(l.Text)
			a.mu.Lock()
			a.nextID++
			a.files = append(a.files, &fileEntry{ID: fmt.Sprintf("f%d", a.nextID), Name: l.Name, Doc: doc})
			a.mu.Unlock()
			added = append(added, l.Name)
		}
	}
	msg := ""
	if len(added) > 0 {
		msg = fmt.Sprintf("%d arquivo(s) aberto(s).", len(added))
	}
	if len(skipped) > 0 {
		msg = strings.TrimSpace(msg + " Não entrou: " + strings.Join(skipped, "; "))
	}
	return Result{OK: len(added) > 0, Message: msg}
}

func (a *App) Files() []FileView {
	a.mu.Lock()
	list := append([]*fileEntry(nil), a.files...)
	size := a.settings.Size()
	a.mu.Unlock()
	out := []FileView{}
	for _, f := range list {
		cols := zpl.GuessColumns(f.Doc.Labels, size)
		fv := FileView{ID: f.ID, Name: f.Name, Labels: f.Doc.Labels, Columns: cols.Count}
		if fv.Labels == nil {
			fv.Labels = []zpl.Label{}
		}
		unique := map[string]bool{}
		for _, l := range f.Doc.Labels {
			if l.WidthDots > 0 || l.HeightDots > 0 {
				fv.HasSize = true
			}
			if l.IsSeparator {
				continue
			}
			fv.Rows++
			for _, u := range zpl.Split(l.Raw, cols) {
				fv.Units++
				unique[u.Key] = true
			}
		}
		fv.Unique = len(unique)
		out = append(out, fv)
	}
	return out
}

func (a *App) RemoveFile(id string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for i, f := range a.files {
		if f.ID == id {
			a.files = append(a.files[:i], a.files[i+1:]...)
			return
		}
	}
}

func (a *App) ClearFiles() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.files = nil
}

func (a *App) file(id string) (*fileEntry, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, f := range a.files {
		if f.ID == id {
			return f, nil
		}
	}
	return nil, errors.New("arquivo não está mais aberto")
}

func (a *App) adjust() zpl.Adjust {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.settings.Adjust()
}

// ---------- miniaturas ----------

func (a *App) drawPNG(key string, req render.Request, width int) (string, error) {
	if v, found := a.cache.Get(key); found {
		return "data:image/png;base64," + base64.StdEncoding.EncodeToString(v), nil
	}
	a.sem <- struct{}{}
	defer func() { <-a.sem }()
	img, err := render.Image(req)
	if err != nil {
		return "", err
	}
	data, err := render.PNG(render.Thumbnail(img, width))
	if err != nil {
		return "", err
	}
	a.cache.Put(key, data)
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(data), nil
}

func sig(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func clampWidth(w int) int {
	if w < 120 || w > 1400 {
		return 360
	}
	return w
}

// Thumb devolve a miniatura de uma linha do arquivo (largura em pixels).
func (a *App) Thumb(fileID string, index int, width int) (string, error) {
	f, err := a.file(fileID)
	if err != nil {
		return "", err
	}
	if index < 0 || index >= len(f.Doc.Labels) {
		return "", errors.New("etiqueta inexistente")
	}
	width = clampWidth(width)
	l := f.Doc.Labels[index]
	adj := a.adjust()
	key := fmt.Sprintf("f|%s|%d|%d|%s", fileID, index, width, sig(adj))
	return a.drawPNG(key, render.Request{Preamble: f.Doc.Preamble, Raw: l.Raw, Adjust: adj, Label: l}, width)
}

// ---------- seleção, impressão, PDF e ZPL ----------

func pick(labels []zpl.Label, idx []int) []zpl.Label {
	want := map[int]bool{}
	for _, i := range idx {
		want[i] = true
	}
	var out []zpl.Label
	for _, l := range labels {
		if want[l.Index] {
			out = append(out, l)
		}
	}
	return out
}

type part struct {
	name     string
	preamble string
	items    []zpl.JobItem
	// Tamanho do rolo em que este arquivo sai (0 quando nem o arquivo nem o painel dizem).
	widthMM, heightMM float64
	cols              int
	// Tamanho que o próprio arquivo declara (^PW/^LL), para achar rolos misturados.
	declW, declH float64
}

// partSize é o tamanho de um arquivo na impressão: o do painel, se escolhido; senão o que a
// primeira etiqueta de verdade declara.
func partSize(labels []zpl.Label, adj zpl.Adjust) (float64, float64) {
	if adj.Size != nil {
		return adj.Size.WidthMM, adj.Size.HeightMM
	}
	for _, l := range labels {
		if !l.IsSeparator && l.WidthDots > 0 && l.HeightDots > 0 {
			return l.LabelSizeMM()
		}
	}
	return 0, 0
}

func partCols(adj zpl.Adjust) int {
	if adj.Size != nil && adj.Size.Columns > 1 {
		return adj.Size.Columns
	}
	return 1
}

func (a *App) buildParts(sel []Selection) ([]part, zpl.Adjust, error) {
	a.mu.Lock()
	sep := a.settings.Separator
	adj := a.settings.Adjust()
	a.mu.Unlock()
	var parts []part
	for _, s := range sel {
		f, err := a.file(s.FileID)
		if err != nil {
			continue
		}
		labels := pick(f.Doc.Labels, s.Indices)
		if len(labels) == 0 {
			continue
		}
		w, h := partSize(labels, adj)
		dw, dh := partSize(labels, zpl.Adjust{})
		items := zpl.BuildJob(labels, zpl.JobOptions{Separator: sep, Adjust: adj})
		parts = append(parts, part{name: f.Name, preamble: f.Doc.Preamble, items: items,
			widthMM: w, heightMM: h, cols: partCols(adj), declW: dw, declH: dh})
	}
	if len(parts) == 0 {
		return nil, adj, errors.New("selecione pelo menos uma etiqueta")
	}
	return parts, adj, nil
}

// Summary conta o que vai sair: linhas escolhidas e separadores adicionados.
func (a *App) Summary(sel []Selection) JobSummary {
	var s JobSummary
	parts, _, err := a.buildParts(sel)
	if err != nil {
		return s
	}
	for _, p := range parts {
		for _, it := range p.items {
			if it.Generated {
				s.Separators++
			} else {
				s.Rows++
			}
		}
	}
	return s
}

func (a *App) currentPrinter() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.settings.Printer
}

func (a *App) send(name string, data []byte, labels, copies int) error {
	a.mu.Lock()
	sep := a.settings.Separator
	a.mu.Unlock()
	return a.sendJob(name, data, labels, copies, sep)
}

// sendJob imprime e guarda no histórico como saiu (velocidade e densidade lidas do próprio
// trabalho; sep é o separador que estava valendo).
func (a *App) sendJob(name string, data []byte, labels, copies int, sep zpl.SeparatorMode) error {
	return a.sendJobTo("", name, data, labels, copies, sep)
}

// sendJobTo é sendJob numa impressora escolhida (vazio = a do app).
func (a *App) sendJobTo(printer, name string, data []byte, labels, copies int, sep zpl.SeparatorMode) error {
	q := printer
	if q == "" {
		q = a.currentPrinter()
	}
	if q == "" {
		return errors.New("escolha uma impressora")
	}
	if err := a.deliver(q, name, data); err != nil {
		return err
	}
	speed, dark := zpl.SpeedDarknessOf(string(data))
	a.store.AddHistory(store.HistoryItem{ID: newID(), Date: time.Now(), Name: name, Labels: labels, Copies: copies, Printer: q,
		Speed: speed, Darkness: dark, Separator: sep}, data)
	return nil
}

func (a *App) Print(sel []Selection, copies int) Result {
	parts, adj, err := a.buildParts(sel)
	if err != nil {
		return fail("%v", err)
	}
	if copies < 1 {
		copies = 1
	}
	total := 0
	unit := "etiqueta"
	var errs []string
	for _, p := range parts {
		data := zpl.Join(p.preamble, p.items, adj, copies)
		if err := a.send(p.name, []byte(data), len(p.items), copies); err != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", p.name, err))
			continue
		}
		total += len(p.items) * copies
		if p.cols > 1 {
			unit = "linha"
		}
	}
	if len(errs) > 0 {
		return fail("%s", strings.Join(errs, "\n"))
	}
	return ok("%s enviada%s para %s.", countText(total, unit), pluralS(total), a.currentPrinter())
}

// countText escreve "1 etiqueta" / "301 etiquetas" (ou linhas).
func countText(n int, unit string) string {
	return fmt.Sprintf("%d %s%s", n, unit, pluralS(n))
}

func pluralS(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

// queueName dá nome à impressão da fila pelo que saiu: "Caneca Azul ×1 · FRÁGIL ×300".
func (a *App) queueName(queue []QueueItem) string {
	var parts []string
	for _, q := range queue {
		if it, found := a.lib.Get(q.ID); found && q.Quantity > 0 {
			parts = append(parts, fmt.Sprintf("%s ×%d", it.Name, q.Quantity))
		}
	}
	name := strings.Join(parts, " · ")
	if r := []rune(name); len(r) > 90 {
		name = string(r[:89]) + "…"
	}
	if name == "" {
		name = "Biblioteca"
	}
	return name
}

// pdfJob é uma etiqueta a desenhar no PDF.
type pdfJob struct{ preamble, raw string }

func jobsFor(preamble string, raws []string) []pdfJob {
	jobs := make([]pdfJob, len(raws))
	for i, r := range raws {
		jobs[i] = pdfJob{preamble, r}
	}
	return jobs
}

func renderOne(preamble, raw string, adj zpl.Adjust) (image.Image, error) {
	var l zpl.Label
	if doc := zpl.Parse(raw); len(doc.Labels) > 0 {
		l = doc.Labels[0]
	}
	return render.Image(render.Request{Preamble: preamble, Raw: raw, Adjust: adj, Label: l})
}

// Quantas etiquetas são desenhadas por vez antes de ir para o arquivo.
const pdfChunk = 32

// savePDF pergunta onde salvar e grava o PDF aos poucos: desenha um lote, grava, descarta.
// A memória fica igual com 50 ou 50.000 etiquetas, e as repetidas são desenhadas uma vez só.
func (a *App) savePDF(jobs []pdfJob, adj zpl.Adjust, defaultName string) Result {
	if len(jobs) == 0 {
		return fail("nenhuma etiqueta para exportar")
	}
	a.mu.Lock()
	layout := a.settings.PDF
	a.mu.Unlock()
	path, err := wruntime.SaveFileDialog(a.ctx, wruntime.SaveDialogOptions{
		Title:           "Salvar PDF",
		DefaultFilename: defaultName,
		Filters:         []wruntime.FileFilter{{DisplayName: "PDF (*.pdf)", Pattern: "*.pdf"}},
	})
	if err != nil || path == "" {
		return ok("")
	}
	if !strings.HasSuffix(strings.ToLower(path), ".pdf") {
		path += ".pdf"
	}
	tmp := path + ".parcial"
	f, err := os.Create(tmp)
	if err != nil {
		return fail("não consegui salvar o PDF: %v", err)
	}
	abort := func(format string, args ...any) Result {
		f.Close()
		os.Remove(tmp)
		return fail(format, args...)
	}
	w, err := pdf.NewWriter(f, layout)
	if err != nil {
		return abort("%v", err)
	}
	key := func(j pdfJob) string { return j.preamble + "\x00" + j.raw }
	for start := 0; start < len(jobs); start += pdfChunk {
		chunk := jobs[start:min(start+pdfChunk, len(jobs))]
		// desenha em paralelo só o que ainda não está no PDF
		todo := map[string]pdfJob{}
		for _, j := range chunk {
			if k := key(j); !w.Has(k) {
				todo[k] = j
			}
		}
		imgs := make(map[string]image.Image, len(todo))
		var mu sync.Mutex
		var firstErr error
		var wg sync.WaitGroup
		for k, j := range todo {
			wg.Add(1)
			go func(k string, j pdfJob) {
				defer wg.Done()
				a.sem <- struct{}{}
				defer func() { <-a.sem }()
				img, err := renderOne(j.preamble, j.raw, adj)
				mu.Lock()
				defer mu.Unlock()
				if err != nil && firstErr == nil {
					firstErr = err
				}
				imgs[k] = img
			}(k, j)
		}
		wg.Wait()
		if firstErr != nil {
			return abort("não consegui desenhar as etiquetas: %v", firstErr)
		}
		for _, j := range chunk {
			if err := w.Add(key(j), imgs[key(j)]); err != nil {
				return abort("não consegui gerar o PDF: %v", err)
			}
		}
		if a.ctx != nil && len(jobs) > pdfChunk {
			wruntime.EventsEmit(a.ctx, "progresso", w.Count(), len(jobs))
		}
	}
	if err := w.Close(); err != nil {
		return abort("não consegui gerar o PDF: %v", err)
	}
	if err := f.Close(); err != nil {
		os.Remove(tmp)
		return fail("não consegui salvar o PDF: %v", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return fail("não consegui salvar o PDF: %v", err)
	}
	return ok("PDF salvo: %s (%d etiqueta(s)).", filepath.Base(path), len(jobs))
}

func (a *App) ExportPDF(sel []Selection) Result {
	parts, adj, err := a.buildParts(sel)
	if err != nil {
		return fail("%v", err)
	}
	var jobs []pdfJob
	for _, p := range parts {
		for _, it := range p.items {
			jobs = append(jobs, pdfJob{p.preamble, it.Raw})
		}
	}
	return a.savePDF(jobs, adj, "etiquetas.pdf")
}

func (a *App) saveZPL(data string, defaultName string) Result {
	path, err := wruntime.SaveFileDialog(a.ctx, wruntime.SaveDialogOptions{
		Title:           "Salvar ZPL",
		DefaultFilename: defaultName,
		Filters:         []wruntime.FileFilter{{DisplayName: "ZPL (*.zpl)", Pattern: "*.zpl"}},
	})
	if err != nil || path == "" {
		return ok("")
	}
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		return fail("não consegui salvar: %v", err)
	}
	return ok("Arquivo salvo: %s", filepath.Base(path))
}

func (a *App) ExportZPL(sel []Selection, copies int) Result {
	parts, adj, err := a.buildParts(sel)
	if err != nil {
		return fail("%v", err)
	}
	var b strings.Builder
	for _, p := range parts {
		b.WriteString(zpl.Join(p.preamble, p.items, adj, copies))
	}
	return a.saveZPL(b.String(), "etiquetas.zpl")
}

// ---------- biblioteca: salvar a partir de um arquivo ----------

type Candidate struct {
	Key          string `json:"key"`
	Name         string `json:"name"`
	Count        int    `json:"count"`
	Splittable   bool   `json:"splittable"`
	ExistingName string `json:"existingName"`
}

// Candidates lista as etiquetas diferentes das linhas escolhidas (todas, se nenhuma).
func (a *App) Candidates(fileID string, indices []int) ([]Candidate, error) {
	f, err := a.file(fileID)
	if err != nil {
		return nil, err
	}
	a.mu.Lock()
	size := a.settings.Size()
	a.mu.Unlock()
	labels := f.Doc.Labels
	if len(indices) > 0 {
		labels = pick(labels, indices)
	}
	cols := zpl.GuessColumns(f.Doc.Labels, size)
	var order []string
	byKey := map[string]*Candidate{}
	for _, l := range labels {
		if l.IsSeparator {
			continue
		}
		for _, u := range zpl.Split(l.Raw, cols) {
			if c, found := byKey[u.Key]; found {
				c.Count++
				continue
			}
			name := l.Title
			if l.SKU != "" {
				name = strings.TrimSpace(l.Title + " – " + l.SKU)
			}
			if name == "" {
				name = fmt.Sprintf("Etiqueta %d", l.Index+1)
			}
			c := &Candidate{Key: u.Key, Name: name, Count: 1, Splittable: u.Splittable}
			if ex, found := a.lib.FindByKey(u.Key); found {
				c.ExistingName = ex.Name
			}
			byKey[u.Key] = c
			order = append(order, u.Key)
			w, h := unitSize(l, cols, size, u.Splittable)
			if w <= 0 || h <= 0 {
				cw, ch := render.ContentSizeMM(u.Raw)
				if w <= 0 {
					w = roundUp(cw, 5)
				}
				if h <= 0 {
					h = roundUp(ch, 5)
				}
			}
			nc, pitch := 1, w
			if u.Splittable && cols.Count > 1 {
				nc, pitch = cols.Count, float64(cols.Pitch)/zpl.DotsPerMM
			}
			if size != nil && size.Columns > 1 && u.Splittable {
				nc, pitch = size.Columns, float64(size.PitchDots())/zpl.DotsPerMM
			}
			a.mu.Lock()
			a.cands[u.Key] = candidate{Raw: u.Raw, WidthMM: w, HeightMM: h, Columns: nc, PitchMM: pitch}
			a.mu.Unlock()
		}
	}
	out := make([]Candidate, 0, len(order))
	for _, k := range order {
		out = append(out, *byKey[k])
	}
	return out, nil
}

func unitSize(l zpl.Label, cols zpl.Columns, size *zpl.Size, split bool) (float64, float64) {
	if cols.Detected && split {
		size = nil // o tamanho escolhido era de 1 coluna, mas o arquivo é de 2: mede pela coluna
	}
	if size != nil {
		w := size.WidthMM
		if size.Columns > 1 && split {
			w = size.WidthMM/float64(size.Columns) - 2.5
		}
		return w, size.HeightMM
	}
	var w, h float64
	if l.HeightDots > 0 {
		h = float64(l.HeightDots) / zpl.DotsPerMM
	}
	if cols.Count > 1 && split {
		w = float64(cols.Pitch)/zpl.DotsPerMM - 1
	} else if l.WidthDots > 0 {
		w = float64(l.WidthDots) / zpl.DotsPerMM
	}
	return w, h
}

// roundUp arredonda para cima até o próximo múltiplo (ex.: 23,7 mm -> 25 mm).
func roundUp(v, step float64) float64 {
	if v <= 0 {
		return 0
	}
	n := float64(int(v/step + 0.999))
	return n * step
}

func itemSize(w, h float64) *zpl.Size {
	if w > 0 && h > 0 {
		return &zpl.Size{WidthMM: w, HeightMM: h, Columns: 1}
	}
	return nil
}

func (a *App) CandidateThumb(key string, width int) (string, error) {
	a.mu.Lock()
	c, found := a.cands[key]
	a.mu.Unlock()
	if !found {
		return "", errors.New("etiqueta não encontrada")
	}
	width = clampWidth(width)
	return a.drawPNG(fmt.Sprintf("c|%s|%d", key, width), render.Request{Raw: c.Raw, Adjust: zpl.Adjust{Size: itemSize(c.WidthMM, c.HeightMM)}}, width)
}

type SaveRequest struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	Tags string `json:"tags"`
}

type SaveResult struct {
	Key     string `json:"key"`
	OK      bool   `json:"ok"`
	Message string `json:"message"`
	ID      string `json:"id,omitempty"` // o que foi criado, quando cria algo
}

func (a *App) SaveCandidates(reqs []SaveRequest) []SaveResult {
	out := []SaveResult{}
	for _, r := range reqs {
		a.mu.Lock()
		c, found := a.cands[r.Key]
		a.mu.Unlock()
		if !found {
			out = append(out, SaveResult{Key: r.Key, Message: "etiqueta não encontrada"})
			continue
		}
		it, err := a.lib.Add(r.Name, []string{r.Tags}, c.Raw, c.WidthMM, c.HeightMM, c.Columns, c.PitchMM)
		if err != nil {
			out = append(out, SaveResult{Key: r.Key, Message: err.Error()})
			continue
		}
		out = append(out, SaveResult{Key: r.Key, OK: true, Message: "salva como " + it.Name})
	}
	return out
}

// ---------- biblioteca: listar, editar, excluir, exportar, imprimir ----------

type LibItem struct {
	ID        string        `json:"id"`
	Name      string        `json:"name"`
	Tags      []string      `json:"tags"`
	WidthMM   float64       `json:"widthMM"`
	HeightMM  float64       `json:"heightMM"`
	Created   string        `json:"created"`
	HasDesign bool          `json:"hasDesign"`
	Vars      designer.Info `json:"vars"`
	LastSeq   int           `json:"lastSeq"`
	Folder    string        `json:"folder"`
}

func (a *App) LibraryItems() []LibItem {
	out := []LibItem{}
	for _, it := range a.lib.Items() {
		tags := it.Tags
		if tags == nil {
			tags = []string{}
		}
		li := LibItem{ID: it.ID, Name: it.Name, Tags: tags, WidthMM: it.WidthMM, HeightMM: it.HeightMM,
			Created: it.CreatedAt.Format("02/01/2006"), Vars: designer.Info{Custom: []string{}}, LastSeq: it.LastSeq, Folder: it.Folder}
		if it.Design != nil {
			li.HasDesign = true
			li.Vars = designer.Variables(*it.Design)
		}
		out = append(out, li)
	}
	return out
}

func (a *App) LibraryTags() []string { return a.lib.Tags() }

func (a *App) LibraryThumb(id string, width int) (string, error) {
	it, found := a.lib.Get(id)
	if !found {
		return "", errors.New("etiqueta não encontrada")
	}
	width = clampWidth(width)
	raw := it.Raw
	if it.Design != nil {
		raw, _ = designer.Generate(*it.Design, designer.Sample(*it.Design, designer.Values{}))
	}
	return a.drawPNG(fmt.Sprintf("l|%s|%s|%d", it.Key, sig(it.Design), width), render.Request{Raw: raw, Adjust: zpl.Adjust{Size: itemSize(it.WidthMM, it.HeightMM)}}, width)
}

func (a *App) UpdateItem(id, name, tags string) Result {
	if err := a.lib.Update(id, name, []string{tags}); err != nil {
		return fail("%v", err)
	}
	return ok("Etiqueta atualizada.")
}

// ---------- biblioteca: editar textos ----------

// ItemFields lista os elementos da etiqueta salva (textos editáveis e códigos bloqueados).
func (a *App) ItemFields(id string) ([]zpl.EditField, error) {
	it, found := a.lib.Get(id)
	if !found {
		return nil, errors.New("etiqueta não encontrada")
	}
	pitch := it.PitchMM
	if it.Columns > 1 && pitch <= 0 {
		pitch = it.WidthMM
	}
	return zpl.ColumnFields(it.Raw, it.Columns, zpl.Dots(pitch)), nil
}

func (a *App) editedRaw(id string, values map[int]string) (library.Item, string, error) {
	it, found := a.lib.Get(id)
	if !found {
		return it, "", errors.New("etiqueta não encontrada")
	}
	raw, err := zpl.SetTexts(it.Raw, values)
	return it, raw, err
}

// PreviewEdit desenha a etiqueta com os textos novos, sem salvar.
func (a *App) PreviewEdit(id string, values map[int]string) (string, error) {
	it, raw, err := a.editedRaw(id, values)
	if err != nil {
		return "", err
	}
	a.sem <- struct{}{}
	defer func() { <-a.sem }()
	img, err := render.Image(render.Request{Raw: raw, Adjust: zpl.Adjust{Size: itemSize(it.WidthMM, it.HeightMM)}})
	if err != nil {
		return "", err
	}
	data, err := render.PNG(render.Thumbnail(img, 640))
	if err != nil {
		return "", err
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(data), nil
}

// SaveEdit grava os textos novos: na própria etiqueta ou como uma etiqueta nova (variação).
func (a *App) SaveEdit(id string, values map[int]string, name, tags string, asNew bool) Result {
	it, raw, err := a.editedRaw(id, values)
	if err != nil {
		return fail("%v", err)
	}
	if asNew {
		nw, err := a.lib.Add(name, []string{tags}, raw, it.WidthMM, it.HeightMM, it.Columns, it.PitchMM)
		if err != nil {
			return fail("%v", err)
		}
		r := ok("Nova etiqueta salva: %s", nw.Name)
		r.ID = nw.ID
		return r
	}
	if raw != it.Raw {
		if _, err := a.lib.UpdateContent(id, raw); err != nil {
			return fail("%v", err)
		}
	}
	if err := a.lib.Update(id, name, []string{tags}); err != nil {
		return fail("%v", err)
	}
	return ok("Etiqueta atualizada.")
}

func (a *App) DeleteItem(id string) Result {
	it, found := a.lib.Get(id)
	if !found {
		return fail("etiqueta não encontrada")
	}
	if err := a.lib.Delete(id); err != nil {
		return fail("%v", err)
	}
	return ok("%q foi excluída da biblioteca.", it.Name)
}

func (a *App) ExportLibrary() Result {
	path, err := wruntime.SaveFileDialog(a.ctx, wruntime.SaveDialogOptions{
		Title:           "Exportar biblioteca",
		DefaultFilename: "biblioteca-oficinazpl.json",
		Filters:         []wruntime.FileFilter{{DisplayName: "Biblioteca OficinaZPL (*.json)", Pattern: "*.json"}},
	})
	if err != nil || path == "" {
		return ok("")
	}
	n, err := a.lib.Export(path)
	if err != nil {
		return fail("não consegui exportar: %v", err)
	}
	return ok("%d etiqueta(s) exportada(s) para %s.", n, filepath.Base(path))
}

func (a *App) ImportLibrary() Result {
	path, err := wruntime.OpenFileDialog(a.ctx, wruntime.OpenDialogOptions{
		Title:   "Importar biblioteca",
		Filters: []wruntime.FileFilter{{DisplayName: "Biblioteca OficinaZPL (*.json)", Pattern: "*.json"}},
	})
	if err != nil || path == "" {
		return ok("")
	}
	if r := a.safetyCopy(backup.BeforeImport); !r.OK {
		return r
	}
	res, err := a.lib.Import(path)
	if err != nil {
		return fail("%v", err)
	}
	msg := fmt.Sprintf("%d etiqueta(s) importada(s).", res.Added)
	if len(res.Duplicates) > 0 {
		msg += " Já existiam: " + strings.Join(res.Duplicates, "; ")
	}
	return ok("%s", msg)
}

type QueueItem struct {
	ID        string            `json:"id"`
	Quantity  int               `json:"quantity"`
	Vars      map[string]string `json:"vars"`
	SeqStart  int               `json:"seqStart"`
	SeqDigits int               `json:"seqDigits"`
}

func (a *App) composeQueue(queue []QueueItem) ([]string, zpl.Adjust, int, error) {
	a.mu.Lock()
	sep := a.settings.Separator
	adj := a.settings.Adjust()
	a.mu.Unlock()
	var items []zpl.ComposeItem
	units := 0
	var first *library.Item
	for _, q := range queue {
		it, found := a.lib.Get(q.ID)
		if !found || q.Quantity <= 0 {
			continue
		}
		if first == nil {
			c := it
			first = &c
		}
		ci := zpl.ComposeItem{Raw: it.Raw, Name: it.Name, Quantity: q.Quantity}
		if it.Design != nil {
			raws, probs := designer.Batch(*it.Design, designer.Values{Vars: q.Vars, SeqStart: q.SeqStart, SeqDigits: q.SeqDigits}, q.Quantity)
			if len(probs) > 0 {
				return nil, adj, 0, fmt.Errorf("%s: %s", it.Name, probs[0].Message)
			}
			ci.Raws = raws
		}
		items = append(items, ci)
		units += q.Quantity
	}
	if len(items) == 0 {
		return nil, adj, 0, errors.New("coloque pelo menos uma etiqueta na fila, com quantidade")
	}
	if adj.Size == nil && first.Design != nil {
		sz := first.Design.Size()
		adj.Size = &sz
	}
	if adj.Size == nil {
		// Tamanho em "automático": usa o formato do rolo de onde a 1ª etiqueta veio.
		if first.WidthMM <= 0 || first.HeightMM <= 0 {
			return nil, adj, 0, errors.New("escolha o tamanho da etiqueta (o rolo que está na impressora) no painel ao lado")
		}
		cols, pitch := first.Columns, first.PitchMM
		if cols < 1 {
			cols, pitch = 1, first.WidthMM
		}
		adj.Size = &zpl.Size{WidthMM: pitch*float64(cols-1) + first.WidthMM, HeightMM: first.HeightMM, Columns: cols, PitchMM: pitch}
	}
	return zpl.Compose(items, *adj.Size, sep), adj, units, nil
}

type QueueSummary struct {
	Units int       `json:"units"`
	Rows  int       `json:"rows"`
	Error string    `json:"error"`
	Plan  PrintPlan `json:"plan"`
}

func (a *App) QueueSummary(queue []QueueItem) QueueSummary {
	rows, _, units, err := a.composeQueue(queue)
	if err != nil {
		return QueueSummary{Error: err.Error(), Plan: PrintPlan{Error: err.Error(), Printer: a.currentPrinter()}}
	}
	return QueueSummary{Units: units, Rows: len(rows), Plan: a.planQueue(queue)}
}

func rowsToItems(rows []string) []zpl.JobItem {
	items := make([]zpl.JobItem, len(rows))
	for i, r := range rows {
		items[i] = zpl.JobItem{Raw: r}
	}
	return items
}

func (a *App) PrintQueue(queue []QueueItem) Result { return a.printQueueTo(queue, "") }

// printQueueTo imprime a fila numa impressora escolhida (vazio = a do app).
func (a *App) printQueueTo(queue []QueueItem, printer string) Result {
	a.seqMu.Lock()
	defer a.seqMu.Unlock()
	return a.printQueueLocked(queue, printer)
}

// printQueueLocked é o printQueueTo para quem já segura a.seqMu.
func (a *App) printQueueLocked(queue []QueueItem, printer string) Result {
	rows, adj, units, err := a.composeQueue(queue)
	if err != nil {
		return fail("%v", err)
	}
	if printer != "" { // impressora pedida de fora: vale a calibração dela
		a.mu.Lock()
		c := a.settings.AdjustFor(printer)
		a.mu.Unlock()
		adj.UpMM, adj.RightMM = c.UpMM, c.RightMM
	}
	data := zpl.Join("", rowsToItems(rows), adj, 1)
	// No histórico conta etiquetas de verdade (como no botão), não linhas do rolo.
	a.mu.Lock()
	sep := a.settings.Separator
	a.mu.Unlock()
	if err := a.sendJobTo(printer, a.queueName(queue), []byte(data), units, 1, sep); err != nil {
		return fail("%v", err)
	}
	a.rememberSeq(queue)
	if printer == "" {
		printer = a.currentPrinter()
	}
	return ok("%s enviada%s para %s.", countText(units, "etiqueta"), pluralS(units), printer)
}

func (a *App) QueuePDF(queue []QueueItem) Result {
	rows, adj, _, err := a.composeQueue(queue)
	if err != nil {
		return fail("%v", err)
	}
	return a.savePDF(jobsFor("", rows), adj, "etiquetas.pdf")
}

func (a *App) QueueZPL(queue []QueueItem) Result {
	rows, adj, _, err := a.composeQueue(queue)
	if err != nil {
		return fail("%v", err)
	}
	return a.saveZPL(zpl.Join("", rowsToItems(rows), adj, 1), "etiquetas.zpl")
}

// ---------- ferramentas ----------

func (a *App) sendTool(name, data string) Result {
	q := a.currentPrinter()
	if q == "" {
		return fail("escolha uma impressora")
	}
	if err := a.deliver(q, name, []byte(data)); err != nil {
		return fail("%v", err)
	}
	return ok("%s enviado para %s.", name, q)
}

func (a *App) PrintTest() Result {
	adj := a.adjust()
	size := zpl.Size{WidthMM: 100, HeightMM: 150, Columns: 1}
	if adj.Size != nil {
		size = *adj.Size
	} else {
		adj.Size = &size
	}
	return a.sendTool("Teste", adj.Apply(zpl.TestLabel(size)))
}

func (a *App) FeedLabel() Result {
	return a.sendTool("Avanço", a.adjust().Apply(zpl.BlankLabel))
}

func (a *App) Calibrate() Result { return a.sendTool("Calibração", zpl.CalibrateCommand) }

// ---------- preferências e impressoras ----------

func (a *App) GetSettings() store.Settings {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.settings
}

// keepOwnedSettings mantém as preferências que só mudam pelas funções próprias de cada
// tela (rolos, pasta monitorada, servidor, sites autorizados…). A tela principal manda
// a cópia que carregou ao abrir; sem isso, mudar o separador ou a impressora apagaria,
// por exemplo, um site autorizado ou a pasta monitorada ligada depois.
func keepOwnedSettings(s *store.Settings, cur store.Settings) {
	s.Sizes, s.Calibration = cur.Sizes, cur.Calibration
	s.BackupExtraDir = cur.BackupExtraDir
	s.NetPrinters, s.Languages = cur.NetPrinters, cur.Languages
	s.WatchEnabled, s.WatchDir, s.WatchPDFPrinter = cur.WatchEnabled, cur.WatchDir, cur.WatchPDFPrinter
	s.ServerEnabled, s.ServerPort, s.ServerPIN = cur.ServerEnabled, cur.ServerPort, cur.ServerPIN
	s.BridgeEnabled, s.BridgeOrigins = cur.BridgeEnabled, cur.BridgeOrigins
	s.BrowserPrintEnabled = cur.BrowserPrintEnabled
	s.StationQty, s.UpdatesOff = cur.StationQty, cur.UpdatesOff
	s.NewsSeen = cur.NewsSeen
}

func (a *App) SaveSettings(s store.Settings) Result {
	a.mu.Lock()
	if s.Seeded < a.settings.Seeded { // a tela não conhece esse campo; não deixa as etiquetas prontas voltarem
		s.Seeded = a.settings.Seeded
	}
	keepOwnedSettings(&s, a.settings)
	s.Migrate()
	a.settings = s
	a.mu.Unlock()
	if err := a.store.SaveSettings(s); err != nil {
		return fail("não consegui salvar as preferências: %v", err)
	}
	return ok("")
}

func (a *App) Printers() []string {
	list, err := printer.List()
	if err != nil || list == nil {
		list = []string{}
	}
	a.mu.Lock()
	for _, np := range a.settings.NetPrinters {
		list = append(list, printer.NetPrefix+np.Name)
	}
	a.mu.Unlock()
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.settings.Printer == "" && len(list) > 0 {
		choice := list[0]
		for _, n := range list {
			ln := strings.ToLower(n)
			if strings.Contains(ln, "zpl") || strings.Contains(ln, "zebra") || strings.Contains(ln, "l42") || strings.Contains(ln, "elgin") {
				choice = n
				break
			}
		}
		a.settings.Printer = choice
		_ = a.store.SaveSettings(a.settings)
	}
	return list
}

// ---------- histórico ----------

type HistoryView struct {
	ID        string `json:"id"`
	Day       string `json:"day"`
	Time      string `json:"time"`
	Name      string `json:"name"`
	Labels    int    `json:"labels"`
	Copies    int    `json:"copies"`
	Printer   string `json:"printer"`
	Speed     int    `json:"speed"`
	Darkness  int    `json:"darkness"`
	Separator string `json:"separator"`
}

func (a *App) History() []HistoryView {
	out := []HistoryView{}
	now := time.Now()
	for _, h := range a.store.History() {
		day := h.Date.Format("02/01/2006")
		switch {
		case sameDay(h.Date, now):
			day = "Hoje"
		case sameDay(h.Date, now.AddDate(0, 0, -1)):
			day = "Ontem"
		}
		out = append(out, HistoryView{ID: h.ID, Day: day, Time: h.Date.Format("15:04"), Name: h.Name, Labels: h.Labels, Copies: h.Copies, Printer: h.Printer,
			Speed: h.Speed, Darkness: h.Darkness, Separator: string(h.Separator)})
	}
	return out
}

func sameDay(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}

func (a *App) Reprint(id string) Result {
	return a.ReprintWith(id, ReprintOptions{Speed: -1, Darkness: -1})
}

// ReprintOptions muda uma reimpressão. Speed e Darkness: -1 mantém como saiu da primeira vez,
// 0 deixa valer o da impressora. Separator vazio mantém.
type ReprintOptions struct {
	Speed     int    `json:"speed"`
	Darkness  int    `json:"darkness"`
	Separator string `json:"separator"`
}

// ReprintWith reimprime do histórico, com outra velocidade, densidade ou separador.
func (a *App) ReprintWith(id string, o ReprintOptions) Result {
	h, found := a.store.Find(id)
	if !found {
		return fail("impressão não encontrada no histórico")
	}
	raw, err := a.store.JobData(id)
	if err != nil {
		return fail("o conteúdo dessa impressão não está mais salvo")
	}
	data := string(raw)
	sep := h.Separator
	if o.Separator != "" && zpl.SeparatorMode(o.Separator) != h.Separator {
		sep = zpl.SeparatorMode(o.Separator)
		data = changeSeparators(data, sep)
	}
	data = zpl.SetSpeedDarkness(data, o.Speed, o.Darkness)
	if err := a.sendJob(h.Name, []byte(data), h.Labels, h.Copies, sep); err != nil {
		return fail("%v", err)
	}
	return ok("%s reimpresso em %s.", h.Name, a.currentPrinter())
}

// changeSeparators tira os separadores de um trabalho pronto e põe os do modo escolhido.
func changeSeparators(data string, sep zpl.SeparatorMode) string {
	doc := zpl.Parse(data)
	var labels []zpl.Label
	for _, l := range doc.Labels {
		if l.IsSeparator || strings.Contains(l.Raw, ">>> PROXIMO <<<") {
			continue
		}
		labels = append(labels, l)
	}
	var b strings.Builder
	if strings.TrimSpace(doc.Preamble) != "" {
		b.WriteString(doc.Preamble)
		b.WriteString("\n")
	}
	for _, it := range zpl.BuildJob(labels, zpl.JobOptions{Separator: sep, RemoveExisting: true}) {
		b.WriteString(it.Raw)
		b.WriteString("\n")
	}
	return b.String()
}

func (a *App) ClearHistory() { a.store.ClearHistory() }

func (a *App) AppVersion() string { return Version }

func newID() string { return fmt.Sprintf("%d", time.Now().UnixNano()) }

// rememberSeq guarda o último {{seq}} usado por cada etiqueta do Criador.
func (a *App) rememberSeq(queue []QueueItem) {
	for _, q := range queue {
		it, found := a.lib.Get(q.ID)
		if !found || it.Design == nil || !designer.Variables(*it.Design).UsesSeq || q.Quantity <= 0 {
			continue
		}
		a.lib.SetLastSeq(it.ID, q.SeqStart+q.Quantity-1)
	}
}

// ---------- criador de etiquetas ----------

type Box struct {
	ID string  `json:"id"`
	X  float64 `json:"x"`
	Y  float64 `json:"y"`
	W  float64 `json:"w"`
	H  float64 `json:"h"`
}

type DesignPreview struct {
	Image    string             `json:"image"`
	Boxes    []Box              `json:"boxes"`
	Problems []designer.Problem `json:"problems"`
	Vars     designer.Info      `json:"vars"`
}

// RenderDesign desenha a etiqueta do Criador e mede a área de cada elemento (para selecionar e arrastar).
func (a *App) RenderDesign(d designer.Design, v designer.Values) (DesignPreview, error) {
	out := DesignPreview{Boxes: []Box{}, Problems: []designer.Problem{}, Vars: designer.Variables(d)}
	if d.WidthMM < 5 || d.HeightMM < 5 {
		return out, errors.New("tamanho da etiqueta inválido")
	}
	sample := designer.Sample(d, v)
	raw, probs := designer.Generate(d, sample)
	out.Problems = probs
	size := d.UnitSize()
	adj := zpl.Adjust{Size: &size}
	a.sem <- struct{}{}
	img, err := render.Image(render.Request{Raw: raw, Adjust: adj})
	<-a.sem
	if err != nil {
		return out, err
	}
	data, err := render.PNG(img)
	if err != nil {
		return out, err
	}
	out.Image = "data:image/png;base64," + base64.StdEncoding.EncodeToString(data)

	boxes := make([]Box, len(d.Elements))
	var wg sync.WaitGroup
	for i, e := range d.Elements {
		wg.Add(1)
		go func(i int, e designer.Element) {
			defer wg.Done()
			a.sem <- struct{}{}
			defer func() { <-a.sem }()
			box := Box{ID: e.ID, X: e.X, Y: e.Y, W: 6, H: 4}
			one := designer.GenerateOnly(d, sample, e.ID)
			if im, err := render.Image(render.Request{Raw: one, Adjust: adj}); err == nil {
				if x, y, w, h, found := render.ContentBox(im); found {
					box = Box{ID: e.ID, X: x, Y: y, W: w, H: h}
				}
			}
			boxes[i] = box
		}(i, e)
	}
	wg.Wait()
	out.Boxes = boxes
	return out, nil
}

type SaveDesignResult struct {
	OK      bool   `json:"ok"`
	Message string `json:"message"`
	ID      string `json:"id"`
}

// SaveDesign grava a etiqueta do Criador na biblioteca (nova, ou atualizando a de id informado).
func (a *App) SaveDesign(d designer.Design, name, tags, id string) SaveDesignResult {
	if len(d.Elements) == 0 {
		return SaveDesignResult{Message: "a etiqueta está vazia"}
	}
	var it library.Item
	var err error
	if id != "" {
		it, err = a.lib.UpdateDesign(id, name, []string{tags}, d)
	} else {
		it, err = a.lib.AddDesign(name, []string{tags}, d)
	}
	if err != nil {
		return SaveDesignResult{Message: err.Error()}
	}
	return SaveDesignResult{OK: true, Message: fmt.Sprintf("Salva na biblioteca como %q.", it.Name), ID: it.ID}
}

// LibraryDesign abre uma etiqueta salva no Criador.
func (a *App) LibraryDesign(id string) (*designer.Design, error) {
	it, found := a.lib.Get(id)
	if !found {
		return nil, errors.New("etiqueta não encontrada")
	}
	if it.Design == nil {
		return nil, errors.New("esta etiqueta não foi feita no Criador; use “Editar” para trocar os textos")
	}
	return it.Design, nil
}

func (a *App) composeDesign(d designer.Design, qty int, v designer.Values) ([]string, zpl.Adjust, error) {
	if len(d.Elements) == 0 {
		return nil, zpl.Adjust{}, errors.New("a etiqueta está vazia")
	}
	raws, probs := designer.Batch(d, v, qty)
	if len(probs) > 0 {
		return nil, zpl.Adjust{}, errors.New(probs[0].Message)
	}
	a.mu.Lock()
	adj := a.settings.Adjust()
	a.mu.Unlock()
	size := d.Size()
	adj.Size = &size
	rows := zpl.Compose([]zpl.ComposeItem{{Raws: raws, Name: "Criador"}}, size, zpl.SeparatorNone)
	return rows, adj, nil
}

func (a *App) PrintDesign(d designer.Design, qty int, v designer.Values) Result {
	rows, adj, err := a.composeDesign(d, qty, v)
	if err != nil {
		return fail("%v", err)
	}
	if err := a.send("Criador", []byte(zpl.Join("", rowsToItems(rows), adj, 1)), len(rows), 1); err != nil {
		return fail("%v", err)
	}
	return ok("%d etiqueta(s) em %d linha(s) enviadas para %s.", qty, len(rows), a.currentPrinter())
}

func (a *App) DesignPDF(d designer.Design, qty int, v designer.Values) Result {
	rows, adj, err := a.composeDesign(d, qty, v)
	if err != nil {
		return fail("%v", err)
	}
	return a.savePDF(jobsFor("", rows), adj, "etiquetas.pdf")
}

func (a *App) DesignZPL(d designer.Design, qty int, v designer.Values) Result {
	rows, adj, err := a.composeDesign(d, qty, v)
	if err != nil {
		return fail("%v", err)
	}
	return a.saveZPL(zpl.Join("", rowsToItems(rows), adj, 1), "etiquetas.zpl")
}

// ---------- envio para a impressora (fila do sistema ou rede) ----------

// deliver envia os dados para a impressora, convertendo de ZPL para TSPL/EPL quando ela não fala ZPL.
func (a *App) deliver(queue, title string, data []byte) error {
	return a.deliverRoll(queue, title, data, nil)
}

// deliverRoll é o deliver para um rolo determinado (nil = o rolo escolhido no painel).
func (a *App) deliverRoll(queue, title string, data []byte, r *store.LabelSize) error {
	a.printing.Add(1)
	defer a.printing.Add(-1)
	a.mu.Lock()
	lang := a.settings.Languages[queue]
	if r == nil {
		if cur, ok := a.settings.Roll(); ok {
			r = &cur
		}
	}
	var roll *zpl.Size
	if r != nil {
		z := r.ZPL()
		roll = &z
		if r.RowGapMM > 0 {
			lang.GapMM = r.RowGapMM // o vão medido no rolo vale mais que o da impressora
		}
	}
	var np *store.NetPrinter
	if strings.HasPrefix(queue, printer.NetPrefix) {
		name := strings.TrimPrefix(queue, printer.NetPrefix)
		for _, p := range a.settings.NetPrinters {
			if p.Name == name {
				c := p
				np = &c
			}
		}
	}
	a.mu.Unlock()
	if lang.Lang == "pdf" {
		if np != nil || strings.HasPrefix(queue, printer.NetPrefix) {
			return fmt.Errorf("impressoras de rede não imprimem pelo driver; escolha ZPL, TSPL ou EPL para ela")
		}
		return printByDriver(queue, title, data)
	}
	if lang.Lang != "" && lang.Lang != "zpl" {
		conv, err := convertLanguage(data, lang, roll)
		if err != nil {
			return err
		}
		data = conv
	}
	if strings.HasPrefix(queue, printer.NetPrefix) {
		if np == nil {
			return fmt.Errorf("impressora de rede %q não está mais cadastrada", strings.TrimPrefix(queue, printer.NetPrefix))
		}
		return printer.SendTCP(np.Host, np.Port, data)
	}
	return printer.SendRaw(queue, title, data)
}

// AddNetPrinter cadastra uma impressora de rede (IP e porta, normalmente 9100).
func (a *App) AddNetPrinter(name, host string, port int) Result {
	name, host = strings.TrimSpace(name), strings.TrimSpace(host)
	if name == "" || host == "" {
		return fail("informe o nome e o IP da impressora")
	}
	if port <= 0 {
		port = 9100
	}
	if port > 65535 {
		return fail("porta inválida: %d", port)
	}
	far, err := outsideLAN(host)
	if err != nil {
		return fail("%v", err)
	}
	if far != "" && !confirmNative(a, "Impressora fora da rede local",
		fmt.Sprintf("O endereço %s fica fora da rede local (%s).\n\nAs etiquetas impressas nela, com os dados dos clientes, vão sair pela internet. Cadastrar mesmo assim?", host, far)) {
		return fail("impressora não cadastrada: o endereço fica fora da rede local")
	}
	a.mu.Lock()
	for _, p := range a.settings.NetPrinters {
		if strings.EqualFold(p.Name, name) {
			a.mu.Unlock()
			return fail("já existe uma impressora de rede chamada %q", name)
		}
	}
	a.settings.NetPrinters = append(a.settings.NetPrinters, store.NetPrinter{Name: name, Host: host, Port: port})
	a.settings.Printer = printer.NetPrefix + name
	st := a.settings
	a.mu.Unlock()
	_ = a.store.SaveSettings(st)
	return ok("Impressora de rede %q cadastrada.", name)
}

// RemoveNetPrinter apaga o cadastro de uma impressora de rede.
func (a *App) RemoveNetPrinter(name string) Result {
	a.mu.Lock()
	out := a.settings.NetPrinters[:0]
	for _, p := range a.settings.NetPrinters {
		if p.Name != name {
			out = append(out, p)
		}
	}
	a.settings.NetPrinters = out
	if a.settings.Printer == printer.NetPrefix+name {
		a.settings.Printer = ""
	}
	st := a.settings
	a.mu.Unlock()
	_ = a.store.SaveSettings(st)
	return ok("Impressora %q removida.", name)
}

// TestNetPrinter verifica se o IP e a porta respondem.
func (a *App) TestNetPrinter(host string, port int) Result {
	if err := printer.TestTCP(host, port); err != nil {
		return fail("%v", err)
	}
	return ok("A impressora respondeu.")
}

// SetPrinterLanguage define se a impressora fala ZPL, TSPL ou EPL.
func (a *App) SetPrinterLanguage(queue, lang string, invert bool, gapMM float64) Result {
	if lang != "zpl" && lang != "tspl" && lang != "epl" && lang != "pdf" {
		return fail("linguagem desconhecida")
	}
	if lang == "pdf" && strings.HasPrefix(queue, printer.NetPrefix) {
		return fail("impressoras de rede não imprimem pelo driver; escolha ZPL, TSPL ou EPL")
	}
	a.mu.Lock()
	if a.settings.Languages == nil {
		a.settings.Languages = map[string]store.PrinterLang{}
	}
	a.settings.Languages[queue] = store.PrinterLang{Lang: lang, Invert: invert, GapMM: gapMM}
	st := a.settings
	a.mu.Unlock()
	_ = a.store.SaveSettings(st)
	return ok("")
}

// PendingPDFs devolve (uma vez) os PDFs abertos junto com o app.
func (a *App) PendingPDFs() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := a.pendingPDF
	a.pendingPDF = nil
	if out == nil {
		out = []string{}
	}
	return out
}
