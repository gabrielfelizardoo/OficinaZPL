// Package pdf monta um PDF a partir das etiquetas desenhadas.
package pdf

import (
	"bytes"
	"fmt"
	"image"
	"io"
	"math"

	"github.com/go-pdf/fpdf"

	"github.com/gabrielfelizardoo/oficinazpl/internal/render"
	"github.com/gabrielfelizardoo/oficinazpl/internal/zpl"
)

// Layout define como as etiquetas ficam no PDF.
type Layout struct {
	// "etiqueta": uma por página, página do tamanho da etiqueta.
	// "personalizado": uma por página, página de WidthMM x HeightMM (etiqueta centralizada).
	// "a4": várias por folha A4, em grade, com linhas de corte.
	Mode     string  `json:"mode"`
	WidthMM  float64 `json:"widthMM"`
	HeightMM float64 `json:"heightMM"`
}

// Write gera o PDF das imagens no destino.
func Write(w io.Writer, images []image.Image, layout Layout) error {
	if len(images) == 0 {
		return fmt.Errorf("nenhuma etiqueta para exportar")
	}
	if layout.Mode == "personalizado" && (layout.WidthMM <= 0 || layout.HeightMM <= 0) {
		return fmt.Errorf("informe a largura e a altura da página")
	}
	doc := fpdf.NewCustom(&fpdf.InitType{UnitStr: "mm", Size: fpdf.SizeType{Wd: 210, Ht: 297}})
	doc.SetMargins(0, 0, 0)
	doc.SetAutoPageBreak(false, 0)
	doc.SetCreator("OficinaZPL", true)

	register := func(i int, img image.Image) (string, error) {
		data, err := render.PNG(img)
		if err != nil {
			return "", err
		}
		name := fmt.Sprintf("etq%d", i)
		doc.RegisterImageOptionsReader(name, fpdf.ImageOptions{ImageType: "PNG"}, bytes.NewReader(data))
		return name, doc.Error()
	}
	sizeMM := func(img image.Image) (float64, float64) {
		b := img.Bounds()
		return float64(b.Dx()) / zpl.DotsPerMM, float64(b.Dy()) / zpl.DotsPerMM
	}
	opts := fpdf.ImageOptions{ImageType: "PNG"}

	switch layout.Mode {
	case "a4":
		const pw, ph, margin, gap = 210.0, 297.0, 8.0, 3.0
		x, y, rowH := margin, margin, 0.0
		doc.AddPage()
		for i, img := range images {
			name, err := register(i, img)
			if err != nil {
				return err
			}
			w, h := sizeMM(img)
			if k := math.Min((pw-2*margin)/w, (ph-2*margin)/h); k < 1 {
				w, h = w*k, h*k
			}
			if x+w > pw-margin {
				x, y, rowH = margin, y+rowH+gap, 0
			}
			if y+h > ph-margin {
				doc.AddPage()
				x, y, rowH = margin, margin, 0
			}
			doc.ImageOptions(name, x, y, w, h, false, opts, 0, "")
			doc.SetDrawColor(190, 190, 190)
			doc.SetLineWidth(0.1)
			doc.Rect(x, y, w, h, "D")
			x += w + gap
			rowH = math.Max(rowH, h)
		}
	case "personalizado":
		pw, ph := layout.WidthMM, layout.HeightMM
		for i, img := range images {
			name, err := register(i, img)
			if err != nil {
				return err
			}
			w, h := sizeMM(img)
			if k := math.Min(pw/w, ph/h); k < 1 {
				w, h = w*k, h*k
			}
			doc.AddPageFormat("P", fpdf.SizeType{Wd: pw, Ht: ph})
			doc.ImageOptions(name, (pw-w)/2, (ph-h)/2, w, h, false, opts, 0, "")
		}
	default: // "etiqueta"
		for i, img := range images {
			name, err := register(i, img)
			if err != nil {
				return err
			}
			w, h := sizeMM(img)
			doc.AddPageFormat("P", fpdf.SizeType{Wd: w, Ht: h})
			doc.ImageOptions(name, 0, 0, w, h, false, opts, 0, "")
		}
	}
	if err := doc.Error(); err != nil {
		return err
	}
	return doc.Output(w)
}
