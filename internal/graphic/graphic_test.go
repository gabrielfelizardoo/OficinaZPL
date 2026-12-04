package graphic

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"strconv"
	"strings"
	"testing"

	"github.com/gabrielfelizardoo/oficinazpl/internal/render"
	"github.com/gabrielfelizardoo/oficinazpl/internal/zpl"
)

// sintetica desenha uma imagem de teste: retângulos pretos, uma diagonal e
// blocos parecidos com texto, sobre fundo branco.
func sintetica(w, h int) *image.Gray {
	img := image.NewGray(image.Rect(0, 0, w, h))
	draw.Draw(img, img.Bounds(), image.White, image.Point{}, draw.Src)
	fill := func(x0, y0, x1, y1 int) {
		draw.Draw(img, image.Rect(x0, y0, x1, y1), image.Black, image.Point{}, draw.Src)
	}
	fill(10, 10, 150, 60)
	fill(w-90, h-120, w-20, h-30)
	for i := 0; i < min(w, h); i++ {
		img.SetGray(i, i, color.Gray{})
		if i+1 < w {
			img.SetGray(i+1, i, color.Gray{})
		}
	}
	// "texto": blocos pequenos com espaços irregulares.
	for line := 0; line < 6; line++ {
		y := 100 + line*22
		x := 20
		for k := 0; x < w-40; k++ {
			cw := 6 + (k*7+line*3)%9
			fill(x, y, x+cw, y+14)
			x += cw + 3 + (k%3)*2
		}
	}
	// Barras verticais de larguras variadas (tipo código de barras).
	x := 30
	for k := 0; x < w-30; k++ {
		bw := 2 + k%4
		fill(x, h-80, x+bw, h-20)
		x += bw + 1 + (k*5)%3
	}
	return img
}

// decodeGFA é um decodificador independente da compressão ASCII do ZPL.
// Implementa o "!" como "resto da linha com F" (todos os pontos pretos).
func decodeGFA(t *testing.T, s string) Mono {
	t.Helper()
	parts := strings.SplitN(s, ",", 5)
	if len(parts) != 5 || parts[0] != "^GFA" {
		t.Fatalf("cabeçalho inválido: %.40q", s)
	}
	total, _ := strconv.Atoi(parts[1])
	bpr, _ := strconv.Atoi(parts[3])
	data := parts[4]
	rowLen := 2 * bpr
	var out, line, prev []byte
	count := 0
	flush := func() {
		if len(line) == rowLen {
			out = append(out, line...)
			prev, line = line, nil
		}
	}
	for i := 0; i < len(data); i++ {
		c := data[i]
		switch {
		case c >= 'G' && c <= 'Y':
			count += int(c-'G') + 1
		case c >= 'g' && c <= 'z':
			count += (int(c-'g') + 1) * 20
		case c == ',':
			for len(line) < rowLen {
				line = append(line, '0')
			}
			flush()
		case c == '!':
			for len(line) < rowLen {
				line = append(line, 'F')
			}
			flush()
		case c == ':':
			if prev == nil {
				t.Fatal("':' na primeira linha")
			}
			line = append([]byte(nil), prev...)
			flush()
		default:
			n := max(count, 1)
			count = 0
			for k := 0; k < n; k++ {
				line = append(line, c)
				if len(line) > rowLen {
					t.Fatalf("linha passou do tamanho em %d", i)
				}
			}
			flush()
		}
	}
	if len(line) != 0 {
		t.Fatalf("linha incompleta no fim (%d de %d)", len(line), rowLen)
	}
	raw, err := hex.DecodeString(string(out))
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) != total {
		t.Fatalf("decodificou %d bytes, esperado %d", len(raw), total)
	}
	return Mono{W: bpr * 8, H: total / max(bpr, 1), Bits: raw}
}

func sameBits(t *testing.T, a, b Mono) {
	t.Helper()
	if !bytes.Equal(a.Bits, b.Bits) {
		t.Fatalf("bitmaps diferentes")
	}
}

