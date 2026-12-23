package designer

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Variáveis aceitas nos textos, códigos de barras e QR codes:
//
//	{{data}}  {{data+30}}  {{data-1}}   data de hoje (dd/mm/aaaa), com ou sem dias somados
//	{{dia}} {{mes}} {{ano}}             partes da data (aceitam +N/-N dias também)
//	{{hora}}                            hora atual (hh:mm)
//	{{seq}}                             número sequencial (início e dígitos escolhidos na impressão)
//	{{qualquer_nome}}                   valor digitado na hora de imprimir (ex.: {{lote}})
var varRe = regexp.MustCompile(`\{\{\s*([A-Za-z_][A-Za-z0-9_]*)\s*(?:([+-])\s*(\d+))?\s*\}\}`)

var builtins = map[string]bool{"data": true, "dia": true, "mes": true, "ano": true, "hora": true, "seq": true}

// Values são os valores usados para preencher as variáveis.
type Values struct {
	Vars      map[string]string `json:"vars"`
	SeqStart  int               `json:"seqStart"`
	SeqDigits int               `json:"seqDigits"`
	// ItemID é a etiqueta da Biblioteca aberta no Criador ("" = não salva): PrintDesign guarda nela o último número.
	ItemID string `json:"itemId"`
	// Index é a posição da etiqueta na série (0, 1, 2…): {{seq}} = SeqStart + Index.
	Index int `json:"-"`
	// Template mantém as variáveis escritas como estão (usado para comparar etiquetas salvas).
	Template bool `json:"-"`
	// Now permite fixar a data (testes); vazio = agora.
	Now time.Time `json:"-"`
	// EmptyOK: variável que está em Vars com valor vazio é célula opcional (vira texto vazio),
	// e não falta o valor. Se o nome nem está em Vars, continua faltando.
	EmptyOK bool `json:"-"`
}

func (v Values) now() time.Time {
	if v.Now.IsZero() {
		return time.Now()
	}
	return v.Now
}

// Apply troca as variáveis do texto. Devolve também as variáveis livres sem valor.
func (v Values) Apply(s string) (string, []string) {
	var missing []string
	out := varRe.ReplaceAllStringFunc(s, func(m string) string {
		if v.Template {
			return m
		}
		g := varRe.FindStringSubmatch(m)
		name := strings.ToLower(g[1])
		days := 0
		if g[3] != "" {
			days, _ = strconv.Atoi(g[3])
			if g[2] == "-" {
				days = -days
			}
		}
		t := v.now().AddDate(0, 0, days)
		switch name {
		case "data":
			return t.Format("02/01/2006")
		case "dia":
			return t.Format("02")
		case "mes":
			return t.Format("01")
		case "ano":
			return t.Format("2006")
		case "hora":
			return t.Format("15:04")
		case "seq":
			n := v.SeqStart + v.Index
			if v.SeqDigits > 0 {
				return fmt.Sprintf("%0*d", min(v.SeqDigits, MaxSeqDigits), n)
			}
			return strconv.Itoa(n)
		}
		// se a mesma variável veio com duas chaves, usa a que tem valor
		val, found := "", false
		for k, x := range v.Vars {
			if strings.EqualFold(k, name) && (!found || strings.TrimSpace(val) == "") {
				val, found = x, true
			}
		}
		if strings.TrimSpace(val) == "" && !(found && v.EmptyOK) {
			missing = append(missing, name)
		}
		return val
	})
	return out, missing
}

// Info resume as variáveis usadas num desenho.
type Info struct {
	Custom   []string `json:"custom"`
	UsesSeq  bool     `json:"usesSeq"`
	UsesDate bool     `json:"usesDate"`
}

// HasAny diz se a etiqueta muda de uma impressão para outra.
func (i Info) HasAny() bool { return len(i.Custom) > 0 || i.UsesSeq || i.UsesDate }

// TemVariavel diz se o texto tem alguma variável ({{nome}}, {{seq}}…).
func TemVariavel(s string) bool { return varRe.MatchString(s) }

// Variables lista as variáveis usadas no desenho.
func Variables(d Design) Info {
	info := Info{Custom: []string{}}
	seen := map[string]bool{}
	for _, e := range d.Elements {
		for _, g := range varRe.FindAllStringSubmatch(e.Text, -1) {
			name := strings.ToLower(g[1])
			switch {
			case name == "seq":
				info.UsesSeq = true
			case builtins[name]:
				info.UsesDate = true
			case !seen[name]:
				seen[name] = true
				info.Custom = append(info.Custom, name)
			}
		}
	}
	sort.Strings(info.Custom)
	return info
}

// MaxBatch é o máximo de etiquetas geradas de uma vez por Batch.
const MaxBatch = 10000

// MaxSeqDigits limita os dígitos do {{seq}} (zeros à esquerda): o suficiente para qualquer número.
const MaxSeqDigits = 18

