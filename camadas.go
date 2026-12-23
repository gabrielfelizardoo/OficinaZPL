package main

import (
	"crypto/sha256"
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"
	"sync"

	"github.com/gabrielfelizardoo/oficinazpl/internal/designer"
	"github.com/gabrielfelizardoo/oficinazpl/internal/render"
	"github.com/gabrielfelizardoo/oficinazpl/internal/zpl"
)

// medida é a área real do desenho de um elemento. x e y podem ser negativos: a parte fora da
// etiqueta existe, só não sai na impressão. found = false quando o elemento não desenha nada
// (então x, y são os do elemento e w, h, o tamanho de uma caixa mínima). png é a camada do
// elemento: preto sobre transparente, recortada na área (nil se não desenha nada).
type medida struct {
	x, y, w, h float64
	found      bool
	falha      string // o desenho deu erro: a etiqueta não pode sair
	png        []byte
}

const (
	margemMM = 60.0 // folga depois da etiqueta na medição de borda
	deslocMM = 20.0 // quanto o elemento é empurrado para dentro do quadro maior (para ver o que passa da esquerda e de cima)
	tolMM    = 0.3  // a partir daqui a parte que passa da borda é avisada
)

// limiteMedidas: quantos elementos medidos ficam guardados (cada um tem a sua camada em PNG).
const limiteMedidas = 200

// medidas guarda o resultado de cada elemento já medido, pela chave do ZPL + tamanho da etiqueta.
// Protegido por mutex: a medição roda em paralelo, uma goroutine por elemento.
var medidas = struct {
	sync.Mutex
	m     map[[32]byte]medida
	ordem [][32]byte
}{m: map[[32]byte]medida{}}

// medeElemento mede o elemento na etiqueta. Se nada nele mudou desde a última vez, devolve o
// resultado guardado sem desenhar de novo.
func medeElemento(d designer.Design, sample designer.Values, e designer.Element, adj zpl.Adjust) medida {
	one := designer.GenerateOnly(d, sample, e.ID)
	// as flags dizem se o caminho de medição muda; o ZPL sozinho pode arredondar x=7,96 e x=8 igual
	chave := sha256.Sum256([]byte(fmt.Sprintf("%s|%g|%g|%s|%t|%t", one, d.WidthMM, d.HeightMM, e.Type, e.X < 0 || e.Y < 0, e.X < 8)))
	medidas.Lock()
	m, ok := medidas.m[chave]
	medidas.Unlock()
	if ok {
		return m
	}
	m = medeSemCache(d, sample, e, adj, one)
	guardaMedida(chave, m)
	return m
}

// guardaMedida põe a medida no cache; com o cache cheio, sai a mais antiga.
func guardaMedida(chave [32]byte, m medida) {
	medidas.Lock()
	defer medidas.Unlock()
	if _, ja := medidas.m[chave]; !ja {
		if len(medidas.ordem) >= limiteMedidas {
			delete(medidas.m, medidas.ordem[0])
			medidas.ordem = medidas.ordem[1:]
		}
		medidas.ordem = append(medidas.ordem, chave)
	}
	medidas.m[chave] = m
}

// medeSemCache faz a medição de verdade: primeiro na etiqueta; se o elemento pode estar passando
// da borda, de novo no quadro maior.
func medeSemCache(d designer.Design, sample designer.Values, e designer.Element, adj zpl.Adjust, one string) medida {
	fallback := medida{x: e.X, y: e.Y, w: 6, h: 4}
	if e.Type == "linha" {
		fallback.w, fallback.h = e.W, e.Thickness
	} else if e.Type == "caixa" || e.Type == "imagem" {
		fallback.w, fallback.h = e.W, e.H
	}
	im, err := render.Image(render.Request{Raw: one, Adjust: adj})
	if err != nil {
		fallback.falha = err.Error()
		return fallback
	}
	x, y, w, h, found := render.ContentBox(im)
	if !found {
		return fallback
	}
	m := medida{x: x, y: y, w: w, h: h, found: true, png: recorta(im, x, y, w, h)}
	// origem fora da etiqueta: o desenho na etiqueta sai deslocado, então mede-se sempre no quadro maior
	encosta := e.X < 0 || e.Y < 0 || m.x <= 0.5 || m.y <= 0.5 || m.x+m.w >= d.WidthMM-0.5 || m.y+m.h >= d.HeightMM-0.5
	if !encosta && !(e.Type == "codigo" && e.X < 8) {
		return m
	}
	if fora, ok := medeNaBorda(d, sample, e); ok {
		return fora
	}
	return m
}

