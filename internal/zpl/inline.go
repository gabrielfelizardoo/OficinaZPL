package zpl

import (
	"regexp"
	"strconv"
	"strings"
)

// inlineDGRe pega uma definição de gráfico ~DGnome,t,w,dados. Os dados vão até o próximo ^ ou ~
// e podem ter quebras de linha (hexadecimal, com ou sem compressão, ou Z64/B64).
var inlineDGRe = regexp.MustCompile(`(?i)~DG([^,^~\r\n]+),(\d+),(\d+),([^^~]*)`)

// inlineXGRe pega um desenho guardado na impressora: ^XGnome[,mx[,my]].
var inlineXGRe = regexp.MustCompile(`(?i)\^XG([^,^~\r\n]+)(?:,(\d+))?(?:,(\d+))?`)

// fnNumRe pega o número de um campo ^FN (^FN1 ou ^FN1"rótulo").
var fnNumRe = regexp.MustCompile(`^\^(?i:FN)0*(\d+)`)

// globalCodes são os comandos que não desenham nada e valem para a etiqueta toda (ver ExpandFormats).
var globalCodes = map[string]bool{"PQ": true, "PW": true, "LL": true, "LT": true, "LS": true}

type graphicDef struct{ total, rowBytes, data string }

// inlineDefs junta as definições ~DG de context por nome (com defKey). Vale a última de cada nome.
func inlineDefs(context string) map[string]graphicDef {
	defs := map[string]graphicDef{}
	for _, m := range inlineDGRe.FindAllStringSubmatch(context, -1) {
		defs[defKey(m[1], ".GRF")] = graphicDef{total: m[2], rowBytes: m[3], data: strings.Join(strings.Fields(m[4]), "")}
	}
	return defs
}

// InlineGraphics troca os ^XG de raw pelo próprio gráfico (^GFA) tirado da definição ~DG que está
// em context. Assim uma etiqueta salva sozinha continua saindo com a imagem, mesmo que a
// definição tenha ficado fora dela. Com fator de ampliação diferente de 1, ou sem definição, o
// ^XG fica como está.
func InlineGraphics(raw, context string) string {
	defs := inlineDefs(context)
	if len(defs) == 0 || !strings.Contains(strings.ToUpper(raw), "^XG") {
		return raw
	}
	return inlineXGRe.ReplaceAllStringFunc(raw, func(s string) string {
		m := inlineXGRe.FindStringSubmatch(s)
		if (m[2] != "" && m[2] != "1") || (m[3] != "" && m[3] != "1") {
			return s // ampliado: o ^GF não amplia, fica como está
		}
		d, ok := defs[defKey(m[1], ".GRF")]
		if !ok {
			return s
		}
		// ^GFA,t,t,w,dados: o total de bytes vai duas vezes, como o ^GF pede
		return "^GFA," + d.total + "," + d.total + "," + d.rowBytes + "," + d.data
	})
}

// Graphic descreve um ^XG ampliado: o nome como está na etiqueta, o fator e o tamanho do
// gráfico original em pontos (sem ampliar).
type Graphic struct {
	Name   string
	Def    string // a definição ~DG, sempre com o nome GraphicName
	MX, MY int
	W, H   int
}

// GraphicName é o nome com que Graphic.Def define o gráfico, para quem desenha chamar com ^XG.
const GraphicName = "R:OZ.GRF"

// MagnifyGraphics troca cada ^XG ampliado de raw (com definição em context) pelo texto que draw
// devolve. Se draw não puder desenhar (ok=false), o ^XG fica como está. O pacote zpl não desenha:
// quem chama passa o desenho (o pacote render importa zpl).
func MagnifyGraphics(raw, context string, draw func(Graphic) (string, bool)) string {
	defs := inlineDefs(context)
	if len(defs) == 0 || !strings.Contains(strings.ToUpper(raw), "^XG") {
		return raw
	}
	return inlineXGRe.ReplaceAllStringFunc(raw, func(s string) string {
		m := inlineXGRe.FindStringSubmatch(s)
		d, ok := defs[defKey(m[1], ".GRF")]
		if !ok {
			return s
		}
		mx, my := factor(m[2]), factor(m[3])
		if mx < 1 || my < 1 || (mx == 1 && my == 1) || mx > 10 || my > 10 {
			return s // sem ampliação (InlineGraphics já trocou) ou fator que a impressora recusa
		}
		total, _ := strconv.Atoi(d.total)
		rowBytes, _ := strconv.Atoi(d.rowBytes)
		if rowBytes < 1 {
			return s
		}
		g := Graphic{Name: m[1], Def: "~DG" + GraphicName + "," + d.total + "," + d.rowBytes + "," + d.data, MX: mx, MY: my, W: rowBytes * 8, H: total / rowBytes}
		if out, ok := draw(g); ok {
			return out
		}
		return s
	})
}

