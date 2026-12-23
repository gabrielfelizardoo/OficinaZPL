package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"maps"
	"math/big"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/gabrielfelizardoo/oficinazpl/internal/backup"
	"github.com/gabrielfelizardoo/oficinazpl/internal/designer"
	"github.com/gabrielfelizardoo/oficinazpl/internal/files"
	"github.com/gabrielfelizardoo/oficinazpl/internal/graphic"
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
	// updating liga durante a troca de versão: trabalho novo é recusado (ver InstallUpdate).
	updating atomic.Bool
	// srvErr é por que o servidor não abriu (vazio = ligado ou desligado de propósito).
	srvErr string
	// notices guarda os avisos da abertura até a tela pedir (StartupNotices).
	notices []Notice
}

// Notice é um aviso da abertura: ok = algo deu certo (ex.: preferências recuperadas), senão é um problema.
type Notice struct {
	OK      bool   `json:"ok"`
	Message string `json:"message"`
}

// addNotice guarda um aviso para a tela mostrar quando pedir.
func (a *App) addNotice(ok bool, msg string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.notices = append(a.notices, Notice{OK: ok, Message: msg})
}

// StartupNotices devolve uma vez só os avisos guardados ao abrir (arquivos que não entraram,
// servidor que não ligou, pasta indisponível, preferências recuperadas). Nunca nulo.
func (a *App) StartupNotices() []Notice {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := append([]Notice{}, a.notices...)
	a.notices = nil
	return out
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
	if st.Recovered != "" {
		a.notices = append(a.notices, Notice{Message: st.Recovered})
	}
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
		if r := a.AddPaths(pending); !r.OK || r.Partial {
			a.addNotice(false, r.Message)
		}
	}
	a.mu.Lock()
	watchOn := a.settings.WatchEnabled
	dir := a.settings.WatchDir
	a.mu.Unlock()
	if watchOn {
		if err := a.startWatch(); err != nil {
			a.addNotice(false, err.Error())
		} else if a.watchStatus().Waiting {
			a.addNotice(false, fmt.Sprintf("a pasta %s não está disponível agora: o app espera ela voltar.", dir))
		}
	}
	a.mu.Lock()
	srvOn := a.settings.ServerEnabled
	a.mu.Unlock()
	if srvOn {
		if err := a.startServer(); err != nil {
			a.addNotice(false, err.Error())
		}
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
	// Partial: deu certo só em parte (alguns arquivos ou impressões não saíram). Nem verde nem erro.
	Partial bool `json:"partial"`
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
		return fail("não consegui abrir a janela de arquivos: %s", errText(err))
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
			if len(doc.Labels) == 0 {
				skipped = append(skipped, l.Name+" ("+noLabelsNote(doc)+")")
				continue
			}
			a.mu.Lock()
			a.nextID++
			a.files = append(a.files, &fileEntry{ID: fmt.Sprintf("f%d", a.nextID), Name: l.Name, Doc: doc})
			a.mu.Unlock()
			added = append(added, l.Name)
		}
	}
	msg := ""
	if len(added) > 0 {
		msg = fmt.Sprintf("%d arquivo%s aberto%s.", len(added), pluralS(len(added)), pluralS(len(added)))
	}
	if len(skipped) > 0 {
		msg = strings.TrimSpace(msg + " Não entrou: " + strings.Join(skipped, "; "))
	}
	return Result{OK: len(added) > 0, Message: msg, Partial: len(added) > 0 && len(skipped) > 0}
}

// noLabelsNote diz por que o arquivo não tem etiqueta: cortado (falta o ^XZ) ou sem etiqueta.
func noLabelsNote(doc *zpl.Document) string {
	if doc.Unterminated {
		return "falta o fim da etiqueta (^XZ): o arquivo parece cortado"
	}
	return "não achei etiquetas neste arquivo"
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
	return a.drawPNG(key, render.Request{Preamble: l.Context, Raw: l.Raw, Adjust: adj, Label: l}, width)
}

// ---------- seleção, impressão, PDF e ZPL ----------

