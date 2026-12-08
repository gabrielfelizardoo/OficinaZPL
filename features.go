package main

import (
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/gabrielfelizardoo/oficinazpl/internal/bridge"
	"github.com/gabrielfelizardoo/oficinazpl/internal/designer"
	"github.com/gabrielfelizardoo/oficinazpl/internal/files"
	"github.com/gabrielfelizardoo/oficinazpl/internal/graphic"
	"github.com/gabrielfelizardoo/oficinazpl/internal/printer"
	"github.com/gabrielfelizardoo/oficinazpl/internal/render"
	"github.com/gabrielfelizardoo/oficinazpl/internal/server"
	"github.com/gabrielfelizardoo/oficinazpl/internal/sheet"
	"github.com/gabrielfelizardoo/oficinazpl/internal/watch"
	"github.com/gabrielfelizardoo/oficinazpl/internal/zpl"
)

// ---------- pasta monitorada ----------

type WatchStatus struct {
	PDFPrinter string        `json:"pdfPrinter"`
	Enabled    bool          `json:"enabled"`
	Dir        string        `json:"dir"`
	Running    bool          `json:"running"`
	Log        []watch.Event `json:"log"`
}

func (a *App) watchStatus() WatchStatus {
	a.mu.Lock()
	defer a.mu.Unlock()
	log := append([]watch.Event{}, a.watchLog...)
	return WatchStatus{PDFPrinter: a.settings.WatchPDFPrinter, Enabled: a.settings.WatchEnabled, Dir: a.settings.WatchDir, Running: a.watcher != nil, Log: log}
}

func (a *App) GetWatchStatus() WatchStatus { return a.watchStatus() }

func samePath(a, b string) bool {
	return a != "" && b != "" && filepath.Clean(a) == filepath.Clean(b)
}

// watchDirAllowed diz se dir é a pasta configurada ou a última escolhida na janela do
// sistema (ChooseWatchDir). SetWatch e WatchPending só aceitam essas: um pedido vindo da
// interface não consegue apontar a pasta monitorada para outro lugar do computador.
func (a *App) watchDirAllowed(dir string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return samePath(dir, a.settings.WatchDir) || samePath(dir, a.pickedWatchDir)
}

// ChooseWatchDir abre a janela para escolher a pasta.
func (a *App) ChooseWatchDir() string {
	dir, err := wruntime.OpenDirectoryDialog(a.ctx, wruntime.OpenDialogOptions{Title: "Escolha a pasta a monitorar", CanCreateDirectories: true})
	if err != nil {
		return ""
	}
	if dir != "" {
		a.mu.Lock()
		a.pickedWatchDir = dir
		a.mu.Unlock()
	}
	return dir
}

// SetWatchPDFPrinter escolhe a impressora dos PDFs que vierem dentro dos .zip ("" = ignorar).
func (a *App) SetWatchPDFPrinter(queue string) Result {
	if strings.HasPrefix(queue, printer.NetPrefix) {
		return fail("PDF só pode ir para uma impressora instalada no computador, não por IP")
	}
	a.mu.Lock()
	a.settings.WatchPDFPrinter = queue
	st := a.settings
	a.mu.Unlock()
	_ = a.store.SaveSettings(st)
	if queue == "" {
		return ok("PDFs dentro dos .zip serão ignorados.")
	}
	return ok("PDFs dentro dos .zip vão para %s.", queue)
}

// WatchPending diz quantos arquivos de etiqueta já estão na pasta (seriam impressos ao ligar).
func (a *App) WatchPending(dir string) int {
	if !a.watchDirAllowed(dir) {
		return 0
	}
	return len(watch.Pending(dir))
}