func TestMonoAtSet(t *testing.T) {
	m := NewMono(10, 3)
	if m.BytesPerRow() != 2 || len(m.Bits) != 6 {
		t.Fatalf("tamanho errado: %d %d", m.BytesPerRow(), len(m.Bits))
	}
	m.Set(0, 0, true)
	m.Set(9, 2, true)
	if !m.At(0, 0) || !m.At(9, 2) || m.At(1, 0) || m.At(10, 2) || m.At(-1, 0) {
		t.Fatal("At/Set incoerentes")
	}
	if m.Bits[0] != 0x80 || m.Bits[5] != 0x40 {
		t.Fatalf("bits: % x", m.Bits)
	}
}

func TestGFADecoderRoundTrip(t *testing.T) {
	src := ToMono(sintetica(403, 300), 0, false)
	sameBits(t, decodeGFA(t, GFA(src)), src)
	sameBits(t, decodeGFA(t, GFAPlain(src)), src)

	// Casos de borda: tudo branco, tudo preto, linhas longas (>419 repetições).
	for _, w := range []int{1, 8, 9, 2000} {
		for _, black := range []bool{false, true} {
			m := NewMono(w, 5)
			for y := 0; y < m.H; y++ {
				for x := 0; x < m.W; x++ {
					m.Set(x, y, black)
				}
			}
			m.Set(0, 3, !black)
			sameBits(t, decodeGFA(t, GFA(m)), m)
		}
	}
}

func TestGFARepeatCounts(t *testing.T) {
	var sb strings.Builder
	for _, c := range []struct {
		n    int
		want string
	}{{1, "G"}, {19, "Y"}, {20, "g"}, {21, "gG"}, {22, "gH"}, {400, "z"}, {419, "zY"}} {
		sb.Reset()
		repeatCount(&sb, c.n)
		if sb.String() != c.want {
			t.Errorf("repeatCount(%d) = %q, quer %q", c.n, sb.String(), c.want)
		}
	}
	m := NewMono(16, 2) // duas linhas brancas → ",:"
	if got := GFA(m); got != "^GFA,4,4,2,,:" {
		t.Fatalf("GFA = %q", got)
	}
}

func TestZPLRoundTripZebrash(t *testing.T) {
	const wMM, hMM = 60.0, 40.0
	src := ToMono(Fit(sintetica(500, 330), zpl.Dots(wMM), zpl.Dots(hMM), false), 0, false)
	label := ZPLLabel(src, wMM, hMM)
	if !strings.Contains(label, "^PW480^LL320^FO0,0^GFA,") {
		t.Fatalf("cabeçalho inesperado: %.60s", label)
	}
	img, err := render.Image(render.Request{Raw: label, Adjust: zpl.Adjust{Size: &zpl.Size{WidthMM: wMM, HeightMM: hMM}}})
	if err != nil {
		t.Fatal(err)
	}
	b := img.Bounds()
	mismatch, total, black := 0, 0, 0
	for y := 0; y < src.H; y++ {
		for x := 0; x < src.W; x++ {
			if x >= b.Dx() || y >= b.Dy() {
				continue
			}
			got := color.GrayModel.Convert(img.At(b.Min.X+x, b.Min.Y+y)).(color.Gray).Y < 128
			if src.At(x, y) {
				black++
			}
			if got != src.At(x, y) {
				mismatch++
			}
			total++
		}
	}
	if black == 0 || total < src.W*src.H*9/10 {
		t.Fatalf("teste sem conteúdo: black=%d total=%d", black, total)
	}
	if mismatch*100 > total {
		t.Fatalf("diferença %d de %d pontos (%.2f%%)", mismatch, total, 100*float64(mismatch)/float64(total))
	}
	t.Logf("zebrash: %d pontos diferentes de %d (%d pretos)", mismatch, total, black)
}

