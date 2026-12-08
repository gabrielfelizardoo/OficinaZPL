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
	// Index é a posição da etiqueta na série (0, 1, 2…): {{seq}} = SeqStart + Index.
	Index int `json:"-"`
	// Template mantém as variáveis escritas como estão (usado para comparar etiquetas salvas).
	Template bool `json:"-"`
	// Now permite fixar a data (testes); vazio = agora.
	Now time.Time `json:"-"`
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
		val := ""
		for k, x := range v.Vars {
			if strings.EqualFold(k, name) {
				val = x
				break
			}
		}
		if strings.TrimSpace(val) == "" {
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
	var problems []Problem
	out := make([]string, qty)
	for i := 0; i < qty; i++ {
		v.Index = i
		raw, p := Generate(d, v)
		if i == 0 {
			problems = p
		}
		out[i] = raw
	}
	return out, problems
}

// Sample são valores de exemplo para mostrar a etiqueta na tela.
func Sample(d Design, given Values) Values {
	v := given
	if v.SeqStart == 0 {
		v.SeqStart = 1
	}
	vars := map[string]string{}
	for k, x := range given.Vars {
		vars[k] = x
	}
	for _, name := range Variables(d).Custom {
		found := false
		for k, x := range vars {
			if strings.EqualFold(k, name) && strings.TrimSpace(x) != "" {
				found = true
			}
		}
		if !found {
			vars[name] = strings.ToUpper(name)
		}
	}
	v.Vars = vars
	return v
}