// SetWatch liga ou desliga a pasta monitorada. existing diz o que fazer com os arquivos que já
// estão lá: "imprimir" (o padrão) ou "ignorar" (vão para a subpasta "ignorados", sem imprimir).
// Só aceita a pasta configurada ou a última escolhida em ChooseWatchDir; ao desligar com
// outra pasta, a configurada continua a mesma.
func (a *App) SetWatch(enabled bool, dir, existing string) Result {
	allowed := a.watchDirAllowed(dir)
	if enabled && !allowed {
		return fail("escolha a pasta pelo botão Escolher…")
	}
	a.stopWatch()
	a.mu.Lock()
	a.settings.WatchEnabled = enabled
	if allowed {
		a.settings.WatchDir = dir
	}
	st := a.settings
	a.mu.Unlock()
	_ = a.store.SaveSettings(st)
	if !enabled {
		return ok("Pasta monitorada desligada.")
	}
	moved := 0
	if existing == "ignorar" && strings.TrimSpace(dir) != "" {
		var err error
		if moved, err = watch.SetAside(dir); err != nil {
			return fail("não consegui mover os arquivos que já estavam na pasta: %v", err)
		}
	}
	if err := a.startWatch(); err != nil {
		return fail("%v", err)
	}
	msg := fmt.Sprintf("Monitorando %s. Arquivos impressos vão para a subpasta \"%s\".", dir, watch.DoneDir)
	if moved > 0 {
		msg += fmt.Sprintf(" %d arquivo(s) que já estavam lá foram para \"%s\", sem imprimir.", moved, watch.IgnoredDir)
	}
	return ok("%s", msg)
}

func (a *App) startWatch() error {
	a.mu.Lock()
	dir := a.settings.WatchDir
	a.mu.Unlock()
	if strings.TrimSpace(dir) == "" {
		return errors.New("escolha a pasta a monitorar")
	}
	w, err := watch.Start(dir, 2*time.Second, a.printFromWatch, func(ev watch.Event) {
		a.mu.Lock()
		a.watchLog = append([]watch.Event{ev}, a.watchLog...)
		if len(a.watchLog) > 50 {
			a.watchLog = a.watchLog[:50]
		}
		ctx := a.ctx
		a.mu.Unlock()
		if ctx != nil {
			wruntime.EventsEmit(ctx, "pasta", ev)
		}
	})
	if err != nil {
		return err
	}
	a.mu.Lock()
	a.watcher = w
	a.mu.Unlock()
	return nil
}

func (a *App) stopWatch() {
	a.mu.Lock()
	w := a.watcher
	a.watcher = nil
	a.mu.Unlock()
	w.Stop()
}

// zipPDFsFor lê os PDFs que vêm junto no .zip (lista de separação, DANFE) e diz quantos são.
// Quando vão para a impressora (pdfPrinter != ""), são conferidos antes de imprimir qualquer
// coisa: se algum não puder ir (grande demais, páginas demais), nada sai e o arquivo vai
// para com-erro com o motivo.
func zipPDFsFor(path, pdfPrinter string) ([]files.PDFFile, int, error) {
	pdfs, skipped, err := files.ZipPDFs(path)
	if err != nil {
		return nil, 0, err
	}
	if pdfPrinter != "" && len(skipped) > 0 {
		return nil, 0, fmt.Errorf("nada foi impresso: PDF do .zip que não pode ir para a impressora: %s", strings.Join(skipped, "; "))
	}
	return pdfs, len(pdfs) + len(skipped), nil
}

