package main

import (
	"bytes"
	"fmt"

	"github.com/gabrielfelizardoo/oficinazpl/internal/graphic"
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
