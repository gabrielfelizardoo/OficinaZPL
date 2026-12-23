package main

import (
	"encoding/base64"
	"errors"
	"image"
	"image/color"
	"image/draw"

	"github.com/gabrielfelizardoo/oficinazpl/internal/render"
	"github.com/gabrielfelizardoo/oficinazpl/internal/zpl"
)

// QueuePreview desenha a primeira linha do rolo como deve sair no papel, com o
// contorno de cada etiqueta do rolo. A calibração da impressora não entra: ela só
// compensa o desvio da impressora para que o papel fique igual a esta prévia.
func (a *App) QueuePreview(queue []QueueItem, width int) (string, error) {
	rows, adj, _, err := a.composeQueue(queue, true)
	if err != nil {
		return "", err
	}
	if len(rows) == 0 || adj.Size == nil {
		return "", errors.New("fila vazia")
	}
	img, err := a.renderOne(render.Request{Raw: rows[0], Adjust: adj})
	if err != nil {
		return "", err
	}
	out := withLabelOutlines(img, *adj.Size)
	data, err := render.PNG(render.Thumbnail(out, clampWidth(width)))
	if err != nil {
		return "", err
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(data), nil
}

// withLabelOutlines pinta o contorno das etiquetas do rolo (onde elas estão de verdade).
func withLabelOutlines(img image.Image, size zpl.Size) image.Image {
	b := img.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(out, out.Bounds(), img, b.Min, draw.Src)
	cols := size.Columns
	if cols < 1 {
		cols = 1
	}
	pitch := size.PitchDots()
	labelW := zpl.Dots(size.WidthMM)
	if cols > 1 {
		labelW -= pitch * (cols - 1)
	}
	line := color.RGBA{0xe0, 0x5a, 0x1f, 0xff}
	t := 3 // espessura em pontos
	for c := 0; c < cols; c++ {
		r := image.Rect(c*pitch, 0, c*pitch+labelW, b.Dy())
		for _, e := range []image.Rectangle{
			image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+t), image.Rect(r.Min.X, r.Max.Y-t, r.Max.X, r.Max.Y),
			image.Rect(r.Min.X, r.Min.Y, r.Min.X+t, r.Max.Y), image.Rect(r.Max.X-t, r.Min.Y, r.Max.X, r.Max.Y),
		} {
			draw.Draw(out, e.Intersect(out.Bounds()), &image.Uniform{line}, image.Point{}, draw.Over)
		}
	}
	return out
}

// renderOne desenha uma etiqueta esperando a vez no limite de desenhos simultâneos. A vez
// é devolvida mesmo se o desenho der errado no meio.
func (a *App) renderOne(req render.Request) (image.Image, error) {
	a.sem <- struct{}{}
	defer func() { <-a.sem }()
	return render.Image(req)
}