func TestCompression(t *testing.T) {
	img := image.NewGray(image.Rect(0, 0, 800, 1200))
	draw.Draw(img, img.Bounds(), image.White, image.Point{}, draw.Src)
	draw.Draw(img, image.Rect(40, 40, 760, 140), image.Black, image.Point{}, draw.Src)
	draw.Draw(img, image.Rect(100, 600, 300, 640), image.Black, image.Point{}, draw.Src)
	for i := 0; i < 400; i++ {
		img.SetGray(200+i, 700+i, color.Gray{})
	}
	m := ToMono(img, 0, false)
	c, p := len(GFA(m)), len(GFAPlain(m))
	if c*10 > p {
		t.Fatalf("comprimido %d vs puro %d: menos de 10×", c, p)
	}
	t.Logf("comprimido %d bytes, puro %d bytes (%.0f×)", c, p, float64(p)/float64(c))
	sameBits(t, decodeGFA(t, GFA(m)), m)
}

func blackBounds(img image.Image) image.Rectangle {
	m := ToMono(img, 0, false)
	r := image.Rectangle{}
	first := true
	for y := 0; y < m.H; y++ {
		for x := 0; x < m.W; x++ {
			if m.At(x, y) {
				p := image.Rect(x, y, x+1, y+1)
				if first {
					r, first = p, false
				} else {
					r = r.Union(p)
				}
			}
		}
	}
	return r
}

func TestFit(t *testing.T) {
	// Fonte deitada 200×100, toda preta, numa etiqueta em pé 100×200.
	src := image.NewGray(image.Rect(0, 0, 200, 100))
	out := Fit(src, 100, 200, false)
	if out.Bounds() != image.Rect(0, 0, 100, 200) {
		t.Fatalf("tamanho %v", out.Bounds())
	}
	r := blackBounds(out)
	if r.Dx() != 100 || r.Dy() < 48 || r.Dy() > 52 || r.Min.Y < 73 || r.Min.Y > 77 {
		t.Fatalf("sem girar: área preta %v (esperado 100×50 centralizado)", r)
	}
	if luminance(out.At(50, 5)) != 255 {
		t.Fatal("fundo deveria ser branco")
	}
	r = blackBounds(Fit(src, 100, 200, true))
	if r.Dx() < 98 || r.Dy() < 196 {
		t.Fatalf("girando: área preta %v (esperado quase toda a etiqueta)", r)
	}
	// Já na orientação certa: autoRotate não gira.
	tall := image.NewGray(image.Rect(0, 0, 50, 100))
	draw.Draw(tall, image.Rect(0, 0, 50, 10), image.White, image.Point{}, draw.Src) // topo branco
	a := ToMono(Fit(tall, 100, 200, true), 0, false)
	if a.At(50, 5) || !a.At(50, 195) {
		t.Fatal("imagem em pé não deveria ser girada")
	}
	// Transparente vira branco.
	if luminance(Fit(image.NewRGBA(image.Rect(0, 0, 10, 10)), 20, 20, false).At(10, 10)) != 255 {
		t.Fatal("transparente deveria virar branco")
	}
}

func TestToMonoDither(t *testing.T) {
	g := image.NewGray(image.Rect(0, 0, 256, 32))
	for y := 0; y < 32; y++ {
		for x := 0; x < 256; x++ {
			g.SetGray(x, y, color.Gray{Y: uint8(x)})
		}
	}
	count := func(m Mono, x0, x1 int) (blk, wht int) {
		for y := 0; y < m.H; y++ {
			for x := x0; x < x1; x++ {
				if m.At(x, y) {
					blk++
				} else {
					wht++
				}
			}
		}
		return
	}
	d := ToMono(g, 0, true)
	// Faixa do meio (cinza ~50%) precisa ter as duas cores misturadas.
	b, w := count(d, 96, 160)
	if b == 0 || w == 0 || b*10 < (b+w)*3 || b*10 > (b+w)*7 {
		t.Fatalf("dither no meio: %d pretos, %d brancos", b, w)
	}
	// Corte simples: metade esquerda toda preta, direita toda branca.
	h := ToMono(g, 0, false)
	if b, w := count(h, 0, 128); w != 0 || b == 0 {
		t.Fatalf("corte: esquerda %d/%d", b, w)
	}
	if b, _ := count(h, 128, 256); b != 0 {
		t.Fatalf("corte: direita tem %d pretos", b)
	}
	// Threshold personalizado.
	if b, _ := count(ToMono(g, 64, false), 64, 256); b != 0 {
		t.Fatal("threshold 64 não respeitado")
	}
}