// medeNaBorda mede o elemento num quadro margemMM maior que a etiqueta, empurrado deslocMM para
// dentro: assim o que passa da esquerda e de cima também aparece e a medida sai em coordenadas da
// etiqueta (desconta-se o deslocamento). O elemento é o mesmo: texto de várias linhas sem largura
// escolhida mantém a largura da etiqueta real.
func medeNaBorda(d designer.Design, sample designer.Values, e designer.Element) (medida, bool) {
	big := d
	big.WidthMM += margemMM
	big.HeightMM += margemMM
	e2 := e
	e2.X += deslocMM
	e2.Y += deslocMM
	if e.Type == "texto" && e.BlockMM <= 0 && textoTemQuebra(sample, e) {
		e2.BlockMM = designer.BlockWidthMM(d, e)
	}
	big.Elements = []designer.Element{e2}
	raw, _ := designer.Generate(big, sample)
	size := big.UnitSize()
	im, err := render.Image(render.Request{Raw: raw, Adjust: zpl.Adjust{Size: &size}})
	if err != nil {
		return medida{}, false
	}
	x, y, w, h, found := render.ContentBox(im)
	if !found {
		return medida{}, false
	}
	return medida{x: x - deslocMM, y: y - deslocMM, w: w, h: h, found: true, png: recorta(im, x, y, w, h)}, true
}

// recorta copia a área (em mm, a partir da origem da imagem) para uma camada: 2 cores, preto
// onde há desenho (tons abaixo de 200, o mesmo corte de ContentBox) e transparente no resto.
// Cada mm tem 8 pontos, então a área cai em pontos inteiros.
func recorta(im image.Image, x, y, w, h float64) []byte {
	b := im.Bounds()
	px, py := int(math.Round(x*zpl.DotsPerMM)), int(math.Round(y*zpl.DotsPerMM))
	pw, ph := int(math.Round(w*zpl.DotsPerMM)), int(math.Round(h*zpl.DotsPerMM))
	r := image.Rect(b.Min.X+px, b.Min.Y+py, b.Min.X+px+pw, b.Min.Y+py+ph).Intersect(b)
	if r.Empty() {
		return nil
	}
	out := image.NewPaletted(image.Rect(0, 0, r.Dx(), r.Dy()), color.Palette{color.NRGBA{}, color.Black})
	for yy := r.Min.Y; yy < r.Max.Y; yy++ {
		for xx := r.Min.X; xx < r.Max.X; xx++ {
			if color.GrayModel.Convert(im.At(xx, yy)).(color.Gray).Y < 200 {
				out.SetColorIndex(xx-r.Min.X, yy-r.Min.Y, 1)
			}
		}
	}
	data, err := render.PNG(out)
	if err != nil {
		return nil
	}
	return data
}

// passaDaBorda diz se a área passa mais de tolMM de alguma borda da etiqueta.
func passaDaBorda(d designer.Design, m medida) bool {
	return m.x < -tolMM || m.y < -tolMM || m.x+m.w > d.WidthMM+tolMM || m.y+m.h > d.HeightMM+tolMM
}

// textoTemQuebra diz se o texto, já com os valores, tem mais de uma linha (o caso em que a
// largura do bloco vem da etiqueta).
func textoTemQuebra(v designer.Values, e designer.Element) bool {
	t, _ := v.Apply(e.Text)
	return strings.Contains(strings.ReplaceAll(t, "\r", ""), "\n")
}

// bordaProblemas diz o que passa de cada borda (avisos, a partir de tolMM).
func bordaProblemas(d designer.Design, e designer.Element, m medida) []designer.Problem {
	if !m.found {
		return nil
	}
	label := d.ElementLabel(e.ID)
	var out []designer.Problem
	warn := func(msg string) {
		out = append(out, designer.Problem{ElementID: e.ID, Warning: true, Message: msg + ": vai sair cortado"})
	}
	if esq := -m.x; esq > tolMM {
		if e.Type == "codigo" && (e.Symbology == "ean13" || e.Symbology == "upca") && e.ShowText && e.Rotation == 0 {
			out = append(out, designer.Problem{ElementID: e.ID, Warning: true, Message: label + ": o primeiro número do código passa " +
				zpl.FormatMM(esq) + " mm da borda esquerda: vai sair cortado; mova o código para a direita"})
		} else {
			warn(label + " passa " + zpl.FormatMM(esq) + " mm da borda esquerda")
		}
	}
	if dir := m.x + m.w - d.WidthMM; dir > tolMM {
		warn(label + " passa " + zpl.FormatMM(dir) + " mm da borda direita")
	}
	if cima := -m.y; cima > tolMM {
		warn(label + " passa " + zpl.FormatMM(cima) + " mm da borda de cima")
	}
	if baixo := m.y + m.h - d.HeightMM; baixo > tolMM {
		warn(label + " passa " + zpl.FormatMM(baixo) + " mm da borda de baixo")
	}
	return out
}
