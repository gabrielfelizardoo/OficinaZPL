package main

import (
	"strconv"
	"strings"
	"testing"

	"github.com/gabrielfelizardoo/oficinazpl/internal/library"
	"github.com/gabrielfelizardoo/oficinazpl/internal/render"
	"github.com/gabrielfelizardoo/oficinazpl/internal/store"
	"github.com/gabrielfelizardoo/oficinazpl/internal/zpl"
)

// dois produtos diferentes, com o tamanho declarado no próprio arquivo
func twoProducts(w, h int) string {
	lbl := func(sku string) string {
		return "^XA^PW" + itoa(w) + "^LL" + itoa(h) + "^FO20,20^A0N,30,30^FDProduto " + sku + "^FS^FO20,60^A0N,20,20^FDSKU: " + sku + "^FS^XZ\n"
	}
	return lbl("A1") + lbl("A1") + lbl("B2")
}

func itoa(n int) string { return strconv.Itoa(n) }

func appWithFile(sep zpl.SeparatorMode, raw string) (*App, []Selection) {
	a := &App{settings: store.Settings{Preset: "auto", Separator: sep, Printer: "Elgin_teste"}, sem: make(chan struct{}, 2)}
	doc := zpl.Parse(raw)
	a.files = []*fileEntry{{ID: "f1", Name: "teste.zpl", Doc: doc}}
	idx := make([]int, len(doc.Labels))
	for i, l := range doc.Labels {
		idx[i] = l.Index
	}
	return a, []Selection{{FileID: "f1", Indices: idx}}
}

func TestNoSeparatorOnShippingLabels(t *testing.T) {
	a, sel := appWithFile(zpl.SeparatorText, twoProducts(800, 1200)) // 100 x 150 mm
	parts, _, err := a.buildParts(sel)
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range parts[0].items {
		if it.Generated {
			t.Fatal("etiqueta 10x15 não pode ganhar separador")
		}
	}
	small, sel2 := appWithFile(zpl.SeparatorText, twoProducts(320, 200)) // 40 x 25 mm
	parts2, _, _ := small.buildParts(sel2)
	gen := 0
	for _, it := range parts2[0].items {
		if it.Generated {
			gen++
		}
	}
	if gen != 1 {
		t.Fatalf("etiqueta pequena deveria ganhar 1 separador entre os produtos, ganhou %d", gen)
	}
}

func TestQueueNoSeparatorOnShippingRoll(t *testing.T) {
	dir := t.TempDir()
	a := &App{settings: store.Settings{Preset: "envio", Separator: zpl.SeparatorText, Printer: "Elgin_teste"}, lib: library.Open(dir)}
	x, _ := a.lib.Add("Envio A", nil, "^XA^FO20,20^A0N,30,30^FDA^FS^XZ", 100, 150, 1, 100)
	y, _ := a.lib.Add("Envio B", nil, "^XA^FO20,20^A0N,30,30^FDB^FS^XZ", 100, 150, 1, 100)
	rows, _, units, err := a.composeQueue([]QueueItem{{ID: x.ID, Quantity: 2}, {ID: y.ID, Quantity: 1}}, false)
	if err != nil {
		t.Fatal(err)
	}
	if units != 3 || len(rows) != 3 {
		t.Fatalf("esperava 3 etiquetas sem separador, veio %d unidades em %d linhas", units, len(rows))
	}
}

func TestPlanPrintCountsAndWarnsMixedRolls(t *testing.T) {
	a, sel := appWithFile(zpl.SeparatorNone, twoProducts(800, 1200))
	p := a.PlanPrint(sel, 2)
	if p.Count != 6 || p.Unit != "etiqueta" || p.Printer != "Elgin_teste" || p.Roll != "100 x 150 mm" || len(p.Warnings) != 0 {
		t.Fatalf("plano inesperado: %+v", p)
	}
	// arquivo de 100x150 com o rolo de 40x25 escolhido no painel
	a.settings.Preset = "uma"
	p = a.PlanPrint(sel, 1)
	if p.Roll != "40 x 25 mm" || len(p.Warnings) != 1 || !strings.Contains(p.Warnings[0], "100 x 150 mm") {
		t.Fatalf("deveria avisar rolo diferente do arquivo: %+v", p)
	}
}

func TestPlanQueueWarnsMixedSizes(t *testing.T) {
	a := &App{settings: store.Settings{Preset: "auto", Printer: "Elgin_teste"}, lib: library.Open(t.TempDir())}
	x, _ := a.lib.Add("Caneca", nil, "^XA^FO20,20^A0N,30,30^FDC^FS^XZ", 40, 25, 1, 40)
	y, _ := a.lib.Add("FRÁGIL", nil, "^XA^FO20,20^A0N,30,30^FDF^FS^XZ", 100, 150, 1, 100)
	p := a.planQueue([]QueueItem{{ID: x.ID, Quantity: 1}, {ID: y.ID, Quantity: 300}})
	if p.Count != 301 || len(p.Warnings) != 1 || !strings.Contains(p.Warnings[0], "2 tamanhos") {
		t.Fatalf("deveria avisar tamanhos misturados: %+v", p)
	}
}