func testMono() Mono {
	m := NewMono(20, 3) // 3 bytes por linha, 4 bits de sobra
	m.Set(0, 0, true)
	m.Set(19, 2, true)
	return m
}

func TestTSPL(t *testing.T) {
	m := testMono()
	job := TSPL(m, 50, 30, 2, false)
	head := "SIZE 50 mm,30 mm\r\nGAP 2 mm,0\r\nDIRECTION 0,0\r\nREFERENCE 0,0\r\nCLS\r\nBITMAP 0,0,3,3,0,"
	if !bytes.HasPrefix(job, []byte(head)) {
		t.Fatalf("cabeçalho: %q", job[:min(len(job), 80)])
	}
	tail := "\r\nPRINT 1,1\r\n"
	if !bytes.HasSuffix(job, []byte(tail)) {
		t.Fatalf("final: %q", job[len(job)-20:])
	}
	data := job[len(head) : len(job)-len(tail)]
	if len(data) != m.BytesPerRow()*m.H {
		t.Fatalf("dados com %d bytes, esperado %d", len(data), m.BytesPerRow()*m.H)
	}
	// 0 = preto: o primeiro ponto preto vira bit 0, o resto 1.
	if data[0] != 0x7F || data[1] != 0xFF || data[8] != 0xEF {
		t.Fatalf("polaridade TSPL: % x", data)
	}
	inv := TSPL(m, 50, 30, 2, true)
	invData := inv[len(head) : len(inv)-len(tail)]
	for i := range data {
		if invData[i] != ^data[i] {
			t.Fatalf("invert não inverteu o byte %d", i)
		}
	}
	if !bytes.Equal(invData, m.Bits) {
		t.Fatal("invert deveria mandar os bits como no Mono")
	}
	if s := string(TSPL(m, 101.6, 152.4, 0, false)); !strings.HasPrefix(s, "SIZE 101.6 mm,152.4 mm\r\nGAP 0 mm,0\r\n") {
		t.Fatalf("decimais: %q", s[:40])
	}
}

func TestEPL(t *testing.T) {
	m := testMono()
	job := EPL(m, 50, 30, false)
	head := fmt.Sprintf("\nN\nq%d\nQ%d,24\nGW0,0,3,3,", 400, 240)
	if !bytes.HasPrefix(job, []byte(head)) {
		t.Fatalf("cabeçalho: %q", job[:min(len(job), 60)])
	}
	tail := "\nP1\n"
	if !bytes.HasSuffix(job, []byte(tail)) {
		t.Fatal("final errado")
	}
	data := job[len(head) : len(job)-len(tail)]
	if len(data) != 9 {
		t.Fatalf("dados com %d bytes", len(data))
	}
	if data[0] != 0x7F || data[8] != 0xEF {
		t.Fatalf("polaridade EPL: % x", data)
	}
	inv := EPL(m, 50, 30, true)
	if !bytes.Equal(inv[len(head):len(inv)-len(tail)], m.Bits) {
		t.Fatal("invert deveria mandar os bits como no Mono")
	}
}

func TestLabelImage(t *testing.T) {
	s := LabelImage(sintetica(300, 200), 50, 25, Options{AutoRotate: true, Dither: true})
	if !strings.HasPrefix(s, "^XA^PW400^LL200^FO0,0^GFA,10000,10000,50,") || !strings.HasSuffix(s, "^FS^XZ") {
		t.Fatalf("etiqueta: %.70s", s)
	}
}

func TestTSPLRotates180(t *testing.T) {
	m := NewMono(20, 3)
	m.Set(0, 0, true) // canto de cima à esquerda vira canto de baixo à direita
	job := TSPL(m, 50, 30, 2, false)
	i := bytes.Index(job, []byte("BITMAP 0,0,3,3,0,")) + len("BITMAP 0,0,3,3,0,")
	data := job[i : i+9]
	if data[0] != 0xFF || data[8] != 0xEF {
		t.Fatalf("giro de 180°: % x", data)
	}
}
