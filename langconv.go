package main

import (
	"bytes"
	"fmt"

	"github.com/gabrielfelizardoo/oficinazpl/internal/graphic"
	"github.com/gabrielfelizardoo/oficinazpl/internal/printer"
	"github.com/gabrielfelizardoo/oficinazpl/internal/render"
	"github.com/gabrielfelizardoo/oficinazpl/internal/store"
	"github.com/gabrielfelizardoo/oficinazpl/internal/zpl"
)

// convertLanguage transforma um trabalho ZPL em TSPL ou EPL para impressoras que não entendem ZPL.
// Cada etiqueta é desenhada (como na prévia) e enviada como imagem.
func convertLanguage(data []byte, lang store.PrinterLang) ([]byte, error) {
	doc := zpl.Parse(string(data))
	if len(doc.Labels) == 0 {
		return nil, fmt.Errorf("nada para converter para %s", lang.Lang)
	}
	gap := lang.GapMM
	if gap <= 0 {
		gap = 2
	}
	var out bytes.Buffer
	// Velocidade e densidade pedidas no trabalho (^PR, ~SD) vão nos comandos da outra linguagem.
	speed, dark := zpl.SpeedDarknessOf(string(data))
	switch lang.Lang {
	case "tspl":
		if speed > 0 {
			fmt.Fprintf(&out, "SPEED %d\r\n", speed)
		}
		if dark > 0 {
			fmt.Fprintf(&out, "DENSITY %d\r\n", dark)
		}
	case "epl":
		if speed > 0 {
			fmt.Fprintf(&out, "\nS%d\n", min(speed, 6))
		}
		if dark > 0 {
			fmt.Fprintf(&out, "\nD%d\n", dark)
		}
	}
	for _, l := range doc.Labels {
		img, err := render.Image(render.Request{Preamble: doc.Preamble, Raw: l.Raw, Label: l})
		if err != nil {
			return nil, fmt.Errorf("não consegui converter a etiqueta %d: %v", l.Index+1, err)
		}
		m := graphic.ToMono(img, 0, false)
		w, h := float64(m.W)/zpl.DotsPerMM, float64(m.H)/zpl.DotsPerMM
		switch lang.Lang {
		case "tspl":
			out.Write(graphic.TSPL(m, w, h, gap, lang.Invert))
		case "epl":
			out.Write(graphic.EPL(m, w, h, lang.Invert))
		}
	}
	return out.Bytes(), nil
}

// printByDriver imprime pelo driver normal da impressora: cada etiqueta é desenhada (como na
// prévia) e vai como uma página do tamanho dela. Etiquetas repetidas são desenhadas uma vez só.
func printByDriver(queue, title string, data []byte) error {
	if bytes.HasPrefix(bytes.TrimSpace(data), []byte("~JC")) {
		return fmt.Errorf("a calibração só existe em ZPL; no modo PDF use o botão da própria impressora ou o driver")
	}
	doc := zpl.Parse(string(data))
	if len(doc.Labels) == 0 {
		return fmt.Errorf("nenhuma etiqueta para imprimir")
	}
	job, err := printer.StartLabels(queue, title)
	if err != nil {
		return err
	}
	for _, l := range doc.Labels {
		key := doc.Preamble + "\x00" + l.Raw
		if job.Has(key) {
			if err := job.Add(key, nil); err != nil {
				job.Abort()
				return err
			}
			continue
		}
		img, err := render.Image(render.Request{Preamble: doc.Preamble, Raw: l.Raw, Label: l})
		if err != nil {
			job.Abort()
			return fmt.Errorf("não consegui desenhar a etiqueta %d: %v", l.Index+1, err)
		}
		m := graphic.ToMono(img, 0, false)
		if err := job.Add(key, &m); err != nil {
			job.Abort()
			return err
		}
	}
	return job.Close()
}
