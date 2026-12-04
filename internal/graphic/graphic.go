// Package graphic transforma imagens (PNG, JPG, logos, fotos) em gráficos de
// impressora térmica: ZPL (^GFA comprimido), TSPL (TSC) e EPL2 (Zebra antigas).
//
// O caminho é sempre o mesmo: encaixar a imagem no tamanho da etiqueta (Fit),
// passar para preto e branco (ToMono) e gerar os comandos da linguagem escolhida.
package graphic

import (
	"fmt"
	"image"
	"image/color"
	"strconv"
	"strings"

	"golang.org/x/image/draw"

	"github.com/gabrielfelizardoo/oficinazpl/internal/zpl"
)

// Mono é um bitmap de 1 bit por ponto. Cada linha ocupa um número inteiro de
// bytes (a sobra à direita fica em 0). Bit 1 = PRETO (ponto impresso), igual
// ao ^GF do ZPL. O bit mais significativo de cada byte é o ponto mais à esquerda.
type Mono struct {
	W, H int
	Bits []byte
}

// NewMono cria um bitmap todo branco.
func NewMono(w, h int) Mono {
	if w < 0 {
		w = 0
	}
	if h < 0 {
		h = 0
	}
	m := Mono{W: w, H: h}
	m.Bits = make([]byte, m.BytesPerRow()*h)
	return m
}

// BytesPerRow é quantos bytes cada linha ocupa.
func (m Mono) BytesPerRow() int { return (m.W + 7) / 8 }

// At diz se o ponto (x,y) é preto. Fora do bitmap é branco.
func (m Mono) At(x, y int) bool {
	if x < 0 || y < 0 || x >= m.W || y >= m.H {
		return false
	}
	return m.Bits[y*m.BytesPerRow()+x/8]&(0x80>>uint(x%8)) != 0
}

// Set pinta (black=true) ou apaga o ponto (x,y). Fora do bitmap não faz nada.
func (m Mono) Set(x, y int, black bool) {
	if x < 0 || y < 0 || x >= m.W || y >= m.H {
		return
	}
	i := y*m.BytesPerRow() + x/8
	bit := byte(0x80 >> uint(x%8))
	if black {
		m.Bits[i] |= bit
	} else {
		m.Bits[i] &^= bit
	}
}

// Options controla a conversão de LabelImage.
type Options struct {
	// AutoRotate gira a imagem 90° quando isso faz ela ocupar mais da etiqueta.
	AutoRotate bool
	// Dither usa Floyd–Steinberg (bom para fotos e logos com degradê).
	// Desligado, usa corte simples, que é o melhor para códigos de barras.
	Dither bool
	// Threshold é o limite de cinza (0–255) abaixo do qual o ponto fica preto. 0 = 128.
	Threshold uint8
}

// Fit devolve uma imagem branca de wDots×hDots com img reduzida/ampliada
// (mantendo a proporção) e centralizada. Partes transparentes viram branco.
// Com autoRotate, a imagem é girada 90° quando isso preenche melhor a etiqueta
// (por exemplo, imagem deitada numa etiqueta em pé).
func Fit(img image.Image, wDots, hDots int, autoRotate bool) image.Image {
	if wDots < 1 {
		wDots = 1
	}
	if hDots < 1 {
		hDots = 1
	}
	dst := image.NewRGBA(image.Rect(0, 0, wDots, hDots))
	draw.Draw(dst, dst.Bounds(), image.White, image.Point{}, draw.Src)
	if img == nil || img.Bounds().Empty() {
		return dst
	}
	src := img
	sw, sh := src.Bounds().Dx(), src.Bounds().Dy()
	if autoRotate && fillRatio(sh, sw, wDots, hDots) > fillRatio(sw, sh, wDots, hDots)*1.01 {
		src = rotate90(src)
		sw, sh = sh, sw
	}
	// Escala que faz caber inteira, mantendo a proporção.
	tw, th := wDots, sh*wDots/sw
	if th > hDots {
		tw, th = sw*hDots/sh, hDots
	}
	tw, th = max(tw, 1), max(th, 1)
	x0, y0 := (wDots-tw)/2, (hDots-th)/2
	r := image.Rect(x0, y0, x0+tw, y0+th)
	draw.CatmullRom.Scale(dst, r, src, src.Bounds(), draw.Over, nil)
	return dst
}

// fillRatio é a fração da etiqueta coberta pela imagem sw×sh depois de encaixada.
func fillRatio(sw, sh, w, h int) float64 {
	s := min(float64(w)/float64(sw), float64(h)/float64(sh))
	return float64(sw) * s * float64(sh) * s / (float64(w) * float64(h))
}

// rotate90 gira a imagem 90° no sentido horário.
func rotate90(img image.Image) image.Image {
	b := img.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, b.Dy(), b.Dx()))
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			out.Set(b.Max.Y-1-y, x-b.Min.X, img.At(x, y))
		}
	}
	return out
}

