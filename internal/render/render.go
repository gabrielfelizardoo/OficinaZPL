// Package render desenha etiquetas ZPL como imagem, offline, usando o zebrash.
package render

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"sync"

	"github.com/ingridhq/zebrash"
	"github.com/ingridhq/zebrash/drawers"
	"golang.org/x/image/draw"

	"github.com/gabrielfelizardoo/oficinazpl/internal/zpl"
)

// Tamanho usado para desenhar quando nem o arquivo nem o usuário dizem o tamanho.
// Depois o desenho é recortado até onde existe conteúdo.
const autoWidthMM, autoHeightMM = 104.0, 200.0

// Request descreve o que desenhar.
type Request struct {
	Preamble string
	Raw      string
	Adjust   zpl.Adjust
	// Label informa o tamanho que veio no arquivo (^PW/^LL), quando houver.
	Label zpl.Label
}

// SizeFor decide o tamanho do desenho: escolhido pelo usuário, o do arquivo, ou automático (nil).
func SizeFor(r Request) *zpl.Size {
	if r.Adjust.Size != nil {
		return r.Adjust.Size
	}
	if r.Label.WidthDots > 0 && r.Label.HeightDots > 0 {
		return &zpl.Size{WidthMM: float64(r.Label.WidthDots) / zpl.DotsPerMM, HeightMM: float64(r.Label.HeightDots) / zpl.DotsPerMM, Columns: 1}
	}
	return nil
}

// Image desenha a etiqueta na resolução da impressora (8 pontos/mm).
func Image(r Request) (image.Image, error) {
	size := SizeFor(r)
	w, h := autoWidthMM, autoHeightMM
	if size != nil {
		w, h = size.WidthMM, size.HeightMM
	}
	data := r.Adjust.Apply(r.Raw)
	if r.Preamble != "" {
		data = r.Preamble + "\n" + data
	}
	labels, err := zebrash.NewParser().Parse([]byte(data))
	if err != nil {
		return nil, err
	}
	if len(labels) == 0 {
		return blank(w, h), nil
	}
	var buf bytes.Buffer
	err = zebrash.NewDrawer().DrawLabelAsPng(labels[0], &buf, drawers.DrawerOptions{
		LabelWidthMm:    w,
		LabelHeightMm:   h,
		Dpmm:            int(zpl.DotsPerMM),
		GrayscaleOutput: true,
	})
	if err != nil {
		return nil, err
	}
	img, err := png.Decode(&buf)
	if err != nil {
		return nil, err
	}
	if size == nil {
		img = cropToContent(img)
	}
	return img, nil
}

func blank(wmm, hmm float64) image.Image {
	img := image.NewGray(image.Rect(0, 0, zpl.Dots(wmm), zpl.Dots(hmm)))
	draw.Draw(img, img.Bounds(), image.White, image.Point{}, draw.Src)
	return img
}

// cropToContent corta a sobra branca à direita e embaixo (a origem fica no canto de cima).
func cropToContent(img image.Image) image.Image {
	b := img.Bounds()
	maxX, maxY := -1, -1
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if color.GrayModel.Convert(img.At(x, y)).(color.Gray).Y < 200 {
				if x > maxX {
					maxX = x
				}
				if y > maxY {
					maxY = y
				}
			}
		}
	}
	if maxX < 0 {
		return blank(40, 25)
	}
	margin := zpl.Dots(2)
	r := image.Rect(b.Min.X, b.Min.Y, min(b.Max.X, maxX+margin), min(b.Max.Y, maxY+margin))
	if s, ok := img.(interface {
		SubImage(image.Rectangle) image.Image
	}); ok {
		return s.SubImage(r)
	}
	return img
}

// PNG codifica a imagem.
func PNG(img image.Image) ([]byte, error) {
	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := enc.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Thumbnail reduz a imagem para caber na largura indicada (economiza memória na tela).
func Thumbnail(img image.Image, maxW int) image.Image {
	b := img.Bounds()
	if b.Dx() <= maxW {
		return img
	}
	h := b.Dy() * maxW / b.Dx()
	dst := image.NewGray(image.Rect(0, 0, maxW, h))
	draw.ApproxBiLinear.Scale(dst, dst.Bounds(), img, b, draw.Src, nil)
	return dst
}

// Cache guarda miniaturas já desenhadas, com limite de itens para não pesar a memória.
type Cache struct {
	mu    sync.Mutex
	items map[string][]byte
	order []string
	max   int
}

func NewCache(max int) *Cache { return &Cache{items: map[string][]byte{}, max: max} }

func (c *Cache) Get(k string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	v, ok := c.items[k]
	return v, ok
}

func (c *Cache) Put(k string, v []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.items[k]; !ok {
		c.order = append(c.order, k)
	}
	c.items[k] = v
	for len(c.order) > c.max {
		delete(c.items, c.order[0])
		c.order = c.order[1:]
	}
}

// ContentSizeMM mede até onde vai o conteúdo de uma etiqueta sem tamanho definido (largura, altura em mm).
func ContentSizeMM(raw string) (float64, float64) {
	img, err := Image(Request{Raw: raw})
	if err != nil {
		return 0, 0
	}
	b := img.Bounds()
	margin := float64(zpl.Dots(2)) / zpl.DotsPerMM
	return float64(b.Dx())/zpl.DotsPerMM - margin, float64(b.Dy())/zpl.DotsPerMM - margin
}

// ContentBox devolve o retângulo (em mm) onde existe desenho na imagem; ok=false se estiver vazia.
func ContentBox(img image.Image) (x, y, w, h float64, ok bool) {
	b := img.Bounds()
	minX, minY, maxX, maxY := b.Max.X, b.Max.Y, -1, -1
	for py := b.Min.Y; py < b.Max.Y; py++ {
		for px := b.Min.X; px < b.Max.X; px++ {
			if color.GrayModel.Convert(img.At(px, py)).(color.Gray).Y < 200 {
				if px < minX {
					minX = px
				}
				if py < minY {
					minY = py
				}
				if px > maxX {
					maxX = px
				}
				if py > maxY {
					maxY = py
				}
			}
		}
	}
	if maxX < 0 {
		return 0, 0, 0, 0, false
	}
	k := zpl.DotsPerMM
	return float64(minX-b.Min.X) / k, float64(minY-b.Min.Y) / k, float64(maxX-minX+1) / k, float64(maxY-minY+1) / k, true
}