type part struct {
	name  string
	items []zpl.JobItem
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
		labels := zpl.Pick(f.Doc.Labels, s.Indices)
		if len(labels) == 0 {
			continue
		}
		w, h := partSize(labels, adj)
		dw, dh := partSize(labels, zpl.Adjust{})
		items := zpl.BuildJob(labels, zpl.JobOptions{Separator: sep, Adjust: adj})
		parts = append(parts, part{name: f.Name, items: items,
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

// printerLang diz a linguagem da impressora ("" = ZPL).
func (a *App) printerLang(queue string) string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.settings.Languages[queue].Lang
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
		return printerErr(errors.New("escolha uma impressora"))
	}
	if err := a.deliver(q, name, data); err != nil {
		return err
	}
	speed, dark := zpl.SpeedDarknessOf(string(data))
	// Com que ajuste de posição saiu: a reimpressão em outra impressora precisa dele.
	a.mu.Lock()
	cal := a.settings.AdjustFor(q)
	a.mu.Unlock()
	up, right := cal.UpMM, cal.RightMM
	a.store.AddHistory(store.HistoryItem{ID: newID(), Date: time.Now(), Name: name, Labels: labels, Copies: copies, Printer: q,
		Speed: speed, Darkness: dark, Separator: sep, UpMM: &up, RightMM: &right}, data)
	return nil
}

// maxLabels é o máximo de etiquetas (com ^PQ e cópias) de uma vez; mais que isso sai em partes.
const maxLabels = 10000 // o texto da mensagem abaixo diz o mesmo número

// labelsPerCopy conta o que uma cópia do trabalho faz a impressora soltar: cada item (separador
// incluído) vale o que o próprio ^PQ pede.
func labelsPerCopy(items []zpl.JobItem) int {
	n := 0
	for _, it := range items {
		n += zpl.Copies(it.Raw)
	}
	return n
}

// tooMany recusa o envio antes de qualquer coisa sair, se passar do limite.
func tooMany(n int) error {
	if n > maxLabels {
		return fmt.Errorf("são %d etiquetas, mais que o limite de 10.000 de cada vez: imprima em partes", n)
	}
	return nil
}

// printerError marca o erro que veio da impressora (fila do sistema ou rede): quem envia vários
// arquivos para ao primeiro desses. Erro de um arquivo só (ex.: não converte) não para os outros.
type printerError struct{ err error }

func (e *printerError) Error() string { return e.err.Error() }
func (e *printerError) Unwrap() error { return e.err }

// printerErr marca o erro da impressora (nil continua nil).
func printerErr(err error) error {
	if err == nil {
		return nil
	}
	return &printerError{err}
}

func (a *App) Print(sel []Selection, copies int) Result {
	parts, adj, err := a.buildParts(sel)
	if err != nil {
		return fail("%v", err)
	}
	if copies < 1 {
		copies = 1
	}
	all := 0
	for _, p := range parts {
		all += labelsPerCopy(p.items) * copies
	}
	if err := tooMany(all); err != nil {
		return fail("%v", err)
	}
	total := 0
	unit := "etiqueta"
	var done, failed []string
	stopped := false
	for _, p := range parts {
		if stopped {
			failed = append(failed, fmt.Sprintf("“%s” não foi enviado.", p.name))
			continue
		}
		data := zpl.Join(p.items, adj, copies)
		per := labelsPerCopy(p.items)
		if err := a.send(p.name, []byte(data), per, copies); err != nil {
			failed = append(failed, fmt.Sprintf("“%s” não: %s.", p.name, strings.TrimSuffix(err.Error(), ".")))
			var pe *printerError
			stopped = errors.As(err, &pe) // a impressora parou: os seguintes não vão
			continue
		}
		n := per * copies
		total += n
		pu := "etiqueta"
		if p.cols > 1 {
			unit, pu = "linha", "linha"
		}
		done = append(done, fmt.Sprintf("“%s” foi impresso (%s).", p.name, countText(n, pu)))
	}
	switch {
	case len(failed) == 0:
		return ok("%s enviada%s para %s.", countText(total, unit), pluralS(total), a.currentPrinter())
	case len(done) == 0:
		return fail("%s", strings.Join(failed, " "))
	}
	// Saiu em parte: não manda de novo o que já saiu.
	return Result{OK: false, Partial: true, Message: strings.Join(append(done, failed...), " ") + " Não mande de novo o que já saiu."}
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

// plural escolhe a palavra pelo número: 1 pede a forma no singular, o resto, no plural.
func plural(n int, um, varios string) string {
	if n == 1 {
		return um
	}
	return varios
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

// pagesFor põe cada etiqueta do PDF tantas vezes quanto o ^PQ dela pede (o PDF não tem ^PQ).
func pagesFor(jobs []pdfJob) []pdfJob {
	var pages []pdfJob
	for _, j := range jobs {
		for k := 0; k < zpl.Copies(j.raw); k++ {
			pages = append(pages, j)
		}
	}
	return pages
}

// Quantas etiquetas são desenhadas por vez antes de ir para o arquivo.
const pdfChunk = 32

// savePDF pergunta onde salvar e grava o PDF aos poucos: desenha um lote, grava, descarta.
// A memória fica igual com 50 ou 50.000 etiquetas, e as repetidas são desenhadas uma vez só.
func (a *App) savePDF(jobs []pdfJob, adj zpl.Adjust, defaultName string) Result {
	if len(jobs) == 0 {
		return fail("nenhuma etiqueta para exportar")
	}
	for i, j := range jobs {
		if err := notDrawable(i+1, j.preamble+j.raw, "no PDF", ""); err != nil {
			return fail("%v", err)
		}
	}
	total := 0
	for _, j := range jobs { // conta antes de repetir: um ^PQ enorme não pode ocupar a memória
		total += zpl.Copies(j.raw)
	}
	if err := tooMany(total); err != nil {
		return fail("%v", err)
	}
	jobs = pagesFor(jobs)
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
		return fail("não consegui salvar o PDF: %s", errText(err))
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
		return fail("não consegui salvar o PDF: %s", errText(err))
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return fail("não consegui salvar o PDF: %s", errText(err))
	}
	return ok("PDF salvo: %s (%s).", filepath.Base(path), countText(len(jobs), "etiqueta"))
}

func (a *App) ExportPDF(sel []Selection) Result {
	parts, adj, err := a.buildParts(sel)
	if err != nil {
		return fail("%v", err)
	}
	var jobs []pdfJob
	for _, p := range parts {
		for _, it := range p.items {
			jobs = append(jobs, pdfJob{it.Context, it.Raw})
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
		return fail("não consegui salvar: %s", errText(err))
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
		b.WriteString(zpl.Join(p.items, adj, copies))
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
	// Warning diz o que ficou de fora da etiqueta salva (ex.: imagem gravada na impressora).
	Warning string `json:"warning"`
}

// recordedWarning avisa que a etiqueta usa algo que só existe dentro da impressora.
const recordedWarning = "usa uma imagem ou um modelo gravado na impressora: só sai certo em impressora que já o tenha, e a prévia não mostra"

// printerRefRe acha o que ainda aponta para a impressora (^XG, ^IM, ^IL, ^XF) depois de tudo que
// o arquivo define ter entrado na etiqueta.
var printerRefRe = regexp.MustCompile(`(?i)\^(?:XG|IM|IL|XF)`)

// maxInlineSide limita o lado, em pontos, de um gráfico ampliado desenhado para guardar.
const maxInlineSide = 3000

// selfContained devolve a etiqueta como ela se salva sozinha na Biblioteca: modelos (^XF) e
// gráficos ampliados (^XG) que estão fora dela entram no próprio texto. O aviso sai se sobrou
// algo que só existe na impressora. drawn guarda os gráficos já desenhados nesta chamada.
func selfContained(l zpl.Label, drawn map[zpl.Graphic]string) (string, string) {
	raw := zpl.ExpandFormats(l.Raw, l.Context)
	raw = zpl.InlineGraphics(raw, l.Context)
	raw = zpl.MagnifyGraphics(raw, l.Context, func(g zpl.Graphic) (string, bool) {
		if out, ok := drawn[g]; ok {
			return out, out != ""
		}
		out, ok := drawGraphic(g)
		drawn[g] = out
		return out, ok
	})
	if printerRefRe.MatchString(raw) {
		return raw, recordedWarning
	}
	return raw, ""
}

// drawGraphic desenha um ^XG ampliado como a prévia faz e devolve o desenho como ^GFA, no tamanho
// inteiro do gráfico (com ^FT a posição conta da borda de baixo). ok=false se não há o que desenhar.
func drawGraphic(g zpl.Graphic) (string, bool) {
	w, h := g.W*g.MX, g.H*g.MY
	if w < 1 || h < 1 || w > maxInlineSide || h > maxInlineSide {
		return "", false
	}
	raw := fmt.Sprintf("^XA^FO0,0^XG%s,%d,%d^FS^XZ", zpl.GraphicName, g.MX, g.MY)
	size := &zpl.Size{WidthMM: float64(w) / zpl.DotsPerMM, HeightMM: float64(h) / zpl.DotsPerMM, Columns: 1}
	img, err := render.Image(render.Request{Preamble: g.Def, Raw: raw, Adjust: zpl.Adjust{Size: size}})
	if err != nil {
		return "", false
	}
	m := graphic.ToMono(img, 0, false)
	out := graphic.NewMono(w, h)
	for y := 0; y < min(h, m.H); y++ {
		for x := 0; x < min(w, m.W); x++ {
			if m.At(x, y) {
				out.Set(x, y, true)
			}
		}
	}
	return graphic.GFA(out), true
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
	// a etiqueta pronta (modelo e gráficos dentro do texto) é a que mede as colunas e se separa
	ready := make([]zpl.Label, len(f.Doc.Labels))
	warnings := map[int]string{}
	drawn := map[zpl.Graphic]string{}
	for i, l := range f.Doc.Labels {
		if !l.IsSeparator {
			var warn string
			l.Raw, warn = selfContained(l, drawn)
			if warn != "" {
				warnings[l.Index] = warn
			}
		}
		ready[i] = l
	}
	cols := zpl.GuessColumns(ready, size)
	labels := ready
	if len(indices) > 0 {
		labels = zpl.Pick(ready, indices)
	}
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
			c := &Candidate{Key: u.Key, Name: name, Count: 1, Splittable: u.Splittable, Warning: warnings[l.Index]}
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
			w = size.LabelWidthMM() // largura de uma coluna, descontando o pitch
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
	return ok("%d etiqueta%s exportada%s para %s.", n, pluralS(n), pluralS(n), filepath.Base(path))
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
	msg := fmt.Sprintf("%d etiqueta%s importada%s.", res.Added, pluralS(res.Added), pluralS(res.Added))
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
	// SeqSet: SeqStart foi escolhido de propósito, inclusive 0. Sem isso, a Estação lê 0 como
	// "continuar de onde parou".
	SeqSet bool `json:"seqSet,omitempty"`
}

// composeQueue monta as linhas do rolo da fila. Com sample (resumo e prévia), variável sem
// valor ganha exemplo e um impedimento que vem só do exemplo não trava; sem sample (imprimir,
// PDF, ZPL) tudo precisa dos valores de verdade.
func (a *App) composeQueue(queue []QueueItem, sample bool) ([]string, zpl.Adjust, int, error) {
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
			vals := designer.Values{Vars: q.Vars, SeqStart: q.SeqStart, SeqDigits: q.SeqDigits}
			invented := false
			if sample {
				vals, invented = designer.SampleOnly(*it.Design, vals)
			}
			raws, probs := designer.Batch(*it.Design, vals, q.Quantity)
			if len(probs) > 0 {
				// quantidade acima do limite é sempre erro; só o exemplo não trava
				if !invented || q.Quantity > designer.MaxBatch {
					return nil, adj, 0, fmt.Errorf("%s: %s", it.Name, probs[0].Message)
				}
				raws = sampleRaws(*it.Design, vals, q.Quantity)
			}
			ci.Raws = raws
			for _, r := range raws {
				units += zpl.Copies(r)
			}
		} else {
			units += q.Quantity * zpl.Copies(it.Raw)
		}
		items = append(items, ci)
	}
	if len(items) == 0 {
		return nil, adj, 0, errors.New("coloque pelo menos uma etiqueta na fila, com quantidade")
	}
	if err := tooMany(units); err != nil {
		return nil, adj, 0, err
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

// sampleRaws gera as etiquetas mesmo com impedimentos, para o resumo e a prévia. Nunca vai
// para a impressora: o valor que falta é de exemplo.
func sampleRaws(d designer.Design, v designer.Values, qty int) []string {
	out := make([]string, qty)
	for i := range out {
		v.Index = i
		out[i], _ = designer.Generate(d, v)
	}
	return out
}

func (a *App) QueueSummary(queue []QueueItem) QueueSummary {
	rows, _, units, err := a.composeQueue(queue, true)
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
	rows, adj, units, err := a.composeQueue(queue, false)
	if err != nil {
		return fail("%v", err)
	}
	if printer != "" { // impressora pedida de fora: vale a calibração dela
		a.mu.Lock()
		c := a.settings.AdjustFor(printer)
		a.mu.Unlock()
		adj.UpMM, adj.RightMM = c.UpMM, c.RightMM
	}
	data := zpl.Join(rowsToItems(rows), adj, 1)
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
	rows, adj, _, err := a.composeQueue(queue, false)
	if err != nil {
		return fail("%v", err)
	}
	return a.savePDF(jobsFor("", rows), adj, "etiquetas.pdf")
}

func (a *App) QueueZPL(queue []QueueItem) Result {
	rows, adj, _, err := a.composeQueue(queue, false)
	if err != nil {
		return fail("%v", err)
	}
	return a.saveZPL(zpl.Join(rowsToItems(rows), adj, 1), "etiquetas.zpl")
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
	labels, copies := h.Labels, h.Copies
	if o.Separator != "" && zpl.SeparatorMode(o.Separator) != h.Separator {
		sep = zpl.SeparatorMode(o.Separator)
		// As etiquetas e as cópias contam de novo: o separador novo muda quantos grupos saem.
		data, labels, copies = changeSeparatorsN(data, sep, h.Copies)
	}
	// Com outro ajuste de posição (outra impressora ou calibração), o trabalho anda junto:
	// o que já está no trabalho é o ajuste de quando saiu (impressões antigas: o da impressora original).
	cur := a.currentPrinter()
	a.mu.Lock()
	now := a.settings.AdjustFor(cur)
	was := a.settings.AdjustFor(h.Printer)
	a.mu.Unlock()
	if h.UpMM != nil && h.RightMM != nil {
		was.UpMM, was.RightMM = *h.UpMM, *h.RightMM
	}
	if dLT, dLS := zpl.Dots(was.UpMM)-zpl.Dots(now.UpMM), zpl.Dots(was.RightMM)-zpl.Dots(now.RightMM); dLT != 0 || dLS != 0 {
		data = zpl.ShiftJob(data, dLT, dLS)
	}
	data = zpl.SetSpeedDarkness(data, o.Speed, o.Darkness)
	if err := a.sendJob(h.Name, []byte(data), labels, copies, sep); err != nil {
		return fail("%v", err)
	}
	return ok("%s reimpresso em %s.", h.Name, a.currentPrinter())
}

// changeSeparators tira os separadores de um trabalho pronto e põe os do modo escolhido (uma cópia).
func changeSeparators(data string, sep zpl.SeparatorMode) string {
	out, _, _ := changeSeparatorsN(data, sep, 1)
	return out
}

// changeSeparatorsN é o changeSeparators para um trabalho com copies cópias. Só uma cópia entra
// nos grupos e na conta; o trabalho sai com as mesmas cópias. Devolve o trabalho, as etiquetas de
// uma cópia (o que conta no histórico) e as cópias.
func changeSeparatorsN(data string, sep zpl.SeparatorMode, copies int) (string, int, int) {
	doc := zpl.Parse(data)
	// Os separadores antigos saem no BuildJob. Os de texto (">>> PROXIMO") têm conteúdo, então
	// são marcados aqui: eles também dizem onde um produto termina e o outro começa.
	labels := doc.Labels
	for i := range labels {
		if strings.Contains(labels[i].Raw, ">>> PROXIMO <<<") {
			labels[i].IsSeparator = true
		}
	}
	n := copies
	if n < 1 || len(labels) == 0 || len(labels)%n != 0 {
		n = 1 // não bate certo (ou sem etiqueta): trabalha com o trabalho inteiro, como ele veio
	}
	if n > 1 {
		// Uma cópia só: o texto que separava a 1ª cópia da 2ª fecha a 1ª.
		per := len(labels) / n
		labels[per-1].After = zpl.JoinText(labels[per-1].After, labels[per].Before)
		labels = labels[:per]
	}
	regroup(labels)
	items := zpl.BuildJob(labels, zpl.JobOptions{Separator: sep, RemoveExisting: true})
	return zpl.Join(items, zpl.Adjust{}, n), labelsPerCopy(items), n
}

// regroup põe os grupos de um trabalho que vai trocar de separador. Se o trabalho tinha separadores,
// o grupo é o que fica entre eles. Se não tinha, etiquetas iguais em sequência são o mesmo produto,
// e também as numeradas (001, 002, 003…): ver nextInSeries.
func regroup(labels []zpl.Label) {
	hasSep := false
	for _, l := range labels {
		hasSep = hasSep || l.IsSeparator
	}
	g, prev, fresh := -1, "", true
	for i := range labels {
		l := &labels[i]
		if l.IsSeparator {
			l.Group = -1
			fresh = true
			continue
		}
		raw := l.Context + strings.TrimRight(l.Raw, "\r\n")
		switch {
		case hasSep && fresh, !hasSep && (g < 0 || !nextInSeries(prev, raw)):
			g++
		}
		fresh, prev = false, raw
		l.Group = g
	}
}

var digitsRe = regexp.MustCompile(`[0-9]+`)

// nextInSeries diz se b é a mesma etiqueta que a, ou a seguinte de uma numeração: só mudam
// números, e cada um que muda aumenta exatamente 1. Produtos diferentes (SKU 1001 e 2050, com
// códigos de barras diferentes) não passam.
func nextInSeries(a, b string) bool {
	if a == b {
		return true
	}
	if digitsRe.ReplaceAllString(a, "#") != digitsRe.ReplaceAllString(b, "#") {
		return false
	}
	x, y := digitsRe.FindAllString(a, -1), digitsRe.FindAllString(b, -1)
	for i := range x {
		if x[i] == y[i] {
			continue
		}
		p, ok1 := new(big.Int).SetString(x[i], 10)
		q, ok2 := new(big.Int).SetString(y[i], 10)
		if !ok1 || !ok2 || p.Add(p, big.NewInt(1)).Cmp(q) != 0 {
			return false
		}
	}
	return true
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
	out.Problems = append(probs, designer.Warnings(d, sample)...)
	size := d.UnitSize()
	adj := zpl.Adjust{Size: &size}
	img, err := a.renderOne(render.Request{Raw: raw, Adjust: adj})
	if err != nil {
		return out, err
	}
	data, err := render.PNG(img)
	if err != nil {
		return out, err
	}
	out.Image = "data:image/png;base64," + base64.StdEncoding.EncodeToString(data)

	boxes := make([]Box, len(d.Elements))
	bounds := make([][]designer.Problem, len(d.Elements))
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
			// só o que encosta na borda (ou começa antes dela) é medido de novo num quadro maior
			if e.X < 0 || e.Y < 0 || box.X+box.W >= d.WidthMM-0.5 || box.Y+box.H >= d.HeightMM-0.5 {
				bounds[i], box = edgeCheck(d, sample, e, box)
			}
			boxes[i] = box
		}(i, e)
	}
	wg.Wait()
	out.Boxes = boxes
	for _, ps := range bounds {
		out.Problems = append(out.Problems, ps...)
	}
	return out, nil
}

// edgeCheck mede o elemento num quadro 60 mm maior que a etiqueta, para achar o que passa da
// borda. Devolve os avisos (Warning = true) e a caixa que a tela recebe: só a parte dentro da
// etiqueta, ou uma caixa mínima na borda se o elemento está todo fora.
func edgeCheck(d designer.Design, sample designer.Values, e designer.Element, box Box) ([]designer.Problem, Box) {
	const extra = 60 // mm a mais de cada lado
	big := zpl.Size{WidthMM: d.WidthMM + extra, HeightMM: d.HeightMM + extra, Columns: 1}
	// O elemento é o mesmo (um texto que quebra na borda continua quebrando lá): só o quadro cresce.
	raw := strings.Replace(designer.GenerateOnly(d, sample, e.ID),
		fmt.Sprintf("^PW%d^LL%d", zpl.Dots(d.WidthMM), zpl.Dots(d.HeightMM)),
		fmt.Sprintf("^PW%d^LL%d", zpl.Dots(big.WidthMM), zpl.Dots(big.HeightMM)), 1)
	im, err := render.Image(render.Request{Raw: raw, Adjust: zpl.Adjust{Size: &big}})
	if err != nil {
		return nil, box
	}
	x, y, w, h, found := render.ContentBox(im)
	if !found {
		return nil, box
	}
	label := d.ElementLabel(e.ID)
	var out []designer.Problem
	warn := func(msg string) {
		out = append(out, designer.Problem{ElementID: e.ID, Warning: true, Message: label + " " + msg + ": vai sair cortado"})
	}
	if right := x + w - d.WidthMM; right > 0.5 {
		warn("passa " + zpl.FormatMM(right) + " mm da borda direita")
	}
	if below := y + h - d.HeightMM; below > 0.5 {
		warn("passa " + zpl.FormatMM(below) + " mm da borda de baixo")
	}
	if e.X < 0 {
		warn("começa " + zpl.FormatMM(-e.X) + " mm antes da borda esquerda")
	}
	if e.Y < 0 {
		warn("começa " + zpl.FormatMM(-e.Y) + " mm antes da borda de cima")
	}
	// a parte dentro da etiqueta; se não sobra nada, uma caixa mínima encostada na borda
	x0, y0 := max(x, 0), max(y, 0)
	x1, y1 := min(x+w, d.WidthMM), min(y+h, d.HeightMM)
	if x1 > x0 && y1 > y0 {
		return out, Box{ID: e.ID, X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
	}
	return out, Box{ID: e.ID, X: min(max(x0, 0), max(d.WidthMM-6, 0)), Y: min(max(y0, 0), max(d.HeightMM-4, 0)), W: 6, H: 4}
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
	if err := tooMany(qty); err != nil {
		return fail("%v", err)
	}
	// junta a leitura do número com a impressão e a gravação do último (ver seqMu)
	a.seqMu.Lock()
	defer a.seqMu.Unlock()
	rows, adj, err := a.composeDesign(d, qty, v)
	if err != nil {
		return fail("%v", err)
	}
	if err := a.send("Criador", []byte(zpl.Join(rowsToItems(rows), adj, 1)), qty, 1); err != nil {
		return fail("%v%s", err, seqFailNote(err, d))
	}
	a.rememberItemSeq(v.ItemID, d, v.SeqStart, qty)
	return ok("%s em %s enviada%s para %s.", countText(qty, "etiqueta"), countText(len(rows), "linha"), pluralS(qty), a.currentPrinter())
}

// seqFailNote lembra de conferir a numeração quando a impressora falhou no meio de um trabalho
// numerado. Erro de antes do envio (nada saiu) não precisa do lembrete.
func seqFailNote(err error, d designer.Design) string {
	var pe *printerError
	if !errors.As(err, &pe) || !designer.Variables(d).UsesSeq {
		return ""
	}
	return " (o último número não foi guardado: confira o que saiu antes de imprimir de novo)"
}

// rememberItemSeq guarda o último {{seq}} de uma etiqueta da Biblioteca, depois de sair com
// sucesso. Não faz nada se a etiqueta não é salva (itemID vazio) ou não usa numeração.
// Quem chama segura a.seqMu.
func (a *App) rememberItemSeq(itemID string, d designer.Design, start, qty int) {
	if itemID == "" || qty < 1 || !designer.Variables(d).UsesSeq {
		return
	}
	a.lib.SetLastSeq(itemID, start+qty-1)
}

// ResetSeq recomeça a numeração da etiqueta: a próxima impressão usa o número 1.
func (a *App) ResetSeq(id string) Result {
	a.seqMu.Lock()
	defer a.seqMu.Unlock()
	if err := a.lib.ResetSeq(id, 0); err != nil {
		return fail("%v", err)
	}
	return ok("A numeração recomeça do 1.")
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
	return a.saveZPL(zpl.Join(rowsToItems(rows), adj, 1), "etiquetas.zpl")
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
	// conferido depois de contar: a troca espera quem já passou por aqui (ver InstallUpdate)
	if a.updating.Load() {
		return errors.New("o app está se atualizando; tente de novo quando ele abrir")
	}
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
	}
	sizes := append([]store.LabelSize(nil), a.settings.Sizes...)
	if a.settings.Sizes == nil {
		sizes = store.DefaultSizes()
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
	if lang.Lang == "tspl" || lang.Lang == "epl" { // as outras não usam o vão
		lang.GapMM = rowGapFor(lang.GapMM, r, sizes, data)
	}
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
			return printerErr(fmt.Errorf("impressora de rede %q não está mais cadastrada", strings.TrimPrefix(queue, printer.NetPrefix)))
		}
		return printerErr(printer.SendTCP(np.Host, np.Port, data))
	}
	return printerErr(printer.SendRaw(queue, title, data))
}

// rowGapFor escolhe o vão entre etiquetas: o do rolo vale só se o rolo tem o tamanho do trabalho
// (pela primeira etiqueta que declara tamanho); senão, um rolo cadastrado com esse tamanho; senão
// fica o vão da impressora. Trabalho sem tamanho declarado usa o rolo escolhido.
func rowGapFor(printerGap float64, panel *store.LabelSize, sizes []store.LabelSize, data []byte) float64 {
	w, h := firstLabelSize(data)
	if w <= 0 {
		if panel != nil && panel.RowGapMM > 0 {
			return panel.RowGapMM
		}
		return printerGap
	}
	fits := func(l store.LabelSize) bool {
		z := l.ZPL()
		return sameSize(z.WidthMM, z.HeightMM, w, h)
	}
	if panel != nil && fits(*panel) && panel.RowGapMM > 0 {
		return panel.RowGapMM
	}
	for _, l := range sizes {
		if fits(l) && l.RowGapMM > 0 {
			return l.RowGapMM
		}
	}
	return printerGap
}

// firstLabelSize é o tamanho declarado pela primeira etiqueta do trabalho (0, 0 se não declara).
func firstLabelSize(data []byte) (float64, float64) {
	for _, l := range zpl.Parse(string(data)).Labels {
		if !l.IsSeparator && declaresSize(l) {
			return l.LabelSizeMM()
		}
	}
	return 0, 0
}

// AddNetPrinter cadastra uma impressora de rede (IP e porta, normalmente 9100).
func (a *App) AddNetPrinter(name, host string, port int) Result {
	name = strings.TrimSpace(name)
	if name == "" || strings.TrimSpace(host) == "" {
		return fail("informe o nome e o IP da impressora")
	}
	host, port, err := netAddress(host, port)
	if err != nil {
		return fail("%v", err)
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
	// cópia nova da lista: a cópia que GetSettings já devolveu não pode mudar junto
	nets := slices.Clone(a.settings.NetPrinters)
	a.settings.NetPrinters = append(nets, store.NetPrinter{Name: name, Host: host, Port: port})
	a.settings.Printer = printer.NetPrefix + name
	st := a.settings
	a.mu.Unlock()
	_ = a.store.SaveSettings(st)
	return ok("Impressora de rede %q cadastrada.", name)
}

// RemoveNetPrinter apaga o cadastro de uma impressora de rede.
func (a *App) RemoveNetPrinter(name string) Result {
	a.mu.Lock()
	out := make([]store.NetPrinter, 0, len(a.settings.NetPrinters)) // lista nova (ver AddNetPrinter)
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
	host, port, err := netAddress(host, port)
	if err != nil {
		return fail("%v", err)
	}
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
	// mapa novo: a cópia que GetSettings já devolveu não pode mudar junto
	langs := maps.Clone(a.settings.Languages)
	if langs == nil {
		langs = map[string]store.PrinterLang{}
	}
	langs[queue] = store.PrinterLang{Lang: lang, Invert: invert, GapMM: gapMM}
	a.settings.Languages = langs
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