// Batch gera uma etiqueta para cada unidade (cada uma com o seu {{seq}}).
func Batch(d Design, v Values, qty int) ([]string, []Problem) {
	if qty < 1 {
		qty = 1
	}
	if qty > MaxBatch {
		return nil, []Problem{{Message: fmt.Sprintf("quantidade de %d etiquetas passa do máximo de %d por vez", qty, MaxBatch)}}
	}
	out := make([]string, qty)
	for i := 0; i < qty; i++ {
		v.Index = i
		raw, p := Generate(d, v)
		out[i] = raw
		// confere todas: um {{seq}} que ganha dígito (999 -> 1000) pode quebrar um EAN-13
		if len(p) > 0 {
			return out[:i+1], labelProblems(p, i, v, Variables(d).UsesSeq)
		}
	}
	return out, nil
}

// labelProblems diz qual etiqueta tem o problema. A primeira segue a mensagem de sempre.
func labelProblems(p []Problem, i int, v Values, usesSeq bool) []Problem {
	if i == 0 {
		return p
	}
	prefix := fmt.Sprintf("etiqueta %d: ", i+1)
	if usesSeq {
		prefix = fmt.Sprintf("etiqueta %d (número %d): ", i+1, v.SeqStart+i)
	}
	out := make([]Problem, len(p))
	for k, x := range p {
		x.Message = prefix + x.Message
		out[k] = x
	}
	return out
}

// Sample são valores de exemplo para mostrar a etiqueta na tela.
func Sample(d Design, given Values) Values {
	v, _ := SampleOnly(d, given)
	return v
}

// SampleOnly faz como Sample e diz se algum valor foi inventado. A fila da Biblioteca precisa
// saber: uma etiqueta com exemplo não pode sair sem os valores de verdade.
//
// Valor que a pessoa deu nunca muda. Para variável livre sem valor:
//   - se usada em código de barras, escolhe o primeiro exemplo que o código aceita (primeiro o
//     nome em maiúsculas, depois números de 1 a 14 dígitos, depois "0"); para EAN usa sem o verificador;
//   - se só aparece em texto ou QR code, usa o nome em maiúsculas.
//
// Ao escolher, as variáveis ainda sem exemplo contam com o nome em maiúsculas.
func SampleOnly(d Design, given Values) (Values, bool) {
	v := given
	if v.SeqStart == 0 {
		v.SeqStart = 1
	}
	vars := map[string]string{}
	for k, x := range given.Vars {
		vars[k] = x
	}
	var pending []string
	for _, name := range Variables(d).Custom {
		if hasGiven(given, name) {
			continue
		}
		pending = append(pending, name)
		setVar(vars, name, strings.ToUpper(name))
	}
	for _, name := range pending {
		setVar(vars, name, exemplo(d, name, vars, v))
	}
	v.Vars = vars
	return v, len(pending) > 0
}

// hasGiven diz se a pessoa deu valor para a variável (ou deixou vazio, com EmptyOK).
func hasGiven(v Values, name string) bool {
	for k, x := range v.Vars {
		if strings.EqualFold(k, name) && (strings.TrimSpace(x) != "" || v.EmptyOK) {
			return true
		}
	}
	return false
}

// setVar põe o valor da variável, trocando chaves com o mesmo nome.
func setVar(vars map[string]string, name, val string) {
	for k := range vars {
		if strings.EqualFold(k, name) {
			delete(vars, k)
		}
	}
	vars[name] = val
}

// exemplo escolhe o valor de exemplo de uma variável livre.
func exemplo(d Design, name string, vars map[string]string, base Values) string {
	dflt := strings.ToUpper(name)
	var usos []Element
	for _, e := range d.Elements {
		if e.Type == "codigo" && usaVariavel(e.Text, name) {
			usos = append(usos, e)
		}
	}
	if len(usos) == 0 {
		return dflt
	}
	for _, c := range candidatosDe(name) {
		trial := map[string]string{}
		for k, x := range vars {
			trial[k] = x
		}
		setVar(trial, name, c)
		tv := base
		tv.Vars = trial
		ok := true
		for _, e := range usos {
			text, _ := tv.Apply(e.Text)
			if _, _, err := barcode(e, "N", text); err != nil {
				ok = false
				break
			}
		}
		if ok {
			return c
		}
	}
	return dflt
}

// candidatosDe: nome em maiúsculas, depois 1 a 14 algarismos do começo de "1234567890123456789",
// e um "0".
func candidatosDe(name string) []string {
	out := []string{strings.ToUpper(name)}
	const digitos = "1234567890123456789"
	for n := 1; n <= 14; n++ {
		out = append(out, digitos[:n])
	}
	return append(out, "0")
}

// usaVariavel diz se o texto usa a variável (sem diferenciar maiúsculas).
func usaVariavel(text, name string) bool {
	for _, g := range varRe.FindAllStringSubmatch(text, -1) {
		if strings.EqualFold(g[1], name) {
			return true
		}
	}
	return false
}
