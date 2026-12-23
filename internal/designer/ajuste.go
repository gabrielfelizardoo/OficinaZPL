package designer

import (
	"fmt"
	"math"
	"sync"

	"github.com/gabrielfelizardoo/oficinazpl/internal/render"
	"github.com/gabrielfelizardoo/oficinazpl/internal/zpl"
)

// Diminuir a letra até caber (Element.Fit): cada linha escrita fica em uma linha só. Serve para
// nomes de tamanhos diferentes, como os de uma planilha.

// menorLetra é a menor altura de letra, em pontos, que o Criador usa (a mesma do texto comum).
const menorLetra = 10

// fitWidthMM é a largura que o texto pode ocupar: a do bloco ou, sem bloco, até a borda da
// etiqueta (na direção em que o texto corre), com 0,5 mm de folga.
func fitWidthMM(d Design, e Element, blockMM float64) float64 {
	if blockMM > 0 {
		return blockMM
	}
	if o := orientation(e.Rotation); o == "R" || o == "B" {
		return max(d.HeightMM-e.Y-0.5, 1)
	}
	return max(d.WidthMM-e.X-0.5, 1)
}

// fitFont devolve a maior letra, até h pontos, em que todas as linhas cabem em w pontos.
// A folga de 2% cobre a diferença entre a fonte da prévia e a da impressora.
func fitFont(parts []string, h, w int, bold bool) int {
	room := w * 98 / 100
	if bold {
		room -= 2 // o negrito é o texto repetido 2 pontos ao lado
	}
	widest := func(h int) int {
		m := 0
		for _, p := range parts {
			m = max(m, textWidth(p, h))
		}
		return m
	}
	for i := 0; i < 6 && h > menorLetra; i++ {
		cur := widest(h)
		if cur <= room {
			return h
		}
		h = max(min(h*room/cur, h-1), menorLetra)
	}
	return h
}

// refLetra é a letra em que cada caractere é medido; a largura cresce na mesma proporção da altura.
const refLetra = 100

// avancos guarda a largura de cada caractere na letra refLetra. Medir caractere por caractere, uma
// vez só, deixa uma planilha de milhares de nomes sem desenhar cada um.
var avancos = struct {
	sync.Mutex
	m map[rune]float64
}{m: map[rune]float64{}}

// textWidth é a largura aproximada, em pontos, de uma linha de texto com letra h.
func textWidth(s string, h int) int {
	total := 0.0
	for _, r := range s {
		total += avanco(r)
	}
	return int(math.Ceil(total * float64(h) / refLetra))
}

func avanco(r rune) float64 {
	avancos.Lock()
	w, ok := avancos.m[r]
	avancos.Unlock()
	if ok {
		return w
	}
	// entre dois H: assim entram também os espaços em volta da letra (e o próprio espaço)
	w = float64(desenhada("H"+string(r)+"H") - desenhada("HH"))
	if w <= 0 {
		w = refLetra * 0.6 // não deu para medir: uma letra larga
	}
	avancos.Lock()
	if len(avancos.m) >= 5000 {
		clear(avancos.m)
	}
	avancos.m[r] = w
	avancos.Unlock()
	return w
}

// desenhada mede, em pontos, o texto desenhado na letra refLetra.
func desenhada(s string) int {
	size := zpl.Size{WidthMM: 50, HeightMM: 2 * refLetra / zpl.DotsPerMM, Columns: 1}
	raw := fmt.Sprintf("^XA^CI28^FO0,0^A0N,%d,%d^FH^FD%s^FS^XZ", refLetra, refLetra, zpl.EncodeFH(s))
	img, err := render.Image(render.Request{Raw: raw, Adjust: zpl.Adjust{Size: &size}})
	if err != nil {
		return 0
	}
	x, _, w, _, found := render.ContentBox(img)
	if !found {
		return 0
	}
	return int(math.Round((x + w) * zpl.DotsPerMM))
}
