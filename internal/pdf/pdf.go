// Package pdf monta um PDF a partir das etiquetas desenhadas.
//
// O PDF é gravado aos poucos: cada etiqueta vai para o arquivo assim que chega
// e a imagem pode ser descartada em seguida. Assim a memória usada é a mesma
// com 50 ou com 50.000 etiquetas. Etiquetas iguais (mesma chave) entram no
// arquivo uma vez só e são reaproveitadas nas outras páginas.
package pdf

import (
	"bufio"
	"bytes"
	"compress/zlib"
	"fmt"
	"image"
	"image/color"
	"io"
	"math"
	"strconv"
	"strings"

	"github.com/gabrielfelizardoo/oficinazpl/internal/zpl"
)

// Layout define como as etiquetas ficam no PDF.
type Layout struct {
	// "etiqueta": uma por página, página do tamanho da etiqueta.
	// "personalizado": uma por página, página de WidthMM x HeightMM (etiqueta centralizada).
	// "a4": várias por folha A4, em grade, com linhas de corte.
	Mode     string  `json:"mode"`
	WidthMM  float64 `json:"widthMM"`
	HeightMM float64 `json:"heightMM"`
}

const ptPerMM = 72 / 25.4

// Medidas da folha A4 e da grade.
const a4W, a4H, a4Margin, a4Gap = 210.0, 297.0, 8.0, 3.0

type xobj struct {
	num        int
	wMM, hMM   float64
	resourceID string
}

// Writer grava o PDF etiqueta por etiqueta.
type Writer struct {
	w       *bufio.Writer
	off     int64
	offsets map[int]int64
	next    int
	pages   []int
	layout  Layout
	images  map[string]xobj
	count   int
	err     error

	// página A4 em montagem
	a4Open  bool
	a4Ops   bytes.Buffer
	a4Res   map[string]int
	x, y, h float64
}

// NewWriter começa um PDF no destino. Chame Add para cada etiqueta e Close no fim.
func NewWriter(w io.Writer, layout Layout) (*Writer, error) {
	if layout.Mode == "personalizado" && (layout.WidthMM <= 0 || layout.HeightMM <= 0) {
		return nil, fmt.Errorf("informe a largura e a altura da página")
	}
	pw := &Writer{
		w:       bufio.NewWriterSize(w, 256<<10),
		offsets: map[int]int64{},
		next:    3, // 1 = catálogo, 2 = árvore de páginas (gravados no fim)
		layout:  layout,
		images:  map[string]xobj{},
	}
	pw.raw("%PDF-1.4\n%\xe2\xe3\xcf\xd3\n")
	return pw, pw.err
}

func (p *Writer) raw(s string) {
	if p.err != nil {
		return
	}
	n, err := p.w.WriteString(s)
	p.off += int64(n)
	p.err = err
}

func (p *Writer) bytes(b []byte) {
	if p.err != nil {
		return
	}
	n, err := p.w.Write(b)
	p.off += int64(n)
	p.err = err
}

func (p *Writer) newObj() int {
	n := p.next
	p.next++
	return n
}

func (p *Writer) begin(num int) {
	p.offsets[num] = p.off
	p.raw(strconv.Itoa(num) + " 0 obj\n")
}

func (p *Writer) stream(num int, dict string, data []byte) {
	p.begin(num)
	p.raw("<<" + dict + " /Length " + strconv.Itoa(len(data)) + ">>\nstream\n")
	p.bytes(data)
	p.raw("\nendstream\nendobj\n")
}

// Has diz se uma etiqueta com essa chave já está no PDF (não precisa desenhar de novo).
func (p *Writer) Has(key string) bool {
	if key == "" {
		return false
	}
	_, ok := p.images[key]
	return ok
}

// Count devolve quantas etiquetas já entraram.
func (p *Writer) Count() int { return p.count }

// Add coloca uma etiqueta. Se a chave já existe, img pode ser nil: a imagem gravada é reaproveitada.
func (p *Writer) Add(key string, img image.Image) error {
	if p.err != nil {
		return p.err
	}
	x, ok := p.images[key]
	if !ok || key == "" {
		if img == nil {
			return fmt.Errorf("etiqueta sem imagem")
		}
		var err error
		if x, err = p.writeImage(img); err != nil {
			return err
		}
		if key != "" {
			p.images[key] = x
		}
	}
	p.count++
	switch p.layout.Mode {
	case "a4":
		p.placeA4(x)
	case "personalizado":
		pw, ph := p.layout.WidthMM, p.layout.HeightMM
		w, h := x.wMM, x.hMM
		if k := math.Min(pw/w, ph/h); k < 1 {
			w, h = w*k, h*k
		}
		p.page(pw, ph, map[string]int{x.resourceID: x.num}, drawOp(x.resourceID, (pw-w)/2, (ph-h)/2, w, h, ph))
	default: // "etiqueta"
		p.page(x.wMM, x.hMM, map[string]int{x.resourceID: x.num}, drawOp(x.resourceID, 0, 0, x.wMM, x.hMM, x.hMM))
	}
	return p.err
}

