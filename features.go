package main

import (
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"io"
	"maps"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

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
	PDFPrinter string `json:"pdfPrinter"`
	Enabled    bool   `json:"enabled"`
	Dir        string `json:"dir"`
	Running    bool   `json:"running"`
	// Waiting diz que a pasta não está disponível agora (HD externo, rede fora) e o monitor espera ela voltar.
	Waiting bool          `json:"waiting"`
	Log     []watch.Event `json:"log"`
}

func (a *App) watchStatus() WatchStatus {
	a.mu.Lock()
	log := append([]watch.Event{}, a.watchLog...)
	w := a.watcher
	st := WatchStatus{PDFPrinter: a.settings.WatchPDFPrinter, Enabled: a.settings.WatchEnabled, Dir: a.settings.WatchDir, Running: w != nil, Log: log}
	a.mu.Unlock()
	st.Waiting = w.Waiting() // fora do lock: o monitor também pega o lock do app ao avisar
	return st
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
	if !enabled {
		a.stopWatch()
		a.mu.Lock()
		a.settings.WatchEnabled = false
		if allowed {
			a.settings.WatchDir = dir
		}
		st := a.settings
		a.mu.Unlock()
		_ = a.store.SaveSettings(st)
		return ok("Pasta monitorada desligada.")
	}
	// Ligar: a pasta é conferida antes de qualquer mudança. Se algo falhar, o monitoramento
	// anterior volta como estava e as preferências não mudam.
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		return fail("a pasta %q não existe", dir)
	}
	a.mu.Lock()
	wasRunning := a.watcher != nil
	a.mu.Unlock()
	restore := func() {
		if wasRunning {
			_ = a.startWatch() // ainda com a pasta antiga nas preferências
		}
	}
	// A pasta antiga para enquanto os arquivos são movidos: senão ela poderia imprimir um
	// deles no meio do caminho.
	a.stopWatch()
	moved := 0
	if existing == "ignorar" && strings.TrimSpace(dir) != "" {
		var err error
		if moved, err = watch.SetAside(dir); err != nil {
			restore()
			return fail("não consegui mover os arquivos que já estavam na pasta: %v", err)
		}
	}
	if err := a.startWatchDir(dir); err != nil {
		restore()
		return fail("%v", err)
	}
	a.mu.Lock()
	a.settings.WatchEnabled = true
	a.settings.WatchDir = dir
	st := a.settings
	a.mu.Unlock()
	_ = a.store.SaveSettings(st)
	msg := fmt.Sprintf("Monitorando %s. Arquivos impressos vão para a subpasta \"%s\".", dir, watch.DoneDir)
	if moved > 0 {
		msg += fmt.Sprintf(" %d %s para \"%s\", sem imprimir.", moved, plural(moved, "arquivo que já estava lá foi", "arquivos que já estavam lá foram"), watch.IgnoredDir)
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
	return a.startWatchDir(dir)
}