// factor lê o fator de ampliação de um ^XG; sem número, vale 1.
func factor(s string) int {
	if s == "" {
		return 1
	}
	n, _ := strconv.Atoi(s)
	return n
}

// ExpandFormats troca o modelo gravado (^XF) de raw pelo conteúdo do modelo, que está em context
// (^DF). Cada campo ^FN do modelo recebe o dado que a etiqueta deu para o mesmo número (com o ^FH
// dela), e o ^FN sai, porque o campo já tem o dado fixo. O que sobra da etiqueta (outros elementos,
// ^PQ) vem depois do modelo. Sem o modelo em context, raw fica igual. Modelo dentro de modelo é
// trocado até maxModelDepth vezes.
func ExpandFormats(raw, context string) string {
	for i := 0; i < maxModelDepth; i++ {
		next, ok := expandModel(raw, context)
		if !ok {
			break
		}
		raw = next
	}
	return raw
}

// fnData é o que a etiqueta deu a um ^FN: o ^FD (vazio se não deu), o ^FH, se houver, e o ^CI que
// valia ali (os acentos do dado dependem dele, não do que o modelo usa).
type fnData struct{ fd, fh, ci string }

// expandModel troca o primeiro ^XF que tem modelo em context. ok=false se não há nenhum.
func expandModel(raw, context string) (string, bool) {
	toks := cmdTokens(raw)
	for i, t := range toks {
		if code(t) != "XF" {
			continue
		}
		body, found := modelBody(context, defKey(t[3:], ".ZPL"))
		if !found {
			continue
		}
		// a etiqueta sem o ^XF (e sem o ^FS que o fecha)
		after := toks[i+1:]
		if len(after) > 0 && code(after[0]) == "FS" {
			after = after[1:]
		}
		// o que vem antes do ^XF (^CI, ^LH, ^CF…) continua antes do modelo, porque vale para ele
		chunks := splitChunks(toks[:i])
		nBefore := len(chunks)
		chunks = append(chunks, splitChunks(after)...)
		// com outro ^XF por trocar, os dados ficam: o outro modelo pode usar os mesmos campos
		more := hasCode(after, "XF") || hasCode(toks[:i], "XF") || hasCode(body, "XF")
		modelChunks := splitChunks(body)
		modelKeys := map[string]bool{}
		for _, c := range modelChunks {
			if k := fnKey(c); k != "" {
				modelKeys[k] = true
			}
		}
		// o dado da etiqueta vai para o campo do modelo; esse campo da etiqueta não fica sobrando
		data := map[string]fnData{}
		consumed := make([]bool, len(chunks))
		ciBefore, ciNow := "^CI0", "^CI0"
		for n, c := range chunks {
			ciNow = lastCI(c, ciNow)
			if n < nBefore {
				ciBefore = ciNow
			}
			k := fnKey(c)
			if k == "" {
				continue
			}
			// campo sem par em nenhum modelo não imprime; solto na etiqueta, sairia no canto
			consumed[n] = !more
			if _, seen := data[k]; !seen && modelKeys[k] {
				data[k] = dataOf(c)
				d := data[k]
				d.ci = ciNow
				data[k] = d
			}
		}

		var out []string
		ciModel := ciBefore
		for _, c := range modelChunks {
			ciModel = lastCI(c, ciModel)
			k := fnKey(c)
			d, has := data[k]
			switch {
			case k == "":
				out = append(out, c...)
			case has && d.fd != "":
				if d.ci == ciModel {
					d.ci = ""
				}
				out = append(out, fieldWith(c, d)...)
				if d.ci != "" {
					out = append(out, ciModel) // o resto do modelo volta ao ^CI dele
				}
			case hasFD(c): // a etiqueta não deu dado: vale o do modelo
				out = append(out, withoutFN(c)...)
			}
		}
		var before, left []string
		for n, c := range chunks {
			dst := &left
			if n < nBefore {
				dst = &before
			}
			if !consumed[n] {
				*dst = append(*dst, c...)
				continue
			}
			// o campo foi para o modelo, mas os comandos gerais dele (^PQ, ^CF…) continuam valendo
			for _, t := range c {
				if isState(code(t)) || globalCodes[code(t)] {
					*dst = append(*dst, t)
				}
			}
		}
		return "^XA" + strings.Join(before, "") + strings.Join(out, "") + strings.Join(left, "") + "^XZ", true
	}
	return raw, false
}