// printFromWatch imprime um arquivo que chegou na pasta, com os ajustes e separadores escolhidos.
func (a *App) printFromWatch(path string) (string, error) {
	loaded, skipped := files.Load(path)
	if len(loaded) == 0 {
		if len(skipped) > 0 {
			return "", errors.New(skipped[0])
		}
		return "", errors.New("nenhuma etiqueta no arquivo")
	}
	a.mu.Lock()
	sep := a.settings.Separator
	adj := a.settings.Adjust()
	pdfPrinter := a.settings.WatchPDFPrinter
	a.mu.Unlock()
	pdfs, nPDF, err := zipPDFsFor(path, pdfPrinter)
	if err != nil {
		return "", err
	}
	// Arquivo que caiu na pasta sem ninguém olhar: sem comandos que mudam a impressora
	// para sempre, e sem ^PQ que esvazie o rolo. Tudo é conferido antes de imprimir.
	type job struct {
		name  string
		data  []byte
		items int
	}
	var jobs []job
	var removed []string
	total := 0
	for _, l := range loaded {
		g := zpl.Guard([]byte(l.Text))
		removed = append(removed, g.Removed...)
		doc := zpl.Parse(string(g.Data))
		items := zpl.BuildJob(doc.Labels, zpl.JobOptions{Separator: sep, Adjust: adj})
		if len(items) == 0 {
			continue
		}
		total += rawLabelCount(items)
		if total > bridge.MaxLabels {
			return "", fmt.Errorf("o arquivo faria sair mais de %d etiquetas (contando o ^PQ): nada foi impresso; abra e imprima pelo app se for isso mesmo", bridge.MaxLabels)
		}
		jobs = append(jobs, job{"Pasta: " + l.Name, []byte(zpl.Join(doc.Preamble, items, adj, 1)), len(items)})
	}
	if len(jobs) == 0 {
		return "", errors.New("nenhuma etiqueta no arquivo")
	}
	for _, j := range jobs {
		if err := a.send(j.name, j.data, j.items, 1); err != nil {
			return "", err
		}
	}
	msg := fmt.Sprintf("%d etiqueta(s) enviada(s) para %s", total, a.currentPrinter())
	if len(removed) > 0 {
		msg += " · comandos de configuração da impressora ignorados: " + strings.Join(slices.Compact(slices.Sorted(slices.Values(removed))), ", ")
	}
	// PDFs que vêm junto no .zip (lista de separação, DANFE): na impressora escolhida, ou ignorados.
	switch {
	case nPDF == 0:
	case pdfPrinter == "":
		msg += fmt.Sprintf(" · %d PDF(s) do .zip ignorado(s) (escolha uma impressora para eles)", nPDF)
	default:
		for _, p := range pdfs {
			if err := printer.PrintPDF(pdfPrinter, "Pasta: "+p.Name, p.Data); err != nil {
				return "", fmt.Errorf("etiquetas impressas, mas o PDF %s falhou: %v", p.Name, err)
			}
		}
		msg += fmt.Sprintf(" · %d PDF(s) enviado(s) para %s", len(pdfs), pdfPrinter)
	}
	return msg, nil
}

// ---------- modo estação (leitor de código de barras) ----------

// codesFor lista os códigos que identificam uma etiqueta salva: códigos de barras, QR, SKU e nome.
func (a *App) codesFor(id string) []string {
	it, found := a.lib.Get(id)
	if !found {
		return nil
	}
	raw := it.Raw
	if it.Design != nil {
		raw, _ = designer.Generate(*it.Design, designer.Values{Template: true})
	}
	var codes []string
	for _, f := range zpl.Fields(raw) {
		if (f.Kind == zpl.KindBarcode || f.Kind == zpl.KindQR) && !strings.Contains(f.Text, "{{") {
			codes = append(codes, f.Text)
		}
	}
	if doc := zpl.Parse(raw); len(doc.Labels) > 0 && doc.Labels[0].SKU != "" {
		codes = append(codes, doc.Labels[0].SKU)
	}
	return append(codes, it.Name)
}

func normCode(s string) string {
	return strings.ToUpper(strings.Join(strings.Fields(s), ""))
}

// StationFind procura na biblioteca a etiqueta do código lido.
func (a *App) StationFind(code string) (LibItem, error) {
	want := normCode(code)
	if want == "" {
		return LibItem{}, errors.New("código vazio")
	}
	items := a.LibraryItems()
	// 1º: código de barras/QR/SKU idêntico; 2º: nome idêntico.
	for _, li := range items {
		codes := a.codesFor(li.ID)
		for _, c := range codes[:len(codes)-1] {
			if normCode(c) == want {
				return li, nil
			}
		}
	}
	for _, li := range items {
		if normCode(li.Name) == want {
			return li, nil
		}
	}
	return LibItem{}, fmt.Errorf("nenhuma etiqueta da biblioteca tem o código %q", strings.TrimSpace(code))
}

// StationPrint imprime a etiqueta encontrada (com sequencial continuando de onde parou).
func (a *App) StationPrint(q QueueItem) Result { return a.stationPrintTo(q, "") }

func (a *App) stationPrintTo(q QueueItem, printer string) Result {
	a.seqMu.Lock()
	defer a.seqMu.Unlock()
	return a.stationPrintLocked(q, printer)
}