// startWatchDir liga o monitor na pasta dada, sem gravar nada nas preferências.
func (a *App) startWatchDir(dir string) error {
	w, err := watch.StartWaiting(dir, 2*time.Second, a.printFromWatch, func(ev watch.Event) {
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
// para com-erro com o motivo. Se os PDFs são ignorados, nem um PDF ilegível barra as etiquetas.
func zipPDFsFor(path, pdfPrinter string) ([]files.PDFFile, int, error) {
	pdfs, skipped, err := files.ZipPDFs(path)
	if err != nil {
		if pdfPrinter != "" {
			return nil, 0, err
		}
		return nil, 0, nil
	}
	if pdfPrinter != "" && len(skipped) > 0 {
		return nil, 0, fmt.Errorf("nada foi impresso: PDF do .zip que não pode ir para a impressora: %s", strings.Join(skipped, "; "))
	}
	return pdfs, len(pdfs) + len(skipped), nil
}

// problemsText descreve os arquivos que não entraram num .zip (ou num arquivo só).
func problemsText(path string, skipped []string) string {
	list := strings.Join(skipped, "; ")
	switch {
	case !strings.EqualFold(filepath.Ext(path), ".zip"):
		return "o arquivo tem problema: " + list
	case len(skipped) == 1:
		return "1 arquivo do .zip tem problema: " + list
	default:
		return fmt.Sprintf("%d arquivos do .zip têm problema: %s", len(skipped), list)
	}
}

// splitNotLabels separa, dos arquivos recusados de um .zip, os textos que não são etiqueta (um
// "leia-me.txt", por exemplo): eles não impedem de imprimir os outros. Um .zpl sem etiqueta é problema.
func splitNotLabels(skipped []string) (problems, notLabels []string) {
	for _, s := range skipped {
		name, isText := strings.CutSuffix(s, " (não tem etiquetas ZPL)")
		if isText && !strings.EqualFold(filepath.Ext(name), ".zpl") {
			notLabels = append(notLabels, s)
		} else {
			problems = append(problems, s)
		}
	}
	return
}

// printFromWatch imprime um arquivo que chegou na pasta, com os ajustes e separadores escolhidos.
// Um .zip (ou arquivo) vira UM trabalho só: uma linha no Histórico, com as etiquetas de todos os
// arquivos dele, na ordem. Se algum arquivo do .zip não puder ser lido, nada é impresso.
func (a *App) printFromWatch(path string) (string, error) {
	loaded, skipped := files.Load(path)
	skipped, notLabels := splitNotLabels(skipped)
	if len(loaded) == 0 {
		skipped = append(skipped, notLabels...)
	}
	if len(skipped) > 0 {
		return "", fmt.Errorf("nada foi impresso: %s", problemsText(path, skipped))
	}
	if len(loaded) == 0 {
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
	var labels []zpl.Label
	var removed []string
	group := 0
	for _, l := range loaded {
		g := zpl.Guard([]byte(l.Text))
		removed = append(removed, g.Removed...)
		doc := zpl.Parse(string(g.Data))
		// grupos de arquivos diferentes não se misturam: o separador entra também entre eles
		next := group
		for _, lb := range doc.Labels {
			if lb.Group >= 0 {
				lb.Group += group
				next = max(next, lb.Group+1)
			}
			labels = append(labels, lb)
		}
		group = next
	}
	items := zpl.BuildJob(labels, zpl.JobOptions{Separator: sep, Adjust: adj})
	if len(items) == 0 {
		return "", errors.New("nenhuma etiqueta no arquivo")
	}
	total := rawLabelCount(items)
	if total > bridge.MaxLabels {
		return "", fmt.Errorf("o arquivo faria sair mais de %d etiquetas (contando o ^PQ): nada foi impresso; abra e imprima pelo app se for isso mesmo", bridge.MaxLabels)
	}
	// um envio só, com o nome do .zip: uma linha no Histórico
	if err := a.send("Pasta: "+filepath.Base(path), []byte(zpl.Join(items, adj, 1)), total, 1); err != nil {
		var pe *printerError
		if !errors.As(err, &pe) {
			return "", fmt.Errorf("nada foi impresso: %v", err)
		}
		return "", fmt.Errorf("a impressora falhou: parte das etiquetas pode ter saído; confira antes de pôr o arquivo de novo (%v)", err)
	}
	msg := fmt.Sprintf("%d etiqueta%s enviada%s para %s", total, pluralS(total), pluralS(total), a.currentPrinter())
	if len(notLabels) > 0 {
		msg += " · não são etiquetas: " + strings.Join(notLabels, ", ")
	}
	if len(removed) > 0 {
		msg += " · comandos de configuração da impressora ignorados: " + strings.Join(slices.Compact(slices.Sorted(slices.Values(removed))), ", ")
	}
	// PDFs que vêm junto no .zip (lista de separação, DANFE): na impressora escolhida, ou ignorados.
	switch {
	case nPDF == 0:
	case pdfPrinter == "":
		msg += fmt.Sprintf(" · %d PDF%s do .zip ignorado%s (escolha uma impressora para eles)", nPDF, pluralS(nPDF), pluralS(nPDF))
	default:
		for _, p := range pdfs {
			if err := printer.PrintPDF(pdfPrinter, "Pasta: "+p.Name, p.Data); err != nil {
				return "", fmt.Errorf("etiquetas impressas, mas o PDF %s falhou: %v", p.Name, err)
			}
		}
		msg += fmt.Sprintf(" · %d PDF%s enviado%s para %s", len(pdfs), pluralS(len(pdfs)), pluralS(len(pdfs)), pdfPrinter)
	}
	return msg, nil
}

// ---------- modo estação (leitor de código de barras) ----------

// codesFor lista os códigos que identificam uma etiqueta salva: códigos de barras, QR e SKU.
// Vêm como estão, limpos (sem os controles do Code 128) e nas formas EAN/UPC que o leitor pode
// mandar (ver eanForms).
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
	out := slices.Clone(codes)
	for _, c := range codes {
		k := cleanCode(c)
		out = append(out, k)
		out = append(out, eanForms(k)...)
	}
	return out
}

// aimRe pega o prefixo AIM que alguns leitores põem antes do código (]C1, ]E0…): não faz parte dele.
var aimRe = regexp.MustCompile(`^\][A-Za-z][0-9]`)

// code128Ctl tira os controles do ZPL que aparecem no texto de um Code 128: >:, >;, >5, >6, >9 e
// >8 (FNC1) somem; >0 vale ">".
var code128Ctl = strings.NewReplacer(">:", "", ">;", "", ">5", "", ">6", "", ">9", "", ">8", "", ">0", ">")

// cleanCode tira os controles do Code 128 (ver code128Ctl).
func cleanCode(s string) string { return code128Ctl.Replace(s) }

// eanForms devolve as outras formas numéricas em que um EAN/UPC salvo pode chegar pelo leitor:
//   - sem o verificador (EAN-8, UPC-A, EAN-13 digitados sem ele): com o verificador calculado;
//   - UPC-A de 12 números: com o 0 da frente, mas só se o EAN resultante fecha;
//   - EAN-13 com 0 da frente que fecha: sem o 0 (UPC-A).
func eanForms(d string) []string {
	if !allDigits(d) {
		return nil
	}
	switch len(d) {
	case 7:
		return []string{d + string(eanCheck(d))}
	case 11:
		withCheck := d + string(eanCheck(d))
		return []string{withCheck, "0" + withCheck}
	case 12:
		full := d + string(eanCheck(d))
		out := []string{full}
		if full[0] == '0' { // UPC-A do Criador (é um EAN-13 com 0 na frente): o leitor manda sem o 0
			out = append(out, full[1:])
		}
		if validEAN("0" + d) {
			out = append(out, "0"+d)
		}
		return out
	case 13:
		if d[0] == '0' && validEAN(d) {
			return []string{d[1:]}
		}
	}
	return nil
}

// eanCheck calcula o verificador de EAN/UPC para os números sem ele (pesos 3 e 1, contando do fim).
func eanCheck(body string) byte {
	sum := 0
	for i := 0; i < len(body); i++ {
		d := int(body[len(body)-1-i] - '0')
		if i%2 == 0 {
			sum += 3 * d
		} else {
			sum += d
		}
	}
	return byte('0' + (10-sum%10)%10)
}

// validEAN diz se o último número é o verificador certo do resto.
func validEAN(code string) bool {
	return len(code) > 1 && allDigits(code) && eanCheck(code[:len(code)-1]) == code[len(code)-1]
}

func allDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func normCode(s string) string {
	return strings.ToUpper(strings.Join(strings.Fields(s), ""))
}

// StationFind procura na biblioteca a etiqueta do código lido. Primeiro o código idêntico ao lido
// (coincidência exata); depois o mesmo código sem diferença de maiúsculas, espaços, controles e
// prefixo AIM; por último o nome. Dois itens com o mesmo código: vale o primeiro da lista.
func (a *App) StationFind(code string) (LibItem, error) {
	raw := strings.TrimSpace(code)
	want := normCode(cleanCode(aimRe.ReplaceAllString(raw, "")))
	if raw == "" || want == "" {
		return LibItem{}, errors.New("código vazio")
	}
	items := a.LibraryItems()
	codes := make([][]string, len(items))
	for i, li := range items {
		codes[i] = a.codesFor(li.ID)
	}
	for i, li := range items {
		if slices.Contains(codes[i], raw) {
			return li, nil
		}
	}
	for i, li := range items {
		for _, c := range codes[i] {
			if normCode(c) == want {
				return li, nil
			}
		}
	}
	for _, li := range items {
		if normCode(li.Name) == normCode(raw) {
			return li, nil
		}
	}
	return LibItem{}, fmt.Errorf("nenhuma etiqueta da biblioteca tem o código %q", raw)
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
	if it.Design != nil && designer.Variables(*it.Design).UsesSeq && q.SeqStart <= 0 && !q.SeqSet {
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
	return ok("%d etiqueta%s criada%s a partir do PDF, em %s x %s mm.", len(req.Images), pluralS(len(req.Images)), pluralS(len(req.Images)), zpl.FormatMM(req.WidthMM), zpl.FormatMM(req.HeightMM))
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
		// SeqAuto: a página não mexeu no número (ver PrintRequest); 0 digitado vale como número
		if req.SeqAuto {
			q.SeqStart = max(it.LastSeq, 0) + 1
		}
		q.SeqSet = true // já decidido aqui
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
	if err := b.a.send("Rede: "+name, []byte(zpl.Join(items, adj, 1)), n, 1); err != nil {
		return "", 0, err
	}
	msg := fmt.Sprintf("%d etiqueta%s enviada%s para %s", n, pluralS(n), pluralS(n), b.a.currentPrinter())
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
		n = min(n+zpl.Copies(it.Raw), ceiling)
	}
	return n
}

func (b serverBackend) PrinterName() string { return b.a.currentPrinter() }

type ServerStatus struct {
	Enabled bool `json:"enabled"`
	Running bool `json:"running"`
	Port    int  `json:"port"`
	// HasPIN diz se o servidor exige PIN. Ligado sem PIN não deveria acontecer;
	// se acontecer, a tela mostra um aviso vermelho.
	HasPIN bool `json:"hasPin"`
	// Error é por que o servidor não está ligado, se ele está ligado nas preferências e não rodando.
	Error string `json:"error"`
	// PIN é o PIN atual, para a tela mostrar (escondido até a pessoa pedir).
	// Vazio até o servidor ser ligado pela primeira vez.
	PIN  string   `json:"pin"`
	URLs []string `json:"urls"`
	// QR é o QR do primeiro endereço; QRs tem um por endereço (até 4), nunca nulo.
	QR  string   `json:"qr"`
	QRs []string `json:"qrs"`
}

// maxQRs é quantos QR codes o status leva (um por endereço da máquina).
const maxQRs = 4

// GetServerStatus informa se o servidor está ligado e os endereços para abrir no celular.
func (a *App) GetServerStatus() ServerStatus {
	a.mu.Lock()
	st := ServerStatus{Enabled: a.settings.ServerEnabled, Port: a.settings.ServerPort}
	if server.ValidPIN(a.settings.ServerPIN) {
		st.PIN, st.HasPIN = a.settings.ServerPIN, true
	}
	srv := a.srv
	srvErr := a.srvErr
	a.mu.Unlock()
	if srv != nil && srv.Running() {
		st.Running = true
		st.HasPIN = srv.HasPIN()
		st.URLs = srv.URLs()
	}
	if st.URLs == nil {
		st.URLs = []string{}
	}
	st.QRs = []string{}
	for _, u := range st.URLs[:min(len(st.URLs), maxQRs)] {
		st.QRs = append(st.QRs, qrPNG(u))
	}
	if len(st.QRs) > 0 {
		st.QR = st.QRs[0]
	}
	if st.Enabled && !st.Running {
		st.Error = srvErr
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
	// só o QR, no meio, com a margem branca de 4 módulos que o leitor pede
	x, y, w, h, found := render.ContentBox(img)
	if !found {
		return ""
	}
	const margin = 4 * 8
	dots := func(mm float64) int { return int(math.Round(mm * zpl.DotsPerMM)) }
	out := image.NewRGBA(image.Rect(0, 0, dots(w)+2*margin, dots(h)+2*margin))
	draw.Draw(out, out.Bounds(), image.White, image.Point{}, draw.Src)
	draw.Draw(out, image.Rect(margin, margin, margin+dots(w), margin+dots(h)), img, img.Bounds().Min.Add(image.Pt(dots(x), dots(y))), draw.Src)
	data, err := render.PNG(out)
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
	err := a.startServerNow()
	a.mu.Lock()
	a.srvErr = ""
	if err != nil {
		a.srvErr = err.Error()
	}
	a.mu.Unlock()
	return err
}

func (a *App) startServerNow() error {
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
	Hidden  int        `json:"hidden"` // linhas escondidas que ficaram de fora
	Lines   []int      `json:"lines"`  // número da linha na planilha de cada linha do preview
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
	lines := make([]int, len(prev))
	for i := range prev {
		lines[i] = t.Line(i)
	}
	return SheetInfo{Name: filepath.Base(path), Headers: t.Headers, Preview: prev, Rows: len(t.Rows), Hidden: t.Hidden, Lines: lines}, nil
}

// SheetJob descreve como ligar as colunas às variáveis da etiqueta.
type SheetJob struct {
	Design    designer.Design   `json:"design"`
	Mapping   map[string]string `json:"mapping"`   // variável -> coluna
	QtyColumn string            `json:"qtyColumn"` // "" = 1 por linha
	SeqStart  int               `json:"seqStart"`
	SeqDigits int               `json:"seqDigits"`
	Action    string            `json:"action"` // imprimir, pdf, zpl, contar
	ItemID    string            `json:"itemId"` // etiqueta da Biblioteca ("" = não salva): guarda o último número
}

type SheetResult struct {
	OK      bool   `json:"ok"`
	Message string `json:"message"`
	Units   int    `json:"units"`
	Rows    int    `json:"rows"`
	NextSeq int    `json:"nextSeq"` // próximo número livre (sugestão para a próxima vez)
	// Warnings são avisos que não impedem a impressão (linhas de fora, avisos do desenho); nunca nulo.
	Warnings []string `json:"warnings"`
}

// RunSheet gera uma etiqueta para cada linha (repetida pela coluna de quantidade).
// warnings nunca é nulo: a tela sempre recebe uma lista.
func (a *App) RunSheet(job SheetJob) SheetResult {
	res := a.runSheet(job)
	if res.Warnings == nil {
		res.Warnings = []string{}
	}
	return res
}

func (a *App) runSheet(job SheetJob) SheetResult {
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
	nameVar := sheetNameVar(job.Design, job.Mapping)
	var warn sheetWarnings
	var items []zpl.ComposeItem
	var linhas []sheetLinha
	seq, units, zeroRows := job.SeqStart, 0, 0
	for r, row := range t.Rows {
		qty := qtys[r]
		if qty <= 0 {
			zeroRows++
			continue
		}
		vars := map[string]string{}
		for v, col := range job.Mapping {
			i := t.Column(col)
			if i < 0 {
				continue
			}
			if sheet.IsErrorValue(row[i]) {
				return SheetResult{Message: fmt.Sprintf("linha %d da planilha: a coluna %s tem o erro %s", t.Line(r), col, strings.TrimSpace(row[i]))}
			}
			vars[v] = row[i]
		}
		// célula vazia numa coluna ligada é texto vazio (EmptyOK), não valor que falta
		vals := designer.Values{Vars: vars, SeqStart: seq, SeqDigits: job.SeqDigits, EmptyOK: true}
		raws, probs := designer.Batch(job.Design, vals, qty)
		if len(probs) > 0 {
			return SheetResult{Message: fmt.Sprintf("linha %d da planilha: %s", t.Line(r), probs[0].Message)}
		}
		for _, p := range designer.Warnings(job.Design, vals) {
			warn.add(t.Line(r), p.Message)
		}
		linhas = append(linhas, sheetLinha{line: t.Line(r), vals: vals})
		name := strings.TrimSpace(vars[nameVar])
		if name == "" {
			name = fmt.Sprintf("linha %d", t.Line(r))
		}
		items = append(items, zpl.ComposeItem{Raws: raws, Name: name})
		seq += qty
		units += qty
	}
	if units == 0 {
		return SheetResult{Message: "nenhuma linha com quantidade para imprimir"}
	}
	a.sheetClipped(job.Design, linhas, &warn)
	var notes []string
	if zeroRows > 0 {
		notes = append(notes, fmt.Sprintf("%d %s de fora por quantidade vazia ou zero", zeroRows, plural(zeroRows, "linha ficou", "linhas ficaram")))
	}
	if t.Hidden > 0 {
		notes = append(notes, fmt.Sprintf("%d %s", t.Hidden, plural(t.Hidden, "linha escondida na planilha ficou de fora", "linhas escondidas na planilha ficaram de fora")))
	}
	size := job.Design.Size()
	adj.Size = &size
	rows := zpl.Compose(items, size, sep)
	res := SheetResult{OK: true, Units: units, Rows: len(rows), NextSeq: job.SeqStart + units,
		Warnings: append(notes, warn.list()...)}
	switch job.Action {
	case "contar":
		res.Message = fmt.Sprintf("%d etiqueta%s em %d linha%s do rolo", units, pluralS(units), len(rows), pluralS(len(rows)))
		return res
	case "pdf":
		r := a.savePDF(jobsFor("", rows), adj, "etiquetas.pdf")
		res.OK, res.Message = r.OK, r.Message
	case "zpl":
		r := a.saveZPL(zpl.Join(rowsToItems(rows), adj, 1), "etiquetas.zpl")
		res.OK, res.Message = r.OK, r.Message
	default:
		// A numeração da planilha e a do Criador ou do celular não podem se cruzar (ver seqMu).
		// Só aqui: salvar PDF ou ZPL espera a pessoa na janela, e não pode travar as impressões.
		a.seqMu.Lock()
		defer a.seqMu.Unlock()
		if err := a.send("Planilha", []byte(zpl.Join(rowsToItems(rows), adj, 1)), units, 1); err != nil {
			return SheetResult{Message: err.Error() + seqFailNote(err, job.Design)}
		}
		a.rememberItemSeq(job.ItemID, job.Design, job.SeqStart, units)
		res.Message = fmt.Sprintf("%d etiqueta%s em %d linha%s enviada%s para %s.", units, pluralS(units), len(rows), pluralS(len(rows)), pluralS(units), a.currentPrinter())
	}
	return res
}

// sheetVarRe pega as variáveis {{nome}} de um texto.
var sheetVarRe = regexp.MustCompile(`\{\{([^{}]+)\}\}`)

// sheetNameVar escolhe a variável que dá o nome ao separador (e à linha, se a célula está vazia):
// a primeira que aparece num texto do desenho e está ligada a uma coluna; se nenhuma, a primeira
// coluna ligada em ordem alfabética. A escolha é a mesma em todas as linhas.
func sheetNameVar(d designer.Design, mapping map[string]string) string {
	for _, e := range d.Elements {
		if e.Type != "texto" {
			continue
		}
		for _, m := range sheetVarRe.FindAllStringSubmatch(e.Text, -1) {
			if v := strings.ToLower(strings.TrimSpace(m[1])); mapping[v] != "" {
				return v
			}
		}
	}
	vars := slices.Collect(maps.Keys(mapping))
	slices.SortFunc(vars, func(x, y string) int {
		if c := strings.Compare(mapping[x], mapping[y]); c != 0 {
			return c
		}
		return strings.Compare(x, y)
	})
	if len(vars) == 0 {
		return ""
	}
	return vars[0]
}

// sheetLinha é uma linha da planilha que sai impressa: o número dela e os valores das variáveis.
type sheetLinha struct {
	line int
	vals designer.Values
}

// sheetClipped avisa, para cada texto, código ou QR code com variável, que o valor de algumas
// linhas não cabe na etiqueta. Mede os valores mais compridos (até 12; se algum passa da borda,
// mede mais até achar 12 seguidos que cabem, ou 60 no total), porque medir todas as 5.000 linhas
// seria lento. O aviso não leva mm: ele junta as linhas que têm o mesmo problema.
func (a *App) sheetClipped(d designer.Design, linhas []sheetLinha, warn *sheetWarnings) {
	const primeiros, seguidos, total = 12, 12, 60
	size := d.UnitSize()
	adj := zpl.Adjust{Size: &size}
	for _, e := range d.Elements {
		if (e.Type != "texto" && e.Type != "codigo" && e.Type != "qr") || !designer.TemVariavel(e.Text) {
			continue
		}
		// texto já com os valores -> linhas que o têm
		porValor := map[string][]int{}
		for _, l := range linhas {
			t, _ := l.vals.Apply(e.Text)
			porValor[t] = append(porValor[t], l.line)
		}
		valores := make([]string, 0, len(porValor))
		for v := range porValor {
			valores = append(valores, v)
		}
		slices.SortFunc(valores, func(x, y string) int {
			if n, m := utf8.RuneCountInString(x), utf8.RuneCountInString(y); n != m {
				return m - n // mais compridos primeiro
			}
			return strings.Compare(x, y)
		})
		msg := d.ElementLabel(e.ID) + " não cabe na etiqueta e vai sair cortado"
		medidos, cabem := 0, 0
		for _, v := range valores {
			if medidos >= total || (medidos >= primeiros && cabem >= seguidos) {
				break
			}
			medidos++
			// o mesmo elemento, com o texto que a linha vai imprimir (sem variáveis)
			e2 := e
			e2.Text = v
			one := d
			one.Elements = []designer.Element{e2}
			m := medeElemento(one, designer.Values{}, e2, adj)
			if len(bordaProblemas(one, e2, m)) == 0 {
				cabem++
				continue
			}
			cabem = 0
			for _, line := range porValor[v] {
				warn.add(line, msg)
			}
		}
	}
}

// sheetWarnings junta os avisos iguais: cada texto aparece uma vez, com as linhas em que aconteceu.
type sheetWarnings struct {
	order []string
	lines map[string][]int
}

func (w *sheetWarnings) add(line int, msg string) {
	if w.lines == nil {
		w.lines = map[string][]int{}
	}
	if _, seen := w.lines[msg]; !seen {
		w.order = append(w.order, msg)
	}
	w.lines[msg] = append(w.lines[msg], line)
}

// list devolve até 5 avisos, cada um com as linhas da planilha.
func (w *sheetWarnings) list() []string {
	const maxWarn = 5
	out := []string{}
	for i, msg := range w.order {
		if i == maxWarn {
			out = append(out, fmt.Sprintf("e mais %d aviso%s", len(w.order)-maxWarn, pluralS(len(w.order)-maxWarn)))
			break
		}
		lines := w.lines[msg]
		if len(lines) == 1 {
			out = append(out, fmt.Sprintf("linha %d da planilha: %s", lines[0], msg))
			continue
		}
		const maxLines = 8
		var nums []string
		for _, n := range lines[:min(len(lines), maxLines)] {
			nums = append(nums, strconv.Itoa(n))
		}
		list := strings.Join(nums, ", ")
		if more := len(lines) - maxLines; more > 0 {
			list += fmt.Sprintf(" e mais %d", more)
		}
		out = append(out, fmt.Sprintf("linhas %s da planilha: %s", list, msg))
	}
	return out
}