func TestPlanPrintWarnsFileWithoutSize(t *testing.T) {
	a, sel := appWithFile(zpl.SeparatorNone, "^XA^FO20,20^A0N,30,30^FDsem tamanho^FS^XZ\n")
	p := a.PlanPrint(sel, 1)
	if len(p.Warnings) != 1 || !strings.Contains(p.Warnings[0], "não diz o tamanho") {
		t.Fatalf("deveria avisar arquivo sem tamanho: %+v", p)
	}
	a.settings.Preset = "envio" // com o rolo escolhido no painel, não precisa avisar
	if p = a.PlanPrint(sel, 1); len(p.Warnings) != 0 {
		t.Fatalf("com rolo escolhido não deveria avisar: %+v", p)
	}
}

func TestChangeSeparatorsOnReprint(t *testing.T) {
	lbl := func(sku string) string {
		return "^XA^PW320^LL200^FO20,20^A0N,30,30^FDProduto " + sku + "^FS^FO20,60^A0N,20,20^FDSKU: " + sku + "^FS^XZ\n"
	}
	job := lbl("A1") + zpl.BlankLabel + "\n" + lbl("B2")
	none := changeSeparators(job, zpl.SeparatorNone)
	if strings.Count(none, "^XA") != 2 {
		t.Fatalf("sem separador deveria sobrar 2 etiquetas: %q", none)
	}
	text := changeSeparators(job, zpl.SeparatorText)
	if strings.Count(text, ">>> PROXIMO <<<") != 1 || strings.Count(text, "^XA") != 3 {
		t.Fatalf("com nome deveria ter 1 separador novo: %q", text)
	}
}

// A prévia e o PDF passam pelo mesmo ajuste: ^PR e ~SD não podem atrapalhar o desenho.
func TestRenderIgnoresSpeedDarkness(t *testing.T) {
	raw := "^XA^FO20,20^GB200,100,100^FS^XZ"
	img, err := render.Image(render.Request{Raw: raw, Adjust: zpl.Adjust{Speed: 4, Darkness: 12, Size: &zpl.Size{WidthMM: 40, HeightMM: 25, Columns: 1}}})
	if err != nil {
		t.Fatal(err)
	}
	r, _, _, _ := img.At(60, 60).RGBA()
	if r > 0x8000 {
		t.Fatal("a caixa preta sumiu do desenho com velocidade/densidade ligadas")
	}
}

// ^PQ dentro do arquivo: a confirmação mostra o que a impressora vai soltar de verdade.
func TestPlanPrintCountsPQ(t *testing.T) {
	raw := "^XA^PW800^LL1200^FO20,20^A0N,30,30^FDProduto A^FS^PQ50^XZ\n^XA^PW800^LL1200^FO20,20^A0N,30,30^FDProduto B^FS^XZ\n"
	a, sel := appWithFile(zpl.SeparatorNone, raw)
	p := a.PlanPrint(sel, 1)
	if p.Count != 51 || len(p.Warnings) != 1 || !strings.Contains(p.Warnings[0], "^PQ") {
		t.Fatalf("deveria contar o ^PQ e avisar: %+v", p)
	}
}

// A fila com o rolo do painel: etiqueta de outro tamanho avisa (como o PlanPrint).
func TestPlanQueueWarnsRollMismatch(t *testing.T) {
	a := &App{settings: store.Settings{Preset: "uma", Printer: "Elgin_teste"}, lib: library.Open(t.TempDir())}
	x, _ := a.lib.Add("Envio", nil, "^XA^FO20,20^A0N,30,30^FDE^FS^XZ", 100, 150, 1, 100)
	p := a.planQueue([]QueueItem{{ID: x.ID, Quantity: 2}})
	if len(p.Warnings) != 1 || !strings.Contains(p.Warnings[0], "Há etiqueta de 100 x 150 mm, mas o rolo escolhido no painel é 40 x 25 mm.") {
		t.Fatalf("deveria avisar etiqueta de outro tamanho: %+v", p.Warnings)
	}
	a.settings.Preset = "auto" // sem rolo no painel, o aviso é outro (ou nenhum)
	if p = a.planQueue([]QueueItem{{ID: x.ID, Quantity: 2}}); len(p.Warnings) != 0 {
		t.Fatalf("no automático não deveria avisar: %+v", p.Warnings)
	}
}