// luminance devolve o cinza (0–255) do ponto como se estivesse sobre papel branco.
func luminance(c color.Color) int {
	r, g, b, a := c.RGBA() // pré-multiplicado por alfa
	bg := 0xffff - a
	r, g, b = r+bg, g+bg, b+bg
	return int((19595*r + 38470*g + 7471*b + 1<<15) >> 24)
}

// ToMono passa a imagem para preto e branco. Pontos com cinza abaixo de
// threshold ficam pretos (threshold 0 = 128). Com dither, usa Floyd–Steinberg,
// que imita tons de cinza com pontos espalhados (fotos e logos); sem dither,
// é corte simples, que deixa as barras dos códigos nítidas.
func ToMono(img image.Image, threshold uint8, dither bool) Mono {
	if threshold == 0 {
		threshold = 128
	}
	if img == nil {
		return NewMono(0, 0)
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	m := NewMono(w, h)
	t := int(threshold)
	if !dither {
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				if luminance(img.At(b.Min.X+x, b.Min.Y+y)) < t {
					m.Set(x, y, true)
				}
			}
		}
		return m
	}
	// Floyd–Steinberg com duas linhas de erro (valores em 1/16 de nível de cinza).
	cur := make([]int, w+2)
	next := make([]int, w+2)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			v := luminance(img.At(b.Min.X+x, b.Min.Y+y)) + cur[x+1]/16
			out := 255
			if v < t {
				out = 0
				m.Set(x, y, true)
			}
			e := v - out
			cur[x+2] += e * 7
			next[x] += e * 3
			next[x+1] += e * 5
			next[x+2] += e * 1
		}
		cur, next = next, cur
		clear(next)
	}
	return m
}

// Contagens de repetição da compressão ASCII do ZPL.
const (
	lowCounts  = "GHIJKLMNOPQRSTUVWXY"  // 1..19
	highCounts = "ghijklmnopqrstuvwxyz" // 20, 40, ..., 400
	maxChunk   = 400 + 19               // maior repetição numa única contagem
	hexDigits  = "0123456789ABCDEF"
)

// repeatCount escreve o prefixo de repetição de n (1..419), ex.: 21 = "gG", 22 = "gH".
func repeatCount(sb *strings.Builder, n int) {
	if n >= 20 {
		sb.WriteByte(highCounts[n/20-1])
		n %= 20
	}
	if n > 0 {
		sb.WriteByte(lowCounts[n-1])
	}
}

// rowHex devolve a linha y em hexadecimal maiúsculo.
func rowHex(m Mono, y int) []byte {
	bpr := m.BytesPerRow()
	row := m.Bits[y*bpr : (y+1)*bpr]
	out := make([]byte, 2*bpr)
	for i, v := range row {
		out[2*i] = hexDigits[v>>4]
		out[2*i+1] = hexDigits[v&15]
	}
	return out
}

// GFA devolve o corpo do campo gráfico ZPL "^GFA,total,total,bytesPorLinha,DADOS"
// com a compressão ASCII do ZPL:
//   - G–Y repetem o próximo caractere 1–19 vezes; g–z, 20, 40, …, 400 (combináveis: "gG" = 21);
//   - "," = o resto da linha é zero (branco);
//   - ":" = linha igual à anterior.
//
// O "!" (resto da linha com uns) não é gerado de propósito: impressoras e
// visualizadores divergem se ele vale "F" ou "1" em hexadecimal; uma repetição
// de "F" (ex.: "zF") dá o mesmo resultado sem ambiguidade.
func GFA(m Mono) string {
	bpr := m.BytesPerRow()
	total := bpr * m.H
	var sb strings.Builder
	fmt.Fprintf(&sb, "^GFA,%d,%d,%d,", total, total, bpr)
	if bpr == 0 {
		return sb.String()
	}
	var prev []byte
	for y := 0; y < m.H; y++ {
		row := rowHex(m, y)
		if prev != nil && string(row) == string(prev) {
			sb.WriteByte(':')
			continue
		}
		prev = row
		// Zeros no fim da linha viram ",".
		end := len(row)
		for end > 0 && row[end-1] == '0' {
			end--
		}
		for i := 0; i < end; {
			j := i
			for j < end && row[j] == row[i] {
				j++
			}
			n := j - i
			for n > 0 {
				c := min(n, maxChunk)
				if c <= 2 {
					sb.WriteString(strings.Repeat(string(row[i]), c))
				} else {
					repeatCount(&sb, c)
					sb.WriteByte(row[i])
				}
				n -= c
			}
			i = j
		}
		if end < len(row) {
			sb.WriteByte(',')
		}
	}
	return sb.String()
}

// GFAPlain devolve o mesmo campo gráfico sem compressão (hexadecimal puro),
// para impressoras ou programas que não entendem a compressão ASCII.
func GFAPlain(m Mono) string {
	bpr := m.BytesPerRow()
	total := bpr * m.H
	var sb strings.Builder
	fmt.Fprintf(&sb, "^GFA,%d,%d,%d,", total, total, bpr)
	for y := 0; y < m.H; y++ {
		sb.Write(rowHex(m, y))
	}
	return sb.String()
}

