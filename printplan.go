package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/gabrielfelizardoo/oficinazpl/internal/render"
	"github.com/gabrielfelizardoo/oficinazpl/internal/zpl"
)

// PrintPlan diz o que vai sair antes de imprimir: quanto, para qual impressora e em qual rolo.
// A tela usa isso no botão Imprimir e para decidir se pede confirmação.
type PrintPlan struct {
	// Count é o que a impressora vai soltar: etiquetas (rolo de 1 coluna) ou linhas (2+ colunas).
	Count int `json:"count"`
	// Unit é "etiqueta" ou "linha", para a frase do botão.
	Unit       string `json:"unit"`
	Separators int    `json:"separators"`
	Printer    string `json:"printer"`
	// Roll é o rolo em que o trabalho sai, em texto ("100 x 150 mm"); vazio quando não dá para saber.
	Roll string `json:"roll"`
	// Warnings são avisos para mostrar antes de imprimir (ex.: tamanhos diferentes no mesmo trabalho).
	Warnings []string `json:"warnings"`
	Error    string   `json:"error"`
}

// mmText escreve milímetros como na tela: "40,3".
func mmText(v float64) string {
	return strings.Replace(strconv.FormatFloat(math.Round(v*10)/10, 'f', -1, 64), ".", ",", 1)
}

func sizeText(w, h float64) string {
	if w <= 0 || h <= 0 {
		return ""
	}
	return mmText(w) + " x " + mmText(h) + " mm"
}

// rollText descreve o rolo: "100 x 150 mm" ou "2 colunas de 40 x 25 mm".
func rollText(s zpl.Size) string {
	if s.Columns > 1 {
		pitch := s.PitchMM
		if pitch <= 0 {
			pitch = s.WidthMM / float64(s.Columns)
		}
		colW := s.WidthMM - pitch*float64(s.Columns-1)
		return fmt.Sprintf("%d colunas de %s", s.Columns, sizeText(colW, s.HeightMM))
	}
	return sizeText(s.WidthMM, s.HeightMM)
}

func sameSize(aw, ah, bw, bh float64) bool {
	return math.Abs(aw-bw) <= 2 && math.Abs(ah-bh) <= 2
}

// sizeSet junta os tamanhos diferentes de um trabalho, na ordem em que aparecem.
type sizeSet struct {
	text []string
	dims [][2]float64
}

func (s *sizeSet) add(w, h float64) {
	if w <= 0 || h <= 0 {
		return
	}
	for _, d := range s.dims {
		if sameSize(d[0], d[1], w, h) {
			return
		}
	}
	s.text = append(s.text, sizeText(w, h))
	s.dims = append(s.dims, [2]float64{w, h})
}

// mixedWarning avisa quando o mesmo trabalho tem etiquetas de rolos diferentes.
func (s *sizeSet) mixedWarning(what string) string {
	if len(s.text) < 2 {
		return ""
	}
	list := strings.Join(s.text[:len(s.text)-1], ", ") + " e " + s.text[len(s.text)-1]
	return fmt.Sprintf("%s têm %d tamanhos: %s. O rolo na impressora só serve para um deles.", what, len(s.text), list)
}

