// Gera exemplos/aviso-fragil-100x150.zpl: o título e os desenhos viram imagem (^GFA)
// para ficarem iguais em qualquer impressora; os textos menores usam a fonte da impressora.
//
//	go run ./exemplos/gerar-fragil
package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"os"
	"strings"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"

	"github.com/gabrielfelizardoo/oficinazpl/internal/graphic"
)

// shape desenha uma figura com 4x4 amostras por ponto, para as curvas saírem lisas.
func shape(w, h int, inside func(x, y float64) int) graphic.Mono {
	m := graphic.NewMono(w, h)
	const ss = 4
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			n := 0
			for sy := 0; sy < ss; sy++ {
				for sx := 0; sx < ss; sx++ {
					if inside(float64(x)+(float64(sx)+.5)/ss, float64(y)+(float64(sy)+.5)/ss) > 0 {
						n++
					}
				}
			}
			m.Set(x, y, n*2 >= ss*ss)
		}
	}
	return m
}

func distSeg(px, py, ax, ay, bx, by float64) float64 {
	dx, dy := bx-ax, by-ay
	t := math.Max(0, math.Min(1, ((px-ax)*dx+(py-ay)*dy)/(dx*dx+dy*dy)))
	return math.Hypot(px-ax-t*dx, py-ay-t*dy)
}

// Taça: bojo cheio, haste, pé e uma rachadura em branco.
func taca() graphic.Mono {
	const w, h, cx = 300, 420.0, 150.0
	crack := [][2]float64{{cx - 18, -5}, {cx + 22, 52}, {cx - 14, 100}, {cx + 26, 150}}
	return shape(w, int(h), func(x, y float64) int {
		for i := 0; i+1 < len(crack); i++ {
			if distSeg(x, y, crack[i][0], crack[i][1], crack[i+1][0], crack[i+1][1]) < 6 {
				return 0
			}
		}
		dx := math.Abs(x - cx)
		switch {
		case y < 40: // borda reta do bojo
			if dx <= 125 {
				return 1
			}
		case y < 225: // fundo arredondado
			t := (y - 40) / 185
			if dx <= 125*math.Sqrt(1-t*t) {
				return 1
			}
		}
		if y >= 200 && y <= 392 { // haste, que alarga perto do pé
			hw := 9.0 + math.Max(0, y-350)*0.45
			if dx <= hw {
				return 1
			}
		}
		if e := (dx/100)*(dx/100) + ((y-395)/18)*((y-395)/18); e <= 1 && y >= 380 { // pé
			return 1
		}
		return 0
	})
}

// Setas "este lado para cima": duas setas cheias sobre uma barra (como o símbolo da ISO 780).
func setas() graphic.Mono {
	const w, h = 480, 190
	arrow := func(x, y, cx float64) bool {
		dx := math.Abs(x - cx)
		if y >= 0 && y <= 85 && dx <= 75*y/85 {
			return true
		}
		return y > 84 && y <= 165 && dx <= 24
	}
	return shape(w, h, func(x, y float64) int {
		if arrow(x, y, 120) || arrow(x, y, 360) || (y >= 174 && y <= 188 && x >= 30 && x <= 450) {
			return 1
		}
		return 0
	})
}

// Faixa preta com FRÁGIL em negrito, branco.
func titulo() graphic.Mono {
	const w, h = 760, 260
	img := image.NewGray(image.Rect(0, 0, w, h))
	draw.Draw(img, img.Bounds(), image.NewUniform(color.Black), image.Point{}, draw.Src)
	f, err := opentype.Parse(gobold.TTF)
	if err != nil {
		panic(err)
	}
	text := "FRÁGIL"
	for size := 260.0; size > 40; size -= 2 {
		face, _ := opentype.NewFace(f, &opentype.FaceOptions{Size: size, DPI: 72, Hinting: font.HintingFull})
		b, _ := font.BoundString(face, text)
		// centraliza pelas maiúsculas (sem o acento), que é o que o olho percebe como o meio
		caps, _ := font.BoundString(face, "FRAGIL")
		tw, ch := (b.Max.X - b.Min.X).Ceil(), (caps.Max.Y - caps.Min.Y).Ceil()
		if tw > 660-2*grossura || ch > 150-2*grossura {
			continue
		}
		// mede onde as maiúsculas caíram de verdade e corrige a posição
		origin := fixed.P((w-tw)/2-b.Min.X.Floor(), (h-ch)/2-caps.Min.Y.Floor())
		probe := image.NewGray(image.Rect(0, 0, w, h))
		pd := &font.Drawer{Dst: probe, Src: image.NewUniform(color.White), Face: face, Dot: origin}
		pd.DrawString("FRAGIL")
		x0, y0, x1, y1 := inkBox(probe)
		origin = origin.Add(fixed.P((w-(x1-x0))/2-x0, (h-(y1-y0))/2-y0))
		d := &font.Drawer{Dst: img, Src: image.NewUniform(color.White), Face: face, Dot: origin}
		d.DrawString(text)
		break
	}
	return engrossar(graphic.ToMono(img, 128, false), grossura)
}

// inkBox devolve o retângulo com tinta (pixels claros) da imagem.
func inkBox(g *image.Gray) (x0, y0, x1, y1 int) {
	b := g.Bounds()
	x0, y0, x1, y1 = b.Max.X, b.Max.Y, 0, 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if g.GrayAt(x, y).Y >= 128 {
				x0, y0 = min(x0, x), min(y0, y)
				x1, y1 = max(x1, x+1), max(y1, y+1)
			}
		}
	}
	return
}

// Quanto o traço das letras do título é engrossado (em pontos, de cada lado).
const grossura = 6

// engrossar alarga as letras (brancas na faixa preta) em r pontos para o título ficar bem negrito.
// O alargamento é quadrado, para os cantos das letras continuarem retos (e não arredondados).
func engrossar(m graphic.Mono, r int) graphic.Mono {
	out := graphic.NewMono(m.W, m.H)
	for y := 0; y < m.H; y++ {
		for x := 0; x < m.W; x++ {
			black := true
			for dy := -r; dy <= r && black; dy++ {
				for dx := -r; dx <= r; dx++ {
					xx, yy := x+dx, y+dy
					if xx >= 0 && yy >= 0 && xx < m.W && yy < m.H && !m.At(xx, yy) {
						black = false
						break
					}
				}
			}
			out.Set(x, y, black)
		}
	}
	return out
}

func main() {
	var z strings.Builder
	z.WriteString("^XA^CI28^PW800^LL1200\n")
	z.WriteString("^FO20,20^GB760,1160,8^FS\n")
	fmt.Fprintf(&z, "^FO20,20%s^FS\n", graphic.GFA(titulo()))
	fmt.Fprintf(&z, "^FO250,315%s^FS\n", graphic.GFA(taca()))
	z.WriteString("^FO20,760^A0N,62,62^FB760,1,0,C^FDMANUSEIE COM CUIDADO^FS\n")
	z.WriteString("^FO60,860^GB680,4,4^FS\n")
	fmt.Fprintf(&z, "^FO160,882%s^FS\n", graphic.GFA(setas()))
	z.WriteString("^FO20,1100^A0N,54,54^FB760,1,0,C^FDESTE LADO PARA CIMA^FS\n")
	z.WriteString("^XZ\n")
	if err := os.WriteFile("exemplos/aviso-fragil-100x150.zpl", []byte(z.String()), 0o644); err != nil {
		panic(err)
	}
}