// stationPrintLocked é o stationPrintTo para quem já segura a.seqMu.
func (a *App) stationPrintLocked(q QueueItem, printer string) Result {
	it, found := a.lib.Get(q.ID)
	if !found {
		return fail("etiqueta não encontrada")
	}
	if it.Design != nil && designer.Variables(*it.Design).UsesSeq && q.SeqStart <= 0 {
		q.SeqStart = it.LastSeq + 1
		if q.SeqDigits == 0 {
			q.SeqDigits = 3
		}
	}
	res := a.printQueueLocked([]QueueItem{q}, printer)
	if res.OK {
		res.Message = fmt.Sprintf("%s × %d — %s", it.Name, q.Quantity, res.Message)
	}
	return res
}

// SetStationQty guarda a quantidade padrão por leitura.
func (a *App) SetStationQty(n int) {
	if n < 1 {
		n = 1
	}
	a.mu.Lock()
	a.settings.StationQty = n
	st := a.settings
	a.mu.Unlock()
	_ = a.store.SaveSettings(st)
}

// SetFullscreen liga/desliga a tela cheia (modo estação).
func (a *App) SetFullscreen(on bool) {
	if on {
		wruntime.WindowFullscreen(a.ctx)
	} else {
		wruntime.WindowUnfullscreen(a.ctx)
	}
}

// ---------- PDF → térmica ----------

// ChoosePaths abre a janela de arquivos (etiquetas ZPL e PDF) e só devolve os caminhos.
func (a *App) ChoosePaths() []string {
	paths, err := wruntime.OpenMultipleFilesDialog(a.ctx, wruntime.OpenDialogOptions{
		Title: "Abrir etiquetas",
		Filters: []wruntime.FileFilter{
			{DisplayName: "Etiquetas (*.zpl, *.txt, *.prn, *.zip, *.pdf)", Pattern: "*.zpl;*.txt;*.prn;*.zip;*.pdf"},
		},
	})
	if err != nil {
		return nil
	}
	return paths
}

// ReadPDF devolve o PDF em base64 para a interface desenhar as páginas (com o pdf.js).
func (a *App) ReadPDF(path string) (string, error) {
	if !strings.EqualFold(filepath.Ext(path), ".pdf") {
		return "", errors.New("não é um arquivo PDF")
	}
	const maxPDF = 60 << 20
	st, err := os.Stat(path)
	if err != nil {
		return "", errors.New("não consegui abrir o PDF")
	}
	if !st.Mode().IsRegular() {
		return "", errors.New("não é um arquivo comum")
	}
	if st.Size() > maxPDF {
		return "", errors.New("PDF grande demais (máx. 60 MB)")
	}
	f, err := os.Open(path)
	if err != nil {
		return "", errors.New("não consegui abrir o PDF")
	}
	defer f.Close()
	// O arquivo pode ter crescido depois da conferência: lê no máximo o limite.
	data, err := io.ReadAll(io.LimitReader(f, maxPDF+1))
	if err != nil {
		return "", errors.New("não consegui ler o PDF")
	}
	if len(data) > maxPDF {
		return "", errors.New("PDF grande demais (máx. 60 MB)")
	}
	return base64.StdEncoding.EncodeToString(data), nil
}

// ImageLabelsRequest traz os recortes (PNG em base64) que viram etiquetas.
type ImageLabelsRequest struct {
	Name     string   `json:"name"`
	Images   []string `json:"images"`
	WidthMM  float64  `json:"widthMM"`
	HeightMM float64  `json:"heightMM"`
	Dither   bool     `json:"dither"`
	Rotate   bool     `json:"rotate"`
}

func decodeDataURL(s string) (image.Image, error) {
	if i := strings.Index(s, ","); i >= 0 && strings.HasPrefix(s, "data:") {
		s = s[i+1:]
	}
	raw, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return nil, errors.New("imagem inválida")
	}
	img, err := graphic.DecodeImage(raw) // confere as medidas antes de abrir
	if errors.Is(err, graphic.ErrImageTooBig) {
		return nil, err
	}
	if err != nil {
		return nil, errors.New("formato de imagem não suportado (use PNG ou JPG)")
	}
	return img, nil
}

// maxImageLabels limita os recortes de uma vez (um PDF de etiquetas raramente passa de centenas de páginas).
const maxImageLabels = 2000

