package main

import (
	"github.com/gabrielfelizardoo/oficinazpl/internal/designer"
	"github.com/gabrielfelizardoo/oficinazpl/internal/zpl"
)

// Avisos de leitura: o código sai impresso, mas o leitor pode não ler. Nenhum impede a impressão.

type ret struct{ x0, y0, x1, y1 float64 }

func (r ret) toca(o ret) bool {
	const tol = 0.2 // mm: encostar não é ficar em cima
	return r.x0+tol < o.x1 && o.x0+tol < r.x1 && r.y0+tol < o.y1 && o.y0+tol < r.y1
}

// tinta são as áreas que o elemento pinta. A moldura pinta só as quatro bordas: um código dentro
// dela não está coberto.
func tinta(e designer.Element, m medida) []ret {
	r := ret{m.x, m.y, m.x + m.w, m.y + m.h}
	if e.Type != "caixa" {
		return []ret{r}
	}
	t := max(e.Thickness, 0.125)
	if 2*t >= min(m.w, m.h) {
		return []ret{r} // borda tão grossa que preenche tudo
	}
	return []ret{{r.x0, r.y0, r.x1, r.y0 + t}, {r.x0, r.y1 - t, r.x1, r.y1}, {r.x0, r.y0, r.x0 + t, r.y1}, {r.x1 - t, r.y0, r.x1, r.y1}}
}

// barras é a área do código que o leitor varre e a margem branca, em mm, que ele pede em volta
// (mx dos lados, my em cima e embaixo). A norma pede mais; o aviso só sai com menos da metade.
func barras(e designer.Element, m medida) (r ret, mx, my float64) {
	r = ret{m.x, m.y, m.x + m.w, m.y + m.h}
	if e.Type == "qr" {
		mod := float64(min(max(e.QRSize, 1), 10)) / zpl.DotsPerMM
		return r, 4 * mod, 4 * mod
	}
	mod := float64(min(max(e.Module, 1), 10)) / zpl.DotsPerMM
	switch e.Symbology {
	case "datamatrix":
		return r, mod, mod
	case "pdf417":
		return r, 2 * mod, 2 * mod
	}
	deitado := e.Rotation%180 == 0
	if n := map[string]float64{"ean13": 95, "upca": 95, "ean8": 67}[e.Symbology]; n > 0 {
		if e.Rotation != 0 {
			return r, 0, 0 // o número ao lado das barras ocupa a margem; só girado não dá para separar
		}
		r.x0, r.x1 = e.X, e.X+n*mod // as barras começam no X; o primeiro número fica antes
	}
	if deitado {
		return r, 10 * mod, 0
	}
	return r, 0, 10 * mod
}

// leituraProblemas procura, em cada código, o que atrapalha o leitor.
func leituraProblemas(d designer.Design, ms []medida) []designer.Problem {
	var out []designer.Problem
	for i, e := range d.Elements {
		if (e.Type != "codigo" && e.Type != "qr") || !ms[i].found {
			continue
		}
		label := d.ElementLabel(e.ID)
		warn := func(msg string) {
			out = append(out, designer.Problem{ElementID: e.ID, Warning: true, Message: label + ": " + msg})
		}
		area, mx, my := barras(e, ms[i])
		folga := ret{area.x0 - mx/2, area.y0 - my/2, area.x1 + mx/2, area.y1 + my/2}
		perto := ""
		coberto := false
		for j, o := range d.Elements {
			if j == i || !ms[j].found {
				continue
			}
			for _, t := range tinta(o, ms[j]) {
				if t.toca(area) {
					warn(d.ElementLabel(o.ID) + " está em cima do código; o leitor pode não ler")
					coberto = true
					break
				}
				if perto == "" && t.toca(folga) {
					perto = d.ElementLabel(o.ID)
				}
			}
			if coberto {
				break
			}
		}
		falta := zpl.FormatMM(max(mx, my))
		// o que já passa da borda tem o aviso de corte
		naBorda := !passaDaBorda(d, ms[i]) && (folga.x0 < 0 || folga.y0 < 0 || folga.x1 > d.WidthMM || folga.y1 > d.HeightMM)
		switch {
		case coberto:
		case perto != "":
			warn("falta espaço em branco entre ele e " + perto + "; deixe " + falta + " mm para o leitor ler")
		case naBorda:
			warn("está muito perto da borda; deixe " + falta + " mm em branco para o leitor ler")
		}
		switch {
		case e.Type == "qr" && e.QRSize < 3:
			warn("QR code pequeno; a câmera do celular pode não ler. Use tamanho 3 ou mais")
		case e.Type == "codigo" && e.Module < 2:
			warn("barra muito fina; o leitor pode não ler. Use largura da barra 2 ou mais")
		}
	}
	return out
}