// modelBody devolve o corpo do último ^DF com esse nome em context (sem ^XA, ^DF nome^FS e ^XZ).
func modelBody(context, key string) ([]string, bool) {
	var body []string
	found := false
	for _, block := range blockRe.FindAllString(context, -1) {
		toks := cmdTokens(block)
		for j, t := range toks {
			if code(t) != "DF" || defKey(t[3:], ".ZPL") != key {
				continue
			}
			rest := toks[j+1:]
			if len(rest) > 0 && code(rest[0]) == "FS" {
				rest = rest[1:]
			}
			body, found = rest, true
			break
		}
	}
	return body, found
}

// cmdTokens separa o texto em comandos, sem ^XA e ^XZ e sem quebras de linha no fim.
func cmdTokens(s string) []string {
	var out []string
	for _, t := range tokens(s) {
		t = strings.TrimRight(t, "\r\n")
		if c := code(t); c == "XA" || c == "XZ" {
			continue
		}
		out = append(out, t)
	}
	return out
}

// splitChunks separa os comandos em campos: cada um vai até o ^FS que o fecha.
func splitChunks(toks []string) [][]string {
	var chunks [][]string
	var cur []string
	for _, t := range toks {
		cur = append(cur, t)
		if code(t) == "FS" {
			chunks = append(chunks, cur)
			cur = nil
		}
	}
	if len(cur) > 0 {
		chunks = append(chunks, cur)
	}
	return chunks
}

// fnKey devolve o número do ^FN de um campo ("" se não tem).
func fnKey(c []string) string {
	for _, t := range c {
		if m := fnNumRe.FindStringSubmatch(t); m != nil {
			return m[1]
		}
	}
	return ""
}

func dataOf(c []string) fnData {
	var d fnData
	for _, t := range c {
		switch code(t) {
		case "FD":
			d.fd = t
		case "FV":
			d.fd = "^FD" + t[3:]
		case "FH":
			d.fh = t
		}
	}
	return d
}

func hasFD(c []string) bool { return hasCode(c, "FD") }

func hasCode(c []string, want string) bool {
	for _, t := range c {
		if code(t) == want {
			return true
		}
	}
	return false
}

// lastCI devolve o último ^CI de c, ou o que já valia.
func lastCI(c []string, cur string) string {
	for _, t := range c {
		if code(t) == "CI" {
			cur = strings.TrimSpace(t)
		}
	}
	return cur
}

// fieldWith refaz o campo do modelo com o dado da etiqueta: sai o ^FD, o ^FH e o ^FN do modelo, e
// entram o ^FH (se a etiqueta tinha) e o ^FD dela, antes do ^FS.
func fieldWith(c []string, d fnData) []string {
	var out []string
	for _, t := range c {
		switch code(t) {
		case "FD", "FV", "FH", "FS", "FN":
			continue
		}
		out = append(out, t)
	}
	if d.ci != "" {
		out = append(out, d.ci)
	}
	if d.fh != "" {
		out = append(out, d.fh)
	}
	return append(out, d.fd, "^FS")
}

// withoutFN tira o ^FN de um campo que ficou com dado fixo. Sem modelo, o número do campo não faz
// nada, e a prévia (zebrash) não desenha campo ^FN com ^FD: sem ele o desenho é o mesmo.
func withoutFN(c []string) []string {
	var out []string
	for _, t := range c {
		if code(t) != "FN" {
			out = append(out, t)
		}
	}
	return out
}