// AddImageLabels transforma recortes de PDF (ou imagens) em etiquetas ZPL e abre como um arquivo.
func (a *App) AddImageLabels(req ImageLabelsRequest) Result {
	if len(req.Images) == 0 {
		return fail("nenhuma etiqueta encontrada no PDF")
	}
	// O tamanho vira a imagem de cada etiqueta (8 pontos por mm): até 1 m de lado, como no desenho.
	const maxMM = render.MaxCanvasSide / 8
	if !(req.WidthMM >= 10 && req.HeightMM >= 10 && req.WidthMM <= maxMM && req.HeightMM <= maxMM) ||
		math.IsInf(req.WidthMM, 0) || math.IsInf(req.HeightMM, 0) {
		return fail("tamanho de etiqueta inválido")
	}
	if len(req.Images) > maxImageLabels {
		return fail("etiquetas demais de uma vez (máx. %d)", maxImageLabels)
	}
	var b strings.Builder
	for i, d := range req.Images {
		img, err := decodeDataURL(d)
		if err != nil {
			return fail("etiqueta %d: %v", i+1, err)
		}
		b.WriteString(graphic.LabelImage(img, req.WidthMM, req.HeightMM, graphic.Options{AutoRotate: req.Rotate, Dither: req.Dither}))
		b.WriteString("\n")
	}
	doc := zpl.Parse(b.String())
	a.mu.Lock()
	a.nextID++
	a.files = append(a.files, &fileEntry{ID: fmt.Sprintf("f%d", a.nextID), Name: req.Name, Doc: doc})
	a.mu.Unlock()
	return ok("%d etiqueta(s) criada(s) a partir do PDF, em %s x %s mm.", len(req.Images), zpl.FormatMM(req.WidthMM), zpl.FormatMM(req.HeightMM))
}

// ---------- servidor na rede local ----------

type serverBackend struct{ a *App }

func (b serverBackend) Items() []server.Item {
	out := []server.Item{}
	for _, li := range b.a.LibraryItems() {
		out = append(out, server.Item{ID: li.ID, Name: li.Name, Tags: li.Tags, Vars: li.Vars.Custom, UsesSeq: li.Vars.UsesSeq,
			LastSeq: li.LastSeq, WidthMM: li.WidthMM, HeightMM: li.HeightMM})
	}
	return out
}

func (b serverBackend) Thumb(id string, width int) ([]byte, error) {
	s, err := b.a.LibraryThumb(id, width)
	if err != nil {
		return nil, err
	}
	if i := strings.Index(s, ","); i >= 0 {
		s = s[i+1:]
	}
	return base64.StdEncoding.DecodeString(s)
}

// Print imprime uma etiqueta da biblioteca pedida pela página do celular. O servidor
// manda um pedido por vez, então a numeração {{seq}} decidida aqui não se repete
// entre dois aparelhos: SeqStart 0 (a página manda 0 quando o número sugerido não
// foi mexido) continua do último número guardado na biblioteca.
func (b serverBackend) Print(req server.PrintRequest) (string, error) {
	// o último número é lido depois de pegar a vez: nada imprime no meio
	b.a.seqMu.Lock()
	defer b.a.seqMu.Unlock()
	it, found := b.a.lib.Get(req.ID)
	if !found {
		return "", errors.New("etiqueta não encontrada")
	}
	q := QueueItem{ID: req.ID, Quantity: req.Quantity, Vars: req.Vars, SeqStart: req.SeqStart, SeqDigits: req.SeqDigits}
	seq := it.Design != nil && designer.Variables(*it.Design).UsesSeq
	if seq {
		if q.SeqStart <= 0 {
			q.SeqStart = max(it.LastSeq, 0) + 1
		}
		if q.Quantity < 1 || q.SeqStart > server.MaxSeq-(q.Quantity-1) {
			return "", fmt.Errorf("a numeração passaria de %d, o maior número possível; escolha um número inicial menor", server.MaxSeq)
		}
		if q.SeqDigits == 0 {
			q.SeqDigits = 3
		}
	}
	r := b.a.stationPrintLocked(q, "")
	if !r.OK {
		return "", errors.New(r.Message)
	}
	if seq {
		return fmt.Sprintf("%s Numeração: %d a %d.", r.Message, q.SeqStart, q.SeqStart+q.Quantity-1), nil
	}
	return r.Message, nil
}

