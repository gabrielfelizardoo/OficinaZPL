// Gera exemplos/aviso-fragil-100x150.zpl: a taça e as setas viram imagem (^GFA);
// o título e os textos usam a fonte da impressora, que sai mais nítida.
//
//	go run ./exemplos/gerar-fragil
package main

import (
	"fmt"
	"math"
	"os"
	"strings"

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

func main() {
	var z strings.Builder
	z.WriteString("^XA^CI28^PW800^LL1200\n")
	z.WriteString("^FO20,20^GB760,1160,8^FS\n")
	// Título na fonte da impressora (branco sobre a faixa preta), centralizado pelas maiúsculas.
	z.WriteString("^FO20,20^GB760,260,260^FS\n")
	z.WriteString("^FO102,78^A0N,192,192^FR^FDFRÁGIL^FS\n")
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