// writeImage grava a imagem em preto e branco puro (1 bit por ponto), comprimida.
// É o que a impressora térmica imprime, e deixa o arquivo bem menor que em tons de cinza.
func (p *Writer) writeImage(img image.Image) (xobj, error) {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return xobj{}, fmt.Errorf("etiqueta vazia")
	}
	var buf bytes.Buffer
	zw, _ := zlib.NewWriterLevel(&buf, zlib.BestCompression)
	row := make([]byte, (w+7)/8)
	gray, isGray := img.(*image.Gray)
	for y := 0; y < h; y++ {
		for i := range row {
			row[i] = 0
		}
		for x := 0; x < w; x++ {
			var v uint8
			if isGray {
				v = gray.Pix[(y+b.Min.Y-gray.Rect.Min.Y)*gray.Stride+(x+b.Min.X-gray.Rect.Min.X)]
			} else {
				v = color.GrayModel.Convert(img.At(b.Min.X+x, b.Min.Y+y)).(color.Gray).Y
			}
			if v >= 128 { // 1 = branco, 0 = preto
				row[x/8] |= 0x80 >> (x % 8)
			}
		}
		if _, err := zw.Write(row); err != nil {
			return xobj{}, err
		}
	}
	if err := zw.Close(); err != nil {
		return xobj{}, err
	}
	num := p.newObj()
	p.stream(num, fmt.Sprintf("/Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /DeviceGray /BitsPerComponent 1 /Filter /FlateDecode", w, h), buf.Bytes())
	return xobj{num: num, wMM: float64(w) / zpl.DotsPerMM, hMM: float64(h) / zpl.DotsPerMM, resourceID: "I" + strconv.Itoa(num)}, p.err
}

func f(v float64) string { return strconv.FormatFloat(v, 'f', 3, 64) }

// drawOp desenha a imagem em (x, y) mm a partir do canto de cima, numa página de altura ph mm.
func drawOp(id string, x, y, w, h, ph float64) string {
	return "q " + f(w*ptPerMM) + " 0 0 " + f(h*ptPerMM) + " " + f(x*ptPerMM) + " " + f((ph-y-h)*ptPerMM) + " cm /" + id + " Do Q\n"
}

func (p *Writer) page(wMM, hMM float64, res map[string]int, ops string) {
	content := p.newObj()
	p.stream(content, "", []byte(ops))
	var r strings.Builder
	for id, num := range res {
		r.WriteString("/" + id + " " + strconv.Itoa(num) + " 0 R ")
	}
	num := p.newObj()
	p.begin(num)
	p.raw("<</Type /Page /Parent 2 0 R /MediaBox [0 0 " + f(wMM*ptPerMM) + " " + f(hMM*ptPerMM) + "] /Resources <</XObject <<" + r.String() + ">> >> /Contents " + strconv.Itoa(content) + " 0 R>>\nendobj\n")
	p.pages = append(p.pages, num)
}

func (p *Writer) placeA4(x xobj) {
	w, h := x.wMM, x.hMM
	if k := math.Min((a4W-2*a4Margin)/w, (a4H-2*a4Margin)/h); k < 1 {
		w, h = w*k, h*k
	}
	if !p.a4Open {
		p.a4Open, p.x, p.y, p.h = true, a4Margin, a4Margin, 0
		p.a4Ops.Reset()
		p.a4Res = map[string]int{}
	}
	if p.x+w > a4W-a4Margin {
		p.x, p.y, p.h = a4Margin, p.y+p.h+a4Gap, 0
	}
	if p.y+h > a4H-a4Margin {
		p.flushA4()
		p.a4Open, p.x, p.y, p.h = true, a4Margin, a4Margin, 0
		p.a4Ops.Reset()
		p.a4Res = map[string]int{}
	}
	p.a4Res[x.resourceID] = x.num
	p.a4Ops.WriteString(drawOp(x.resourceID, p.x, p.y, w, h, a4H))
	// linha de corte cinza clara, 0,1 mm
	p.a4Ops.WriteString("q 0.745 G " + f(0.1*ptPerMM) + " w " + f(p.x*ptPerMM) + " " + f((a4H-p.y-h)*ptPerMM) + " " + f(w*ptPerMM) + " " + f(h*ptPerMM) + " re S Q\n")
	p.x += w + a4Gap
	p.h = math.Max(p.h, h)
}

func (p *Writer) flushA4() {
	if p.a4Open {
		p.page(a4W, a4H, p.a4Res, p.a4Ops.String())
		p.a4Open = false
	}
}

// Close termina o PDF (páginas, catálogo e índice). O destino não é fechado.
func (p *Writer) Close() error {
	if p.err != nil {
		return p.err
	}
	if p.count == 0 {
		return fmt.Errorf("nenhuma etiqueta para exportar")
	}
	p.flushA4()
	var kids strings.Builder
	for _, n := range p.pages {
		kids.WriteString(strconv.Itoa(n) + " 0 R ")
	}
	p.begin(2)
	p.raw("<</Type /Pages /Kids [" + kids.String() + "] /Count " + strconv.Itoa(len(p.pages)) + ">>\nendobj\n")
	p.begin(1)
	p.raw("<</Type /Catalog /Pages 2 0 R>>\nendobj\n")
	info := p.newObj()
	p.begin(info)
	p.raw("<</Creator (OficinaZPL) /Producer (OficinaZPL)>>\nendobj\n")

	xref := p.off
	p.raw("xref\n0 " + strconv.Itoa(p.next) + "\n0000000000 65535 f \n")
	for i := 1; i < p.next; i++ {
		p.raw(fmt.Sprintf("%010d 00000 n \n", p.offsets[i]))
	}
	p.raw("trailer\n<</Size " + strconv.Itoa(p.next) + " /Root 1 0 R /Info " + strconv.Itoa(info) + " 0 R>>\nstartxref\n" + strconv.FormatInt(xref, 10) + "\n%%EOF\n")
	if p.err != nil {
		return p.err
	}
	return p.w.Flush()
}

// Write gera o PDF de uma lista de imagens já desenhadas (atalho para poucas etiquetas).
func Write(w io.Writer, images []image.Image, layout Layout) error {
	if len(images) == 0 {
		return fmt.Errorf("nenhuma etiqueta para exportar")
	}
	pw, err := NewWriter(w, layout)
	if err != nil {
		return err
	}
	for _, img := range images {
		if err := pw.Add("", img); err != nil {
			return err
		}
	}
	return pw.Close()
}