// PlanPrint descreve a impressão das etiquetas escolhidas em Arquivos.
func (a *App) PlanPrint(sel []Selection, copies int) PrintPlan {
	plan := PrintPlan{Printer: a.currentPrinter(), Unit: "etiqueta"}
	parts, adj, err := a.buildParts(sel)
	if err != nil {
		plan.Error = err.Error()
		return plan
	}
	if copies < 1 {
		copies = 1
	}
	var declared sizeSet
	var noSize []string
	pq := 0 // etiquetas a mais pedidas pelo próprio arquivo (^PQ)
	for _, p := range parts {
		if p.declW <= 0 || p.declH <= 0 {
			noSize = append(noSize, "“"+p.name+"”")
		}
		for _, it := range p.items {
			if it.Generated {
				plan.Separators += copies
			}
		}
		// Conta como a impressão conta: cada item vale o que o seu ^PQ pede.
		n := labelsPerCopy(p.items)
		plan.Count += n * copies
		pq += (n - len(p.items)) * copies
		if p.cols > 1 {
			plan.Unit = "linha"
		}
		declared.add(p.declW, p.declH)
	}
	if names := undrawnNames(parts); len(names) > 0 {
		plan.Warnings = append(plan.Warnings, undrawnWarning(names, a.printerLang(plan.Printer)))
	}
	if pq > 0 {
		verb := "saem"
		if pq == 1 {
			verb = "sai"
		}
		plan.Warnings = append(plan.Warnings, fmt.Sprintf(
			"O próprio arquivo pede cópias de algumas etiquetas (comando ^PQ): %s %s a mais, %s no total.",
			verb, countText(pq, "etiqueta"), countText(plan.Count, "etiqueta")))
	}
	if adj.Size != nil {
		plan.Roll = rollText(*adj.Size)
		if adj.Size.Columns <= 1 {
			for i, d := range declared.dims {
				if !sameSize(d[0], d[1], adj.Size.WidthMM, adj.Size.HeightMM) {
					plan.Warnings = append(plan.Warnings, fmt.Sprintf(
						"Há etiqueta de %s, mas o rolo escolhido no painel é %s.", declared.text[i], plan.Roll))
					break
				}
			}
		}
	} else {
		plan.Roll = sizeText(parts[0].widthMM, parts[0].heightMM)
		// TSPL e EPL não medem a etiqueta sozinhas: sem tamanho no arquivo nem no painel, não sai.
		if lang := a.printerLang(plan.Printer); len(noSize) > 0 && (lang == "tspl" || lang == "epl") {
			plan.Error = sizeNeededMsg
			return plan
		}
		if w := declared.mixedWarning("Os arquivos escolhidos"); w != "" {
			plan.Warnings = append(plan.Warnings, w)
		}
		// Sem tamanho no arquivo e sem rolo escolhido, a impressora usa o último tamanho que guardou.
		if len(noSize) > 0 {
			what := noSize[0] + " não diz"
			if len(noSize) > 1 {
				what = strings.Join(noSize[:len(noSize)-1], ", ") + " e " + noSize[len(noSize)-1] + " não dizem"
			}
			plan.Warnings = append(plan.Warnings, what+" o tamanho da etiqueta: sai no último tamanho que a impressora guardou. "+
				"Se o rolo mudou, escolha o tamanho no painel ao lado.")
		}
	}
	return plan
}

// undrawnNames junta, sem repetir, o que as etiquetas usam e o app não sabe desenhar.
func undrawnNames(parts []part) []string {
	seen := map[string]bool{}
	var out []string
	for _, p := range parts {
		for _, it := range p.items {
			if it.Generated {
				continue
			}
			for _, n := range render.Unsupported(it.Context + it.Raw) {
				if !seen[n] {
					seen[n] = true
					out = append(out, n)
				}
			}
		}
	}
	return out
}

// undrawnWarning avisa: em impressora ZPL sai certo, mas a prévia não mostra; nas outras não sai.
func undrawnWarning(names []string, lang string) string {
	list := strings.Join(names, ", ")
	switch lang {
	case "", "zpl":
		return "a prévia não mostra: " + list + " (na impressora sai)"
	case "pdf":
		return list + ": não vai imprimir pelo driver, o app não sabe desenhar. Use uma impressora ZPL."
	}
	return list + ": não vai imprimir nesta impressora (" + strings.ToUpper(lang) + "), o app não sabe desenhar. Use uma impressora ZPL."
}

// planQueue descreve a impressão da fila da Biblioteca.
func (a *App) planQueue(queue []QueueItem) PrintPlan {
	plan := PrintPlan{Printer: a.currentPrinter(), Unit: "etiqueta"}
	_, adj, units, err := a.composeQueue(queue, true)
	if err != nil {
		plan.Error = err.Error()
		return plan
	}
	plan.Count = units
	if adj.Size != nil {
		plan.Roll = rollText(*adj.Size)
	}
	var sizes sizeSet
	for _, q := range queue {
		it, found := a.lib.Get(q.ID)
		if !found || q.Quantity <= 0 {
			continue
		}
		if it.Design != nil {
			sizes.add(it.Design.WidthMM, it.Design.HeightMM)
		} else {
			sizes.add(it.WidthMM, it.HeightMM)
		}
	}
	if w := sizes.mixedWarning("As etiquetas da fila"); w != "" {
		plan.Warnings = append(plan.Warnings, w)
	}
	// Com o rolo escolhido no painel, cada etiqueta da fila tem de ser do tamanho de uma coluna dele.
	if adj.Size != nil && a.adjust().Size != nil {
		colW := adj.Size.LabelWidthMM()
		for _, d := range sizes.dims {
			if !sameSize(d[0], d[1], colW, adj.Size.HeightMM) {
				plan.Warnings = append(plan.Warnings, fmt.Sprintf("Há etiqueta de %s, mas o rolo escolhido no painel é %s.", sizeText(d[0], d[1]), plan.Roll))
				break
			}
		}
	}
	return plan
}
