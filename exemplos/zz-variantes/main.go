package main

import (
	"fmt"
	"image"
	"image/color"
	"os"
	"strings"

	"github.com/gabrielfelizardoo/oficinazpl/internal/graphic"
	"github.com/gabrielfelizardoo/oficinazpl/internal/render"
	"github.com/gabrielfelizardoo/oficinazpl/internal/zpl"
)

const W, H = 760, 260

func draw(text string, h, w int) *image.Gray {
	z := fmt.Sprintf("^XA^CI28^PW%d^LL%d^FO0,0^A0N,%d,%d^FD%s^FS^XZ", 1400, 400, h, w, text)
	img, err := render.Image(render.Request{Raw: z, Label: labelSize(1400, 400)})
	if err != nil { panic(err) }
	b := img.Bounds()
	g := image.NewGray(image.Rect(0, 0, b.Dx(), b.Dy()))
	for y := 0; y < b.Dy(); y++ { for x := 0; x < b.Dx(); x++ { g.Set(x, y, color.GrayModel.Convert(img.At(b.Min.X+x, b.Min.Y+y))) } }
	return g
}

func box(g *image.Gray) (x0, y0, x1, y1 int) {
	b := g.Bounds(); x0, y0 = b.Max.X, b.Max.Y
	for y := 0; y < b.Max.Y; y++ { for x := 0; x < b.Max.X; x++ { if g.GrayAt(x, y).Y < 128 { x0, y0 = min(x0, x), min(y0, y); x1, y1 = max(x1, x+1), max(y1, y+1) } } }
	return
}

// fit escolhe a altura do ^A0 para as maiúsculas terem capH e o texto caber em maxW (já contando a grossura)
func fit(capH, maxW, r int) (h, w int, ox, oy int) {
	for h = 400; h > 50; h -= 2 {
		w = h
		cx0, cy0, _, cy1 := box(draw("FRAGIL", h, w))
		tx0, _, tx1, _ := box(draw("FRÁGIL", h, w))
		if cy1-cy0+2*r <= capH && tx1-tx0+2*r <= maxW {
			ox = (W-(tx1-tx0))/2 - tx0
			oy = (H-(cy1-cy0))/2 - cy0
			_ = cx0
			return
		}
	}
	panic("não coube")
}

func band(r, capH, maxW int) graphic.Mono {
	h, w, ox, oy := fit(capH, maxW, r)
	g := draw("FRÁGIL", h, w)
	m := graphic.NewMono(W, H)
	for y := 0; y < H; y++ { for x := 0; x < W; x++ {
		ink := false
		for dy := -r; dy <= r && !ink; dy++ { for dx := -r; dx <= r; dx++ {
			sx, sy := x-ox+dx, y-oy+dy
			if sx >= 0 && sy >= 0 && sx < g.Bounds().Dx() && sy < g.Bounds().Dy() && g.GrayAt(sx, sy).Y < 128 { ink = true; break }
		} }
		m.Set(x, y, !ink) // fundo preto, letras brancas
	} }
	return m
}

func main() {
	base, _ := os.ReadFile("exemplos/aviso-fragil-100x150.zpl")
	lines := strings.Split(string(base), "\n")
	out := map[string]string{}
	// A: fonte da impressora, sem imagem
	h, w, ox, oy := fit(150, 660, 0)
	out["A"] = fmt.Sprintf("^FO20,20^GB760,260,260^FS\n^FO%d,%d^A0N,%d,%d^FR^FDFRÁGIL^FS", 20+ox, 20+oy, h, w)
	out["B"] = "^FO20,20" + graphic.GFA(band(3, 150, 660)) + "^FS"
	out["C"] = "^FO20,20" + graphic.GFA(band(6, 150, 660)) + "^FS"
	for k, v := range out {
		l := append([]string{}, lines...)
		l[2] = v
		z := strings.Join(l, "\n")
		os.WriteFile("/private/tmp/claude-501/s/412078949866/scratchpad/var/"+k+".zpl", []byte(z), 0o644)
		img, err := render.Image(render.Request{Raw: z, Label: labelSize(800, 1200)})
		if err != nil { panic(err) }
		b, _ := render.PNG(img)
		os.WriteFile("/private/tmp/claude-501/s/412078949866/scratchpad/var/"+k+".png", b, 0o644)
	}
}

func labelSize(w, h int) zpl.Label { return zpl.Label{WidthDots: w, HeightDots: h} }
