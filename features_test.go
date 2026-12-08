package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gabrielfelizardoo/oficinazpl/internal/designer"
	"github.com/gabrielfelizardoo/oficinazpl/internal/render"
	"github.com/gabrielfelizardoo/oficinazpl/internal/sheet"
	"github.com/gabrielfelizardoo/oficinazpl/internal/store"
	"github.com/gabrielfelizardoo/oficinazpl/internal/zpl"
)

func pngDataURL(t *testing.T) string {
	img := image.NewGray(image.Rect(0, 0, 100, 50))
	for y := 0; y < 50; y++ {
		for x := 0; x < 100; x++ {
			c := uint8(255)
			if x > 20 && x < 80 && y > 10 && y < 40 {
				c = 0 // retângulo preto
			}
			img.SetGray(x, y, color.Gray{Y: c})
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(b.Bytes())
}

func TestDesignerImageElement(t *testing.T) {
	d := designer.Design{WidthMM: 40, HeightMM: 25, Elements: []designer.Element{
		{ID: "i", Type: "imagem", X: 2, Y: 2, W: 20, H: 10, Image: pngDataURL(t)},
	}}
	raw, probs := designer.Generate(d, designer.Values{})
	if len(probs) > 0 || !strings.Contains(raw, "^GFA") {
		t.Fatalf("imagem não virou gráfico: %v %s", probs, raw)
	}
	img, err := render.Image(render.Request{Raw: raw, Adjust: zpl.Adjust{Size: &zpl.Size{WidthMM: 40, HeightMM: 25}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, w, h, ok := render.ContentBox(img); !ok || w < 8 || h < 4 {
		t.Fatalf("a imagem não apareceu no desenho (área %.1f x %.1f mm)", w, h)
	}
}

func TestSheetBatch(t *testing.T) {
	dir := t.TempDir()
	csv := "SKU;Nome;Qtd\nAZ-1;Caneca Azul;3\nVD-2;Caneca Verde;0\nAM-3;Caneca Amarela;2\n"
	path := filepath.Join(dir, "produtos.csv")
	os.WriteFile(path, []byte(csv), 0o644)
	tbl, err := sheet.Read(path)
	if err != nil {
		t.Fatal(err)
	}
	a := &App{settings: store.Settings{}, sheet: tbl, sem: make(chan struct{}, 2)}
	d := designer.Design{WidthMM: 40, HeightMM: 25, Columns: 2, PitchMM: 42.5, Elements: []designer.Element{
		{ID: "t", Type: "texto", Text: "{{nome}} #{{seq}}", X: 2, Y: 2, FontMM: 3},
		{ID: "c", Type: "codigo", Symbology: "code128", Text: "{{sku}}", X: 2, Y: 8, HeightMM: 8, Module: 2},
	}}
	r := a.RunSheet(SheetJob{Design: d, Mapping: map[string]string{"nome": "Nome", "sku": "SKU"}, QtyColumn: "Qtd", SeqStart: 1, SeqDigits: 2, Action: "contar"})
	if !r.OK || r.Units != 5 || r.Rows != 3 {
		t.Fatalf("esperava 5 etiquetas em 3 linhas (linha com 0 pulada), veio %+v", r)
	}

	// quantidades absurdas são recusadas antes de montar qualquer etiqueta
	var b strings.Builder
	b.WriteString("SKU;Nome;Qtd\n")
	for i := 0; i < 11; i++ {
		fmt.Fprintf(&b, "X-%d;Item %d;10000\n", i, i)
	}
	os.WriteFile(path, []byte(b.String()), 0o644)
	if a.sheet, err = sheet.Read(path); err != nil {
		t.Fatal(err)
	}
	if r := a.RunSheet(SheetJob{Design: d, QtyColumn: "Qtd", SeqStart: 1, Action: "contar"}); r.OK || !strings.Contains(r.Message, "100000") {
		t.Fatalf("110 mil etiquetas deveriam ser recusadas: %+v", r)
	}
	os.WriteFile(path, []byte("SKU;Nome;Qtd\nX;Item;99999999\n"), 0o644)
	if a.sheet, err = sheet.Read(path); err != nil {
		t.Fatal(err)
	}
	if r := a.RunSheet(SheetJob{Design: d, QtyColumn: "Qtd", SeqStart: 1, Action: "contar"}); r.OK || !strings.Contains(r.Message, "linha 2") {
		t.Fatalf("quantidade acima do máximo por linha deveria ser recusada: %+v", r)
	}
}

func TestConvertToTSPLAndEPL(t *testing.T) {
	data := []byte("^XA^PW320^LL200^FO20,20^GB200,100,10^FS^XZ\n^XA^PW320^LL200^FO10,10^A0N,40,40^FDOi^FS^XZ")
	ts, err := convertLanguage(data, store.PrinterLang{Lang: "tspl", GapMM: 3}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(ts), "SIZE 40 mm,25 mm") != 2 || strings.Count(string(ts), "PRINT 1,1") != 2 || !strings.Contains(string(ts), "GAP 3 mm") {
		t.Fatalf("TSPL inesperado: %q", string(ts[:120]))
	}
	ep, err := convertLanguage(data, store.PrinterLang{Lang: "epl"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(ep), "GW0,0,40,200,") != 2 || strings.Count(string(ep), "P1") != 2 {
		t.Fatalf("EPL inesperado: %q", string(ep[:80]))
	}
}