// PrintRaw imprime um .zpl/.txt/.prn enviado pela página. maxLabels é quanto o limite
// por minuto do servidor ainda deixa sair: se o arquivo pedir mais, nada é impresso.
func (b serverBackend) PrintRaw(name string, data []byte, maxLabels int) (string, int, error) {
	// Arquivo vindo da rede: sem comandos que mudam a impressora para sempre.
	g := zpl.Guard(data)
	doc := zpl.Parse(string(g.Data))
	if len(doc.Labels) == 0 {
		return "", 0, errors.New("o arquivo não tem etiquetas ZPL")
	}
	b.a.mu.Lock()
	adj := b.a.settings.Adjust()
	b.a.mu.Unlock()
	items := zpl.BuildJob(doc.Labels, zpl.JobOptions{Adjust: adj})
	n := rawLabelCount(items)
	if n > maxLabels {
		return "", 0, &server.LabelLimitError{Labels: n}
	}
	if err := b.a.send("Rede: "+name, []byte(zpl.Join(doc.Preamble, items, adj, 1)), len(items), 1); err != nil {
		return "", 0, err
	}
	msg := fmt.Sprintf("%d etiqueta(s) enviada(s) para %s", n, b.a.currentPrinter())
	if len(g.Removed) > 0 {
		msg += ". Comandos de configuração da impressora ignorados: " + strings.Join(g.Removed, ", ")
	}
	return msg, n, nil
}

// rawLabelCount conta as etiquetas que o trabalho faz a impressora soltar: cada
// ^XA…^XZ vale uma, ou o que o último ^PQ dela pedir.
func rawLabelCount(items []zpl.JobItem) int {
	const ceiling = 1 << 30 // só evita estouro na soma; o limite do servidor é bem menor
	n := 0
	for _, it := range items {
		n = min(n+pqCopies(it.Raw), ceiling)
	}
	return n
}

// pqCopies lê a quantidade do último ^PQ da etiqueta (1 se não houver).
func pqCopies(raw string) int {
	up := strings.ToUpper(raw)
	i := strings.LastIndex(up, "^PQ")
	if i < 0 {
		return 1
	}
	q := 0
	for _, c := range strings.TrimLeft(up[i+3:], " ") {
		if c < '0' || c > '9' {
			break
		}
		q = min(q*10+int(c-'0'), 99_999_999) // o maior ^PQ que a impressora aceita
	}
	return max(q, 1)
}

func (b serverBackend) PrinterName() string { return b.a.currentPrinter() }

type ServerStatus struct {
	Enabled bool `json:"enabled"`
	Running bool `json:"running"`
	Port    int  `json:"port"`
	// HasPIN diz se o servidor exige PIN. Ligado sem PIN não deveria acontecer;
	// se acontecer, a tela mostra um aviso vermelho.
	HasPIN bool `json:"hasPin"`
	// PIN é o PIN atual, para a tela mostrar (escondido até a pessoa pedir).
	// Vazio até o servidor ser ligado pela primeira vez.
	PIN  string   `json:"pin"`
	URLs []string `json:"urls"`
	QR   string   `json:"qr"`
}

// GetServerStatus informa se o servidor está ligado e os endereços para abrir no celular.
func (a *App) GetServerStatus() ServerStatus {
	a.mu.Lock()
	st := ServerStatus{Enabled: a.settings.ServerEnabled, Port: a.settings.ServerPort}
	if server.ValidPIN(a.settings.ServerPIN) {
		st.PIN, st.HasPIN = a.settings.ServerPIN, true
	}
	srv := a.srv
	a.mu.Unlock()
	if srv != nil && srv.Running() {
		st.Running = true
		st.HasPIN = srv.HasPIN()
		st.URLs = srv.URLs()
		if len(st.URLs) > 0 {
			st.QR = qrPNG(st.URLs[0])
		}
	}
	if st.URLs == nil {
		st.URLs = []string{}
	}
	return st
}

