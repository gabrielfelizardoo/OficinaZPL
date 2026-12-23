package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"strings"
	"testing"

	"github.com/gabrielfelizardoo/oficinazpl/internal/designer"
	"github.com/gabrielfelizardoo/oficinazpl/internal/render"
	"github.com/gabrielfelizardoo/oficinazpl/internal/zpl"
)

// desenhoComTodosOsTipos: uma etiqueta com todos os tipos de elemento, sem um encostar no outro.
func desenhoComTodosOsTipos(t *testing.T) designer.Design {
	t.Helper()
	// imagem pequena (quadrado com listras) em data URL
	img := image.NewGray(image.Rect(0, 0, 12, 12))
	for y := 0; y < 12; y++ {
		for x := 0; x < 12; x++ {
			c := uint8(255)
			if (x+y)%3 == 0 {
				c = 0
			}
			img.SetGray(x, y, color.Gray{Y: c})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return designer.Design{WidthMM: 70, HeightMM: 60, Elements: []designer.Element{
		{ID: "t1", Type: "texto", X: 3, Y: 3, FontMM: 4, Text: "Caneca azul"},
		{ID: "t2", Type: "texto", X: 3, Y: 10, FontMM: 3, Bold: true, Text: "Negrito"},
		{ID: "t3", Type: "texto", X: 36, Y: 3, FontMM: 2.5, Text: "linha um\nlinha dois"},
		{ID: "t4", Type: "texto", X: 62, Y: 30, FontMM: 3, Rotation: 90, Text: "Rot"},
		{ID: "c1", Type: "codigo", Symbology: "ean13", X: 3, Y: 18, HeightMM: 10, Module: 2, ShowText: true, Text: "7890000000017"},
		{ID: "c2", Type: "codigo", Symbology: "code128", X: 3, Y: 46, HeightMM: 8, Module: 2, ShowText: true, Text: "ABC123"},
		{ID: "q1", Type: "qr", X: 40, Y: 40, QRSize: 2, Text: "https://exemplo.test/x"},
		{ID: "l1", Type: "linha", X: 3, Y: 56, W: 30, Thickness: 0.5},
		{ID: "b1", Type: "caixa", X: 50, Y: 20, W: 15, H: 8, Thickness: 0.5},
		{ID: "i1", Type: "imagem", X: 36, Y: 26, W: 8, H: 8, Image: "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())},
	}}
}

// decodificaCamada lê uma camada PNG e devolve a imagem (com índice 1 = preto).
func decodificaCamada(t *testing.T, data string) *image.Paletted {
	t.Helper()
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(data, "data:image/png;base64,"))
	if err != nil {
		t.Fatal(err)
	}
	im, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	p, ok := im.(*image.Paletted)
	if !ok {
		t.Fatalf("a camada deveria ser PNG de paleta, veio %T", im)
	}
	return p
}

// Juntar as camadas de todos os elementos dá o mesmo desenho da etiqueta inteira, ponto a ponto.
func TestCamadasJuntadasSaoAEtiquetaInteira(t *testing.T) {
	a := &App{sem: make(chan struct{}, 8)}
	d := desenhoComTodosOsTipos(t)
	p, err := a.RenderDesign(d, designer.Values{})
	if err != nil {
		t.Fatal(err)
	}
	// a etiqueta inteira, do jeito que o Criador a desenha
	raw, _ := designer.Generate(d, designer.Sample(d, designer.Values{}))
	size := d.UnitSize()
	whole, err := render.Image(render.Request{Raw: raw, Adjust: zpl.Adjust{Size: &size}})
	if err != nil {
		t.Fatal(err)
	}
	b := whole.Bounds()
	soma := image.NewGray(b)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			soma.SetGray(x, y, color.Gray{Y: 255})
		}
	}
	for _, bx := range p.Boxes {
		if bx.Img == "" {
			continue
		}
		cam := decodificaCamada(t, bx.Img)
		ox, oy := int(math.Round(bx.X*zpl.DotsPerMM)), int(math.Round(bx.Y*zpl.DotsPerMM))
		for y := 0; y < cam.Bounds().Dy(); y++ {
			for x := 0; x < cam.Bounds().Dx(); x++ {
				if cam.ColorIndexAt(x, y) != 1 {
					continue
				}
				px, py := b.Min.X+ox+x, b.Min.Y+oy+y
				if image.Pt(px, py).In(b) {
					soma.SetGray(px, py, color.Gray{Y: 0})
				}
			}
		}
	}
	diferentes, tinta, camadas := 0, 0, 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			inteira := color.GrayModel.Convert(whole.At(x, y)).(color.Gray).Y < 200
			juntada := soma.GrayAt(x, y).Y < 200
			if inteira {
				tinta++
			}
			if inteira != juntada {
				diferentes++
			}
		}
	}
	for _, bx := range p.Boxes {
		if bx.Img != "" {
			camadas++
		}
	}
	// a conferência só vale se a etiqueta tem tinta de verdade e todos os tipos viraram camada
	if tinta < 2000 || camadas != len(d.Elements) {
		t.Fatalf("teste sem graça: %d pontos de tinta e %d camadas de %d elementos", tinta, camadas, len(d.Elements))
	}
	if diferentes != 0 {
		t.Fatalf("%d pontos diferentes entre as camadas juntadas e a etiqueta inteira", diferentes)
	}
}

