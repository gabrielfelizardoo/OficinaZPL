package render

import (
	"image"
	"image/color"
	"image/draw"
	"strings"
	"testing"

	"github.com/gabrielfelizardoo/oficinazpl/internal/graphic"
	"github.com/gabrielfelizardoo/oficinazpl/internal/zpl"
)

// Imagem sintética com dois blocos pretos e uma diagonal: o que vai para o ^GFA e volta pelo zebrash.
func sinteticaRT(w, h int) *image.Gray {
	img := image.NewGray(image.Rect(0, 0, w, h))
	draw.Draw(img, img.Bounds(), image.White, image.Point{}, draw.Src)
	draw.Draw(img, image.Rect(10, 10, 150, 60), image.Black, image.Point{}, draw.Src)
	draw.Draw(img, image.Rect(w-90, h-120, w-20, h-30), image.Black, image.Point{}, draw.Src)
	for i := 0; i < min(w, h); i++ {
		img.SetGray(i, i, color.Gray{})
	}
	return img
}

// TestZPLRoundTripZebrash: a etiqueta gerada pelo app (^GFA) volta pelo zebrash com quase os mesmos pontos.
func TestZPLRoundTripZebrash(t *testing.T) {
	const wMM, hMM = 60.0, 40.0
	src := graphic.ToMono(graphic.Fit(sinteticaRT(500, 330), zpl.Dots(wMM), zpl.Dots(hMM), false), 0, false)
	label := graphic.ZPLLabel(src, wMM, hMM)
	if !strings.Contains(label, "^PW480^LL320^FO0,0^GFA,") {
		t.Fatalf("cabeçalho inesperado: %.60s", label)
	}
	img, err := Image(Request{Raw: label, Adjust: zpl.Adjust{Size: &zpl.Size{WidthMM: wMM, HeightMM: hMM}}})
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
}