// qrPNG desenha um QR code (com o mesmo desenhador das etiquetas) para abrir o endereço no celular.
func qrPNG(text string) string {
	raw := "^XA^PW400^LL400^FO20,20^BQN,2,8^FDQA," + text + "^FS^XZ"
	img, err := render.Image(render.Request{Raw: raw, Adjust: zpl.Adjust{Size: &zpl.Size{WidthMM: 50, HeightMM: 50}}})
	if err != nil {
		return ""
	}
	data, err := render.PNG(img)
	if err != nil {
		return ""
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(data)
}

// SetServer liga ou desliga o servidor na rede local. O PIN não vem da tela: o app
// cria um de 6 dígitos (ensureServerPIN) e nunca liga o servidor sem ele.
func (a *App) SetServer(enabled bool, port int) Result {
	if port <= 0 || port > 65535 {
		port = 8787
	}
	a.stopServer()
	a.mu.Lock()
	a.settings.ServerEnabled, a.settings.ServerPort = enabled, port
	st := a.settings
	a.mu.Unlock()
	_ = a.store.SaveSettings(st)
	if !enabled {
		return ok("Servidor na rede desligado.")
	}
	if err := a.startServer(); err != nil {
		return fail("%v", err)
	}
	return ok("Servidor ligado na porta %d.", port)
}

// NewServerPIN troca o PIN do servidor por outro, criado pelo app. Os aparelhos que
// já tinham entrado precisam digitar o novo.
func (a *App) NewServerPIN() Result {
	pin, err := server.GeneratePIN()
	if err != nil {
		return fail("não consegui criar um PIN novo: %v", err)
	}
	a.mu.Lock()
	a.settings.ServerPIN = pin
	st := a.settings
	srv := a.srv
	a.mu.Unlock()
	_ = a.store.SaveSettings(st)
	if srv != nil {
		if err := srv.SetPIN(pin); err != nil {
			return fail("%v", err)
		}
	}
	return ok("PIN novo criado. Os aparelhos vão pedir o PIN de novo.")
}

// ensureServerPIN garante um PIN válido (6 a 8 números) antes de ligar o servidor.
// Preferências sem PIN ou com PIN curto (de versões antigas ou de uma cópia de
// segurança) ganham um PIN novo de 6 dígitos, gravado nas preferências.
func (a *App) ensureServerPIN() (string, error) {
	a.mu.Lock()
	if pin := a.settings.ServerPIN; server.ValidPIN(pin) {
		a.mu.Unlock()
		return pin, nil
	}
	pin, err := server.GeneratePIN()
	if err != nil {
		a.mu.Unlock()
		return "", err
	}
	a.settings.ServerPIN = pin
	st := a.settings
	a.mu.Unlock()
	_ = a.store.SaveSettings(st)
	return pin, nil
}

func (a *App) startServer() error {
	pin, err := a.ensureServerPIN()
	if err != nil {
		return fmt.Errorf("não consegui criar o PIN do servidor: %v", err)
	}
	a.mu.Lock()
	port := a.settings.ServerPort
	a.mu.Unlock()
	srv := server.New(serverBackend{a})
	if err := srv.Start(port, pin); err != nil {
		return fmt.Errorf("não consegui ligar o servidor na porta %d (já está em uso?)", port)
	}
	a.mu.Lock()
	a.srv = srv
	cur := a.settings.ServerPIN
	a.mu.Unlock()
	if cur != pin && server.ValidPIN(cur) { // o PIN foi trocado enquanto ligava
		_ = srv.SetPIN(cur)
	}
	return nil
}

func (a *App) stopServer() {
	a.mu.Lock()
	srv := a.srv
	a.srv = nil
	a.mu.Unlock()
	if srv != nil {
		_ = srv.Stop()
	}
}

// ---------- planilha → etiquetas em lote ----------

type SheetInfo struct {
	Name    string     `json:"name"`
	Headers []string   `json:"headers"`
	Preview [][]string `json:"preview"`
	Rows    int        `json:"rows"`
}

// OpenSheet abre um CSV ou XLSX para imprimir etiquetas em lote.
func (a *App) OpenSheet() (SheetInfo, error) {
	path, err := wruntime.OpenFileDialog(a.ctx, wruntime.OpenDialogOptions{
		Title:   "Abrir planilha",
		Filters: []wruntime.FileFilter{{DisplayName: "Planilhas (*.xlsx, *.csv, *.txt)", Pattern: "*.xlsx;*.xlsm;*.csv;*.txt;*.tsv"}},
	})
	if err != nil || path == "" {
		return SheetInfo{}, errors.New("")
	}
	t, err := sheet.Read(path)
	if err != nil {
		return SheetInfo{}, err
	}
	a.mu.Lock()
	a.sheet = t
	a.mu.Unlock()
	prev := t.Rows
	if len(prev) > 5 {
		prev = prev[:5]
	}
	return SheetInfo{Name: filepath.Base(path), Headers: t.Headers, Preview: prev, Rows: len(t.Rows)}, nil
}

// SheetJob descreve como ligar as colunas às variáveis da etiqueta.
type SheetJob struct {
	Design    designer.Design   `json:"design"`
	Mapping   map[string]string `json:"mapping"`   // variável -> coluna
	QtyColumn string            `json:"qtyColumn"` // "" = 1 por linha
	SeqStart  int               `json:"seqStart"`
	SeqDigits int               `json:"seqDigits"`
	Action    string            `json:"action"` // imprimir, pdf, zpl, contar
}

type SheetResult struct {
	OK      bool   `json:"ok"`
	Message string `json:"message"`
	Units   int    `json:"units"`
	Rows    int    `json:"rows"`
}

// RunSheet gera uma etiqueta para cada linha (repetida pela coluna de quantidade).
func (a *App) RunSheet(job SheetJob) SheetResult {
	a.mu.Lock()
	t := a.sheet
	adj := a.settings.Adjust()
	sep := a.settings.Separator
	a.mu.Unlock()
	if t == nil {
		return SheetResult{Message: "abra uma planilha primeiro"}
	}
	if len(job.Design.Elements) == 0 {
		return SheetResult{Message: "a etiqueta está vazia"}
	}
	// quantidades conferidas antes de montar qualquer etiqueta (máximo por linha e no total)
	qtys, err := t.Quantities(job.QtyColumn)
	if err != nil {
		return SheetResult{Message: err.Error()}
	}
	var items []zpl.ComposeItem
	seq, units := job.SeqStart, 0
	for r, row := range t.Rows {
		qty := qtys[r]
		if qty <= 0 {
			continue
		}
		vars := map[string]string{}
		for v, col := range job.Mapping {
			if i := t.Column(col); i >= 0 {
				vars[v] = row[i]
			}
		}
		raws, probs := designer.Batch(job.Design, designer.Values{Vars: vars, SeqStart: seq, SeqDigits: job.SeqDigits}, qty)
		if len(probs) > 0 {
			return SheetResult{Message: fmt.Sprintf("linha %d da planilha: %s", r+2, probs[0].Message)}
		}
		name := fmt.Sprintf("linha %d", r+2)
		for _, v := range vars {
			if strings.TrimSpace(v) != "" {
				name = v
				break
			}
		}
		items = append(items, zpl.ComposeItem{Raws: raws, Name: name})
		seq += qty
		units += qty
	}
	if units == 0 {
		return SheetResult{Message: "nenhuma linha com quantidade para imprimir"}
	}
	size := job.Design.Size()
	adj.Size = &size
	rows := zpl.Compose(items, size, sep)
	res := SheetResult{OK: true, Units: units, Rows: len(rows)}
	switch job.Action {
	case "contar":
		res.Message = fmt.Sprintf("%d etiqueta(s) em %d linha(s) do rolo", units, len(rows))
		return res
	case "pdf":
		r := a.savePDF(jobsFor("", rows), adj, "etiquetas.pdf")
		res.OK, res.Message = r.OK, r.Message
	case "zpl":
		r := a.saveZPL(zpl.Join("", rowsToItems(rows), adj, 1), "etiquetas.zpl")
		res.OK, res.Message = r.OK, r.Message
	default:
		if err := a.send("Planilha", []byte(zpl.Join("", rowsToItems(rows), adj, 1)), len(rows), 1); err != nil {
			return SheetResult{Message: err.Error()}
		}
		res.Message = fmt.Sprintf("%d etiqueta(s) em %d linha(s) enviadas para %s.", units, len(rows), a.currentPrinter())
	}
	return res
}