// A camada tem exatamente o tamanho da área do elemento (8 pontos por mm).
func TestCamadaTemTamanhoDaArea(t *testing.T) {
	a := &App{sem: make(chan struct{}, 4)}
	d := desenhoComTodosOsTipos(t)
	p, err := a.RenderDesign(d, designer.Values{})
	if err != nil {
		t.Fatal(err)
	}
	for _, bx := range p.Boxes {
		if bx.Img == "" {
			continue
		}
		cam := decodificaCamada(t, bx.Img)
		if cam.Bounds().Dx() != int(math.Round(bx.W*zpl.DotsPerMM)) || cam.Bounds().Dy() != int(math.Round(bx.H*zpl.DotsPerMM)) {
			t.Fatalf("%s: camada %v não bate com a área %v x %v mm", bx.ID, cam.Bounds(), bx.W, bx.H)
		}
	}
}

// Elemento que não desenha nada: sem imagem, na posição dele, com 6 x 4 mm.
func TestElementoVazioSemCamada(t *testing.T) {
	a := &App{sem: make(chan struct{}, 4)}
	d := designer.Design{WidthMM: 50, HeightMM: 30, Elements: []designer.Element{
		{ID: "v", Type: "texto", X: 7, Y: 9, FontMM: 3, Text: ""},
		{ID: "img", Type: "imagem", X: 2, Y: 4, W: 10, H: 5},
	}}
	p, err := a.RenderDesign(d, designer.Values{})
	if err != nil {
		t.Fatal(err)
	}
	if b := p.Boxes[0]; b.Img != "" || b.X != 7 || b.Y != 9 || b.W != 6 || b.H != 4 || b.Clipped {
		t.Fatalf("texto vazio: %+v", b)
	}
	if b := p.Boxes[1]; b.Img != "" || b.W != 10 || b.H != 5 {
		t.Fatalf("imagem sem figura deveria usar as medidas dela: %+v", b)
	}
}

// Clipped: passa mais de 0,3 mm de alguma borda. Elemento que cabe não está cortado.
func TestClippedMarcaQuemPassaDaBorda(t *testing.T) {
	a := &App{sem: make(chan struct{}, 4)}
	d := designer.Design{WidthMM: 50, HeightMM: 30, Elements: []designer.Element{
		{ID: "dentro", Type: "texto", X: 2, Y: 2, FontMM: 3, Text: "Caneca"},
		{ID: "fora", Type: "texto", X: -2, Y: 2, FontMM: 3, Text: "Caneca"},
	}}
	p, err := a.RenderDesign(d, designer.Values{})
	if err != nil {
		t.Fatal(err)
	}
	if p.Boxes[0].Clipped {
		t.Fatalf("elemento que cabe não deveria estar cortado: %+v", p.Boxes[0])
	}
	if !p.Boxes[1].Clipped {
		t.Fatalf("elemento que começa antes da borda deveria estar cortado: %+v", p.Boxes[1])
	}
}

// Desenhar de novo a mesma etiqueta dá a mesma resposta (vem do cache na segunda vez).
func TestMedidaRepetidaIgual(t *testing.T) {
	a := &App{sem: make(chan struct{}, 8)}
	d := desenhoComTodosOsTipos(t)
	p1, err := a.RenderDesign(d, designer.Values{})
	if err != nil {
		t.Fatal(err)
	}
	p2, err := a.RenderDesign(d, designer.Values{})
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(p1.Boxes) != fmt.Sprint(p2.Boxes) {
		t.Fatalf("respostas diferentes:\n%v\n%v", p1.Boxes, p2.Boxes)
	}
}

// O cache guarda no máximo limiteMedidas elementos.
func TestCacheDeMedidasTemLimite(t *testing.T) {
	var primeira [32]byte
	for i := 0; i < limiteMedidas+3; i++ {
		k := sha256.Sum256([]byte(fmt.Sprintf("teste do limite %d", i)))
		if i == 0 {
			primeira = k
		}
		guardaMedida(k, medida{w: 1})
	}
	medidas.Lock()
	defer medidas.Unlock()
	if len(medidas.m) != limiteMedidas || len(medidas.ordem) != limiteMedidas {
		t.Fatalf("o cache tem %d itens (%d na ordem); o limite é %d", len(medidas.m), len(medidas.ordem), limiteMedidas)
	}
	if _, ficou := medidas.m[primeira]; ficou {
		t.Fatal("a medida mais antiga deveria ter saído")
	}
}