// ZPLLabel monta uma etiqueta ZPL completa com o bitmap no canto superior esquerdo.
func ZPLLabel(m Mono, wMM, hMM float64) string {
	return fmt.Sprintf("^XA^PW%d^LL%d^FO0,0%s^FS^XZ", zpl.Dots(wMM), zpl.Dots(hMM), GFA(m))
}

// rawBits devolve os bytes do bitmap na convenção "0 = preto" (TSPL/EPL2),
// ou na convenção "1 = preto" quando invert é verdadeiro.
func rawBits(m Mono, invert bool) []byte {
	out := make([]byte, len(m.Bits))
	for i, v := range m.Bits {
		if invert {
			out[i] = v
		} else {
			out[i] = ^v
		}
	}
	return out
}

// rotate180 devolve o bitmap girado meia volta.
func rotate180(m Mono) Mono {
	r := NewMono(m.W, m.H)
	for y := 0; y < m.H; y++ {
		for x := 0; x < m.W; x++ {
			if m.At(x, y) {
				r.Set(m.W-1-x, m.H-1-y, true)
			}
		}
	}
	return r
}

func mm(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

// TSPL monta um trabalho para impressoras TSC (linguagem TSPL/TSPL2) com o
// bitmap no canto superior esquerdo.
//
// Polaridade: no BITMAP do TSPL um bit 0 imprime PRETO e um bit 1 fica BRANCO
// (o contrário do ZPL), conforme o manual da TSC e as bibliotecas conhecidas.
// Por isso os bits do Mono são invertidos. invert=true envia os bits como
// estão (1 = preto), para impressoras/clones que se comportam ao contrário.
// Os bits de sobra no fim de cada linha seguem a mesma regra (ficam brancos).
//
// Orientação igual à do driver oficial da Elgin/4BARCODE (DIRECTION 0,0 e
// REFERENCE 0,0): a Elgin L42DT ignora o BITMAP com DIRECTION 1 e solta a
// etiqueta em branco. Para a etiqueta sair na mesma posição de antes (a do
// DIRECTION 1, que é a do ZPL), a imagem é girada 180° aqui. O BITMAP fica no
// modo 0 (sobrescrever): na L42DT o CLS não limpa a etiqueta anterior, e no
// modo 1 (OR) a imagem nova sai misturada com a velha.
func TSPL(m Mono, wMM, hMM, gapMM float64, invert bool) []byte {
	m = rotate180(m)
	var b []byte
	b = append(b, "SIZE "+mm(wMM)+" mm,"+mm(hMM)+" mm\r\n"...)
	b = append(b, "GAP "+mm(gapMM)+" mm,0\r\n"...)
	b = append(b, "DIRECTION 0,0\r\n"...)
	b = append(b, "REFERENCE 0,0\r\n"...)
	b = append(b, "CLS\r\n"...)
	b = append(b, fmt.Sprintf("BITMAP 0,0,%d,%d,0,", m.BytesPerRow(), m.H)...)
	b = append(b, rawBits(m, invert)...)
	b = append(b, "\r\n"...)
	b = append(b, "PRINT 1,1\r\n"...)
	return b
}

// EPL monta um trabalho EPL2 (Zebra antigas, ex.: LP/TLP 2844) com o bitmap no
// canto superior esquerdo.
//
// Polaridade: no comando GW do EPL2 um bit 0 imprime PRETO e um bit 1 fica
// BRANCO, então os bits do Mono são invertidos. invert=true envia os bits como
// estão (1 = preto), para impressoras que se comportam ao contrário.
func EPL(m Mono, wMM, hMM float64, invert bool) []byte {
	var b []byte
	b = append(b, fmt.Sprintf("\nN\nq%d\nQ%d,24\nGW0,0,%d,%d,", zpl.Dots(wMM), zpl.Dots(hMM), m.BytesPerRow(), m.H)...)
	b = append(b, rawBits(m, invert)...)
	b = append(b, "\nP1\n"...)
	return b
}

// LabelImage encaixa a imagem na etiqueta, passa para preto e branco e devolve
// a etiqueta ZPL pronta.
func LabelImage(img image.Image, wMM, hMM float64, opts Options) string {
	fit := Fit(img, zpl.Dots(wMM), zpl.Dots(hMM), opts.AutoRotate)
	return ZPLLabel(ToMono(fit, opts.Threshold, opts.Dither), wMM, hMM)
}

// Gray converte o bitmap em imagem de tons de cinza (preto = 0, branco = 255).
func (m Mono) Gray() *image.Gray {
	g := image.NewGray(image.Rect(0, 0, m.W, m.H))
	for i := range g.Pix {
		g.Pix[i] = 255
	}
	bpr := m.BytesPerRow()
	for y := 0; y < m.H; y++ {
		row := m.Bits[y*bpr : (y+1)*bpr]
		for x := 0; x < m.W; x++ {
			if row[x/8]&(0x80>>uint(x%8)) != 0 {
				g.Pix[y*g.Stride+x] = 0
			}
		}
	}
	return g
}
