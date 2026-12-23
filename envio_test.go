package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gabrielfelizardoo/oficinazpl/internal/designer"
	"github.com/gabrielfelizardoo/oficinazpl/internal/library"
	"github.com/gabrielfelizardoo/oficinazpl/internal/store"
	"github.com/gabrielfelizardoo/oficinazpl/internal/zpl"
)

// ^PQ do arquivo: TSPL e EPL soltam as cópias pedidas (uma vez por etiqueta, com PRINT/P).
func TestCopiesTSPLAndEPL(t *testing.T) {
	data := []byte("^XA^PW320^LL200^FO20,20^A0N,30,30^FDCaixa^FS^PQ3^XZ")
	ts, err := convertLanguage(data, store.PrinterLang{Lang: "tspl"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(ts), "PRINT 1,3"); n != 1 {
		t.Fatalf("TSPL deveria pedir 3 cópias numa linha só, saiu %q", ts)
	}
	ep, err := convertLanguage(data, store.PrinterLang{Lang: "epl"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(ep), "\nP3\n"); n != 1 {
		t.Fatalf("EPL deveria pedir 3 cópias numa linha só, saiu %q", ep)
	}
}

// Driver: cada cópia vira uma página; a imagem é desenhada uma vez só.
func TestCopiesDriverPages(t *testing.T) {
	dir := t.TempDir()
	fake := "#!/bin/sh\nfor a; do last=$a; done\ncp \"$last\" " + dir + "/saida.pdf\n"
	if err := os.WriteFile(filepath.Join(dir, "lp"), []byte(fake), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	a := "^XA^PW800^LL1200^FO50,50^A0N,60,60^FDPedido A^FS^PQ3^XZ"
	b := "^XA^PW800^LL1200^FO50,50^A0N,60,60^FDPedido B^FS^XZ"
	if err := printByDriver("Fila_Teste", "Teste", []byte(a+"\n"+b)); err != nil {
		t.Fatal(err)
	}
	pdf, _ := os.ReadFile(filepath.Join(dir, "saida.pdf"))
	if !bytes.Contains(pdf, []byte("/Count 4")) {
		t.Fatalf("esperava 4 páginas (3 cópias + 1)")
	}
	if n := bytes.Count(pdf, []byte("/Subtype /Image")); n != 2 {
		t.Fatalf("a etiqueta com cópias devia ser desenhada uma vez: %d imagens", n)
	}
}

func TestPagesForRepeatsByPQ(t *testing.T) {
	jobs := []pdfJob{{raw: "^XA^PQ2^XZ"}, {raw: "^XA^XZ"}}
	if got := pagesFor(jobs); len(got) != 3 {
		t.Fatalf("pagesFor = %d páginas, esperava 3", len(got))
	}
}

// Mais de 10.000 etiquetas recusa o envio antes de qualquer coisa sair.
func TestTooManyLabelsRefused(t *testing.T) {
	a, sel := appWithFile(zpl.SeparatorNone, "^XA^PW800^LL1200^FO20,20^A0N,30,30^FDMuitas^FS^PQ10001^XZ\n")
	r := a.Print(sel, 1)
	if r.OK || !strings.Contains(r.Message, "10.000") {
		t.Fatalf("deveria recusar 10001 etiquetas: %+v", r)
	}
	if err := tooMany(10000); err != nil {
		t.Fatalf("10000 é o limite, não passa de 10000: %v", err)
	}
}

// GS1 DataBar: o app não desenha. TSPL, EPL e PDF recusam antes de sair qualquer coisa.
func TestNotDrawableRefused(t *testing.T) {
	data := []byte("^XA^PW320^LL200^FO20,20^BRN,10,2,0^FD0112345678901234^FS^XZ")
	for _, lang := range []string{"tspl", "epl"} {
		_, err := convertLanguage(data, store.PrinterLang{Lang: lang}, nil)
		if err == nil || !strings.Contains(err.Error(), "a etiqueta 1 usa GS1 DataBar") || !strings.Contains(err.Error(), "ZPL") {
			t.Fatalf("%s deveria recusar GS1 DataBar: %v", lang, err)
		}
	}
	if err := notDrawable(3, "^XA^BRN^FDx^FS^XZ", "no PDF", ""); err == nil || !strings.Contains(err.Error(), "a etiqueta 3 usa GS1 DataBar") {
		t.Fatalf("PDF deveria recusar a etiqueta 3: %v", err)
	}
	if err := notDrawable(1, "^XA^BCN,60,Y^FDx^FS^XZ", "no PDF", ""); err != nil {
		t.Fatalf("Code 128 se desenha: %v", err)
	}
}

// A prévia avisa o que não mostra; fora de ZPL também avisa que não vai imprimir.
func TestPlanPrintWarnsUndrawn(t *testing.T) {
	raw := "^XA^PW800^LL1200^FO20,20^BRN,10,2,0^FD0112345678901234^FS^XZ\n"
	a, sel := appWithFile(zpl.SeparatorNone, raw)
	p := a.PlanPrint(sel, 1)
	if len(p.Warnings) != 1 || !strings.Contains(p.Warnings[0], "a prévia não mostra: GS1 DataBar (na impressora sai)") {
		t.Fatalf("aviso da impressora ZPL: %+v", p.Warnings)
	}
	a.settings.Languages = map[string]store.PrinterLang{"Elgin_teste": {Lang: "tspl"}}
	p = a.PlanPrint(sel, 1)
	if len(p.Warnings) != 1 || !strings.Contains(p.Warnings[0], "não vai imprimir nesta impressora (TSPL)") {
		t.Fatalf("aviso da TSPL: %+v", p.Warnings)
	}
}

// TSPL/EPL sem tamanho no arquivo: sai no tamanho do rolo escolhido; sem rolo, avisa.
func TestTSPLSizeFromRollOrRefuse(t *testing.T) {
	undeclared := []byte("^XA^FO20,20^A0N,30,30^FDSem tamanho^FS^XZ")
	if _, err := convertLanguage(undeclared, store.PrinterLang{Lang: "tspl"}, nil); err == nil || err.Error() != sizeNeededMsg {
		t.Fatalf("sem tamanho e sem rolo deveria avisar: %v", err)
	}
	roll := &zpl.Size{WidthMM: 40, HeightMM: 25, Columns: 1}
	out, err := convertLanguage(undeclared, store.PrinterLang{Lang: "tspl"}, roll)
	if err != nil {
		t.Fatal(err)
	}
	// 40 mm = 320 pontos = 40 bytes por linha; 25 mm = 200 linhas
	if !strings.Contains(string(out), "BITMAP 0,0,40,200,") {
		t.Fatalf("a etiqueta devia ser desenhada no tamanho do rolo: %q", out[:60])
	}
}

// O separador sem tamanho usa o das etiquetas do trabalho, mesmo sem rolo escolhido.
func TestSeparatorUsesJobSize(t *testing.T) {
	job := []byte("^XA^PW320^LL200^FO20,20^A0N,30,30^FDProduto A^FS^XZ\n" + zpl.BlankLabel + "\n^XA^PW320^LL200^FO20,20^A0N,30,30^FDProduto B^FS^XZ")
	out, err := convertLanguage(job, store.PrinterLang{Lang: "tspl"}, nil)
	if err != nil {
		t.Fatalf("separador deveria usar o tamanho do trabalho: %v", err)
	}
	if n := strings.Count(string(out), "SIZE 40 mm,25 mm"); n != 3 {
		t.Fatalf("2 etiquetas e 1 separador devem ter SIZE 40 mm,25 mm: %d", n)
	}
}

// PlanPrint avisa antes: TSPL sem tamanho e sem rolo não imprime.
func TestPlanPrintRefusesTSPLWithoutSize(t *testing.T) {
	a, sel := appWithFile(zpl.SeparatorNone, "^XA^FO20,20^A0N,30,30^FDSem tamanho^FS^XZ\n")
	a.settings.Languages = map[string]store.PrinterLang{"Elgin_teste": {Lang: "tspl"}}
	if p := a.PlanPrint(sel, 1); p.Error != sizeNeededMsg {
		t.Fatalf("PlanPrint deveria recusar TSPL sem tamanho: %+v", p)
	}
	a.settings.Languages = nil
	if p := a.PlanPrint(sel, 1); p.Error != "" {
		t.Fatalf("ZPL sem tamanho não recusa: %+v", p)
	}
}

// EPL: o vão do rolo vale de verdade; sem vão configurado são os 24 pontos de sempre.
func TestEPLGapIsTheRollGap(t *testing.T) {
	data := []byte("^XA^PW320^LL200^FO20,20^A0N,30,30^FDCaixa^FS^XZ")
	for _, c := range []struct {
		gap  float64
		want string
	}{{0, "Q200,24"}, {4, "Q200,32"}} {
		out, err := convertLanguage(data, store.PrinterLang{Lang: "epl", GapMM: c.gap}, nil)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(out), c.want+"\n") {
			t.Fatalf("vão %g mm: esperava %s, saiu %q", c.gap, c.want, out[:50])
		}
	}
}

// O vão entre etiquetas segue o rolo do tamanho do trabalho, não o rolo escolhido de outro tamanho.
func TestRowGapFollowsJobSize(t *testing.T) {
	envio := store.LabelSize{ID: "envio", WidthMM: 100, HeightMM: 150, Columns: 1, RowGapMM: 3}
	uma := store.LabelSize{ID: "uma", WidthMM: 40, HeightMM: 25, Columns: 1, RowGapMM: 2}
	duas := store.LabelSize{ID: "duas", WidthMM: 40, HeightMM: 25, Columns: 2, ColGapMM: 1.25, RowGapMM: 2.5}
	sizes := []store.LabelSize{envio, uma, duas}
	// com um texto: sem nada visível a etiqueta conta como separador e não diz o tamanho do trabalho
	job := func(w, h int) []byte {
		return []byte("^XA^PW" + itoa(w) + "^LL" + itoa(h) + "^FO20,20^A0N,30,30^FDx^FS^XZ")
	}
	cases := []struct {
		name  string
		gap   float64
		panel *store.LabelSize
		data  []byte
		want  float64
	}{
		{"painel 100x150 e trabalho 100x150", 0, &envio, job(800, 1200), 3},
		{"painel 100x150 e trabalho 40x25", 0, &envio, job(320, 200), 2},
		{"sem painel, trabalho 100x150 acha o rolo", 0, nil, job(800, 1200), 3},
		{"tamanho que nenhum rolo tem: vão da impressora", 1.5, &envio, job(560, 240), 1.5},
		{"2 colunas casa o rolo duas colunas", 0, &duas, job(650, 200), 2.5},
		{"trabalho sem tamanho: vale o rolo escolhido", 0, &uma, []byte("^XA^XZ"), 2},
	}
	for _, c := range cases {
		if got := rowGapFor(c.gap, c.panel, sizes, c.data); got != c.want {
			t.Errorf("%s: vão %g, esperava %g", c.name, got, c.want)
		}
	}
}

// Reimprimir em outra impressora desloca o trabalho pela diferença de calibração; na mesma
// impressora, sem mudança, sai idêntico byte a byte.
func TestReprintShiftsForOtherPrinter(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("OFICINAZPL_DADOS", t.TempDir())
	fake := "#!/bin/sh\ncat > " + dir + "/entrada\n"
	if err := os.WriteFile(filepath.Join(dir, "lp"), []byte(fake), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	a := &App{store: store.Open(), sem: make(chan struct{}, 1)}
	a.settings = store.Settings{Preset: "envio", Printer: "Elgin_A", Calibration: map[string]store.Calib{
		"Elgin_A|envio": {UpMM: 0, RightMM: 0},
		"Elgin_B|envio": {UpMM: 2, RightMM: -1},
	}}
	raw := "^XA^PW800^LL1200^FO20,20^A0N,30,30^FDAB^FS^XZ"
	job := zpl.Join(rowsToItems([]string{raw}), a.settings.Adjust(), 1)
	if err := a.sendJob("teste", []byte(job), 1, 1, zpl.SeparatorNone); err != nil {
		t.Fatal(err)
	}
	h := a.store.History()[0]
	stored, _ := a.store.JobData(h.ID)

	// mesma impressora: sai igual
	if r := a.ReprintWith(h.ID, ReprintOptions{Speed: -1, Darkness: -1}); !r.OK {
		t.Fatal(r.Message)
	}
	got, _ := os.ReadFile(filepath.Join(dir, "entrada"))
	if !bytes.HasSuffix(got, stored) {
		t.Fatalf("mesma impressora deveria sair igual:\n%q\n%q", got, stored)
	}

	// outra impressora: LT e LS andam pela diferença (up 0→2 mm: -16 pontos; right 0→-1 mm: +8)
	a.settings.Printer = "Elgin_B"
	if r := a.ReprintWith(h.ID, ReprintOptions{Speed: -1, Darkness: -1}); !r.OK {
		t.Fatal(r.Message)
	}
	got, _ = os.ReadFile(filepath.Join(dir, "entrada"))
	if !strings.Contains(string(got), "^LT-16") || !strings.Contains(string(got), "^LS8") {
		t.Fatalf("em outra impressora o trabalho devia andar: %q", got)
	}
	// a nova entrada guarda o ajuste de Elgin_B
	if n := a.store.History()[0]; n.UpMM == nil || *n.UpMM != 2 || n.RightMM == nil || *n.RightMM != -1 {
		t.Fatalf("a reimpressão devia guardar o ajuste novo: %+v", n)
	}

	// impressão antiga (sem ajuste gravado): vale o ajuste da impressora original (Elgin_A, zero)
	a.store.AddHistory(store.HistoryItem{ID: "antiga", Name: "antiga", Labels: 1, Copies: 1, Printer: "Elgin_A"}, []byte(job))
	if r := a.ReprintWith("antiga", ReprintOptions{Speed: -1, Darkness: -1}); !r.OK {
		t.Fatal(r.Message)
	}
	got, _ = os.ReadFile(filepath.Join(dir, "entrada"))
	if !strings.Contains(string(got), "^LT-16") || !strings.Contains(string(got), "^LS8") {
		t.Fatalf("impressão antiga deveria andar a partir da calibração de Elgin_A: %q", got)
	}
}

// Trocar o separador num trabalho com etiquetas numeradas: "Caixa 1", "Caixa 2" são o mesmo produto.
func TestChangeSeparatorsNumberedSameProduct(t *testing.T) {
	lbl := func(txt string) string { return "^XA^PW320^LL200^FO20,20^A0N,30,30^FD" + txt + "^FS^XZ\n" }
	data := lbl("Caixa 1") + lbl("Caixa 2") + lbl("Caixa 3") + lbl("Outro")
	out, perCopy, _ := changeSeparatorsN(data, zpl.SeparatorText, 1)
	if n := strings.Count(out, ">>> PROXIMO <<<"); n != 1 {
		t.Fatalf("deveria haver 1 separador (entre Caixa e Outro), saiu %d", n)
	}
	if perCopy != 5 { // 4 etiquetas + 1 separador
		t.Fatalf("etiquetas de uma cópia = %d, esperava 5", perCopy)
	}
}

// Com separadores no trabalho, o grupo é o que fica entre eles.
func TestChangeSeparatorsKeepsOldGroups(t *testing.T) {
	lbl := func(txt string) string { return "^XA^PW320^LL200^FO20,20^A0N,30,30^FD" + txt + "^FS^XZ\n" }
	data := lbl("A1") + zpl.BlankLabel + "\n" + lbl("B2") + lbl("B3")
	out, perCopy, _ := changeSeparatorsN(data, zpl.SeparatorText, 1)
	if n := strings.Count(out, ">>> PROXIMO <<<"); n != 1 {
		t.Fatalf("1 separador entre os dois grupos, saiu %d: %q", n, out)
	}
	if perCopy != 4 { // A1, separador, B2, B3
		t.Fatalf("etiquetas = %d, esperava 4", perCopy)
	}
}

// Trabalho com 2 cópias: a troca mantém as 2 cópias e conta uma só para o histórico.
func TestChangeSeparatorsKeepsCopies(t *testing.T) {
	a := zpl.Join(rowsToItems([]string{"^XA^PW320^LL200^FO20,20^A0N,30,30^FDA^FS^XZ", "^XA^PW320^LL200^FO20,20^A0N,30,30^FDB^FS^XZ"}), zpl.Adjust{}, 2)
	out, perCopy, copies := changeSeparatorsN(a, zpl.SeparatorNone, 2)
	if strings.Count(out, "^XA") != 4 || perCopy != 2 || copies != 2 {
		t.Fatalf("2 cópias de 2 etiquetas: saiu %d etiquetas, por cópia %d, cópias %d", strings.Count(out, "^XA"), perCopy, copies)
	}
}

// Texto de configuração antes das etiquetas não se perde na troca.
func TestChangeSeparatorsKeepsBefore(t *testing.T) {
	cfg := "^XA~TA000~JSN^XZ\n"
	lbl := func(txt string) string { return "^XA^PW320^LL200^FO20,20^A0N,30,30^FD" + txt + "^FS^XZ\n" }
	out := changeSeparators(cfg+lbl("A1")+lbl("B2"), zpl.SeparatorNone)
	if strings.Count(out, "~TA000") != 1 || strings.Count(out, "^XA") != 3 {
		t.Fatalf("a configuração deve ficar uma vez: %q", out)
	}
}

// Vários arquivos: se a impressora para no 2º, o 1º já saiu (e é dito), o 2º e o 3º não vão.
func TestPrintPartialStopsAtPrinterError(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("OFICINAZPL_DADOS", t.TempDir())
	// lp falso: a 2ª chamada falha como se a fila estivesse parada
	fake := "#!/bin/sh\ncat > /dev/null\nn=$(cat " + dir + "/n 2>/dev/null || echo 0)\nn=$((n+1))\necho $n > " + dir + "/n\n[ $n -eq 2 ] && exit 1\nexit 0\n"
	if err := os.WriteFile(filepath.Join(dir, "lp"), []byte(fake), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	a, sel := threeFiles(t, zpl.SeparatorNone, "Elgin_teste")
	r := a.Print(sel, 1)
	if r.OK || !r.Partial {
		t.Fatalf("deveria sair em parte: %+v", r)
	}
	for _, want := range []string{"“a.zpl” foi impresso (1 etiqueta).", "“b.zpl” não:", "“c.zpl” não foi enviado."} {
		if !strings.Contains(r.Message, want) {
			t.Fatalf("mensagem sem %q: %s", want, r.Message)
		}
	}
	if !strings.Contains(r.Message, "Não mande de novo o que já saiu.") {
		t.Fatalf("falta o aviso de não mandar de novo: %s", r.Message)
	}
}

// Um arquivo que não converte não para os outros: o 1º e o 3º saem, o 2º diz por quê.
func TestPrintPartialSkipsBadFile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("OFICINAZPL_DADOS", t.TempDir())
	if err := os.WriteFile(filepath.Join(dir, "lp"), []byte("#!/bin/sh\ncat > /dev/null\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	a, sel := threeFiles(t, zpl.SeparatorNone, "Elgin_t")
	a.settings.Languages = map[string]store.PrinterLang{"Elgin_t": {Lang: "tspl"}}
	// o 2º arquivo leva GS1 DataBar, que o TSPL não recebe
	a.files[1].Doc = zpl.Parse("^XA^PW320^LL200^FO20,20^BRN,10,2,0^FD0112345678901234^FS^XZ\n")
	r := a.Print(sel, 1)
	if !r.Partial || !strings.Contains(r.Message, "“b.zpl” não: a etiqueta 1 usa GS1 DataBar") ||
		!strings.Contains(r.Message, "“c.zpl” foi impresso") || strings.Contains(r.Message, "não foi enviado") {
		t.Fatalf("o 2º devia ficar de fora e o 3º sair: %+v", r)
	}
}

// threeFiles abre a.zpl, b.zpl e c.zpl (uma etiqueta cada, com tamanho) numa impressora.
func threeFiles(t *testing.T, sep zpl.SeparatorMode, printerName string) (*App, []Selection) {
	t.Helper()
	a := &App{store: store.Open(), sem: make(chan struct{}, 1)}
	a.settings = store.Settings{Preset: "auto", Separator: sep, Printer: printerName}
	lbl := "^XA^PW320^LL200^FO20,20^A0N,30,30^FDProduto^FS^XZ\n"
	var sel []Selection
	for i, name := range []string{"a.zpl", "b.zpl", "c.zpl"} {
		id := "f" + itoa(i+1)
		doc := zpl.Parse(lbl)
		a.files = append(a.files, &fileEntry{ID: id, Name: name, Doc: doc})
		sel = append(sel, Selection{FileID: id, Indices: []int{0}})
	}
	return a, sel
}

// A fila conta as etiquetas como a impressão: o ^PQ da etiqueta vale por quantidade.
func TestQueueCountsPQ(t *testing.T) {
	a := &App{settings: store.Settings{Preset: "envio", Printer: "Elgin_teste"}, lib: library.Open(t.TempDir())}
	x, _ := a.lib.Add("Caixa", nil, "^XA^PW800^LL1200^FO20,20^A0N,30,30^FDC^FS^PQ2^XZ", 100, 150, 1, 100)
	_, _, units, err := a.composeQueue([]QueueItem{{ID: x.ID, Quantity: 2}}, false)
	if err != nil || units != 4 {
		t.Fatalf("2 × ^PQ2 deveria dar 4 etiquetas: %d, %v", units, err)
	}
	if _, _, _, err := a.composeQueue([]QueueItem{{ID: x.ID, Quantity: 6000}}, false); err == nil || !strings.Contains(err.Error(), "10.000") {
		t.Fatalf("12.000 etiquetas deveriam ser recusadas: %v", err)
	}
}

// Concordância: 1 etiqueta, 3 etiquetas, 1 linha, 2 linhas.
func TestCountTextAgreement(t *testing.T) {
	for n, want := range map[int]string{1: "1 etiqueta", 3: "3 etiquetas"} {
		if got := countText(n, "etiqueta"); got != want {
			t.Fatalf("countText(%d) = %q, esperava %q", n, got, want)
		}
	}
	if got := countText(2, "linha"); got != "2 linhas" {
		t.Fatalf("plural de linha: %q", got)
	}
}

// "sai 1 etiqueta a mais": a frase do ^PQ concorda com a quantidade.
func TestPQWarningAgreement(t *testing.T) {
	a, sel := appWithFile(zpl.SeparatorNone, "^XA^PW800^LL1200^FO20,20^A0N,30,30^FDA^FS^PQ2^XZ\n")
	p := a.PlanPrint(sel, 1)
	if len(p.Warnings) != 1 || !strings.Contains(p.Warnings[0], "sai 1 etiqueta a mais, 2 etiquetas no total.") {
		t.Fatalf("concordância do ^PQ: %+v", p.Warnings)
	}
}

// Arquivo sem etiqueta não conta como aberto: entra em "Não entrou" com o motivo e fica fora da lista.
func TestAddPathsNoLabelsNotOpened(t *testing.T) {
	dir := t.TempDir()
	good := filepath.Join(dir, "ok.zpl")
	cut := filepath.Join(dir, "cortado.zpl")
	empty := filepath.Join(dir, "vazio.zpl")
	os.WriteFile(good, []byte("^XA^PW320^LL200^FO20,20^A0N,30,30^FDOi^FS^XZ\n"), 0o600)
	os.WriteFile(cut, []byte("^XA^PW320^LL200^FO20,20^A0N,30,30^FDOi^FS\n"), 0o600)
	os.WriteFile(empty, []byte("^XA~JSN^XZ\n"), 0o600)
	a := &App{}
	r := a.AddPaths([]string{good, cut, empty})
	if !r.OK || !r.Partial || !strings.Contains(r.Message, "1 arquivo aberto.") {
		t.Fatalf("1 aberto e 2 de fora deveria ser parcial: %+v", r)
	}
	if !strings.Contains(r.Message, "cortado.zpl (falta o fim da etiqueta (^XZ)") || !strings.Contains(r.Message, "vazio.zpl (não achei etiquetas neste arquivo)") {
		t.Fatalf("motivos em Não entrou: %s", r.Message)
	}
	files := a.Files()
	if len(files) != 1 {
		t.Fatalf("só o arquivo com etiqueta entra na lista: %+v", files)
	}
	for _, want := range []string{"o arquivo parece cortado", "não achei etiquetas"} {
		if !strings.Contains(r.Message, want) {
			t.Errorf("a mensagem deveria dizer %q: %s", want, r.Message)
		}
	}
	if r := a.AddPaths([]string{good}); r.Partial || strings.Contains(r.Message, "Não entrou") {
		t.Fatalf("arquivo bom sozinho não é parcial: %+v", r)
	}
}

// O Criador também recusa mais de 10.000 etiquetas antes de montar qualquer coisa.
func TestPrintDesignTooManyRefused(t *testing.T) {
	a := &App{}
	if r := a.PrintDesign(designer.Design{}, 10001, designer.Values{}); r.OK || !strings.Contains(r.Message, "10.000") {
		t.Fatalf("10001 do Criador deveria ser recusado: %+v", r)
	}
}

// Trabalho sem etiqueta com cópias não quebra a troca de separador.
func TestChangeSeparatorsNoLabelsNoPanic(t *testing.T) {
	only := "^XA^FO0,16^A0N,26,26^FD>>> PROXIMO <<<^FS^XZ\n"
	out, perCopy, copies := changeSeparatorsN(only, zpl.SeparatorText, 2)
	if perCopy != 0 || copies != 1 {
		t.Fatalf("sem etiqueta: %q %d %d", out, perCopy, copies)
	}
}

// Trocar o separador de um trabalho que já tinha separadores com nome mantém os produtos, mesmo
// quando eles só mudam nos números; sem separador, produtos diferentes ganham um cada.
func TestChangeSeparatorsProductsWithNumbers(t *testing.T) {
	lab := func(sku, ean string) string {
		return "^XA^FO10,10^FDSKU " + sku + "^FS^FO10,60^BEN,50,Y,N^FD" + ean + "^FS^XZ\n"
	}
	a1, b1 := lab("1001", "789100000001"), lab("2050", "789100000777")
	count := func(s string) int { return strings.Count(s, "^GB1,1,1,W") }
	semSep := a1 + a1 + b1 + b1
	if got := count(changeSeparators(semSep, zpl.SeparatorBlank)); got != 1 {
		t.Errorf("sem separador antes: %d separadores, esperava 1", got)
	}
	comNome := a1 + a1 + zpl.SeparatorLabel(zpl.SeparatorText, zpl.Label{SKU: "2050"}, 2, nil) + "\n" + b1 + b1
	out := changeSeparators(comNome, zpl.SeparatorBlank)
	if count(out) != 1 || strings.Contains(out, "PROXIMO") {
		t.Errorf("com separador de nome antes:\n%s", out)
	}
}
