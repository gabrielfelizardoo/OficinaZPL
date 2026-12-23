package sheet

import (
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// builtinFormats são os formatos embutidos do Excel (numFmtId menor que 164). O que não
// estiver aqui, nem no styles.xml, vale como General.
var builtinFormats = map[int]string{
	0: "General", 1: "0", 2: "0.00", 3: "#,##0", 4: "#,##0.00",
	9: "0%", 10: "0.00%", 11: "0.00E+00", 12: "# ?/?", 13: "# ??/??",
	14: "dd/mm/yyyy", 15: "d-mmm-yy", 16: "d-mmm", 17: "mmm-yy",
	18: "h:mm AM/PM", 19: "h:mm:ss AM/PM", 20: "h:mm", 21: "h:mm:ss", 22: "dd/mm/yyyy hh:mm",
	37: "#,##0 ;(#,##0)", 38: "#,##0 ;[Red](#,##0)",
	39: "#,##0.00;(#,##0.00)", 40: "#,##0.00;[Red](#,##0.00)",
	45: "mm:ss", 46: "[h]:mm:ss", 47: "mmss.0", 48: "##0.0E+0", 49: "@",
}

var (
	mesesCurto = [...]string{"jan", "fev", "mar", "abr", "mai", "jun", "jul", "ago", "set", "out", "nov", "dez"}
	mesesLongo = [...]string{"janeiro", "fevereiro", "março", "abril", "maio", "junho", "julho", "agosto", "setembro", "outubro", "novembro", "dezembro"}
	diasCurto  = [...]string{"dom", "seg", "ter", "qua", "qui", "sex", "sáb"}
	diasLongo  = [...]string{"domingo", "segunda-feira", "terça-feira", "quarta-feira", "quinta-feira", "sexta-feira", "sábado"}
)

// maxSerial é o dia seguinte a 31/12/9999, a última data do Excel.
const maxSerial = 2958466

// maxPlaces é o máximo de casas ou de zeros à esquerda que um formato do Excel mostra.
const maxPlaces = 30

// formatCell devolve um número da planilha como o Excel mostraria no Brasil: vírgula
// decimal, ponto de milhar, datas dd/mm/aaaa e horas hh:mm, sem o símbolo da moeda.
// v é o número como está no XML e code é o formato da célula.
func formatCell(v, code string, date1904 bool) string {
	// O float vem antes: um expoente absurdo (1e999999999) faria a conta exata ocupar a
	// memória toda. Aqui ele dá erro (ou zero) e nem chega lá.
	f, err := strconv.ParseFloat(v, 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		return v
	}
	r := new(big.Rat)
	if f != 0 {
		if _, ok := r.SetString(v); !ok {
			return v
		}
	}
	secs := splitSections(code)
	sec := secs[0]
	if r.Sign() < 0 && len(secs) > 1 {
		sec = secs[1] // a segunda seção é a do negativo; o sinal sai pelo código
	}
	toks := tokenize(sec)
	switch {
	case isDateToks(toks):
		if f < 0 || f >= maxSerial {
			return formatNumber(v) // antes de 1900 ou depois de 9999 não há data: sai o número
		}
		return formatDate(f, toks, date1904)
	case !hasKind(toks, "D") || hasKind(toks, "E") || hasKind(toks, "F"):
		// texto, General, notação científica e fração ("# ?/?"): como General
		return formatNumber(v)
	}
	return formatDigits(r, toks)
}

// splitSections separa as seções do formato (";" fora de aspas e colchetes).
func splitSections(code string) []string {
	var out []string
	start := 0
	inQuote, inBracket, esc := false, false, false
	for i, r := range code {
		switch {
		case esc:
			esc = false
		case inQuote:
			inQuote = r != '"'
		case inBracket:
			inBracket = r != ']'
		case r == '"':
			inQuote = true
		case r == '[':
			inBracket = true
		case r == '\\' || r == '_' || r == '*':
			esc = true
		case r == ';':
			out = append(out, code[start:i])
			start = i + 1
		}
	}
	return append(out, code[start:])
}

// fTok é um pedaço de uma seção de formato.
type fTok struct {
	k byte // 'L' texto; 'D' dígito (0, # ou ?); 'P' ponto; 'C' vírgula; 'T' %; 'F' barra;
	// 'E' notação científica; 'X' @; 'Y' ano; 'd' dia; 'M' mês; 'm' minuto; 'H' hora;
	// 'S' segundo; 'A' AM/PM; 'R' tempo decorrido ([h], [mm], [ss])
	ch   rune   // dígito, ou a letra em minúsculo
	n    int    // quantas vezes a letra se repete (mm = 2)
	text string // o texto que sai, para separadores e literais
}

// tokenize quebra uma seção de formato. Texto entre aspas e caracteres escapados viram
// literais; colchetes como [$R$-416] e [Red] somem, e [h], [mm], [ss] viram tempo decorrido.
func tokenize(sec string) []fTok {
	rs := []rune(sec)
	var out []fTok
	for i := 0; i < len(rs); {
		r := rs[i]
		lr := unicode.ToLower(r)
		switch {
		case r == '"':
			j := i + 1
			for j < len(rs) && rs[j] != '"' {
				j++
			}
			out = append(out, fTok{k: 'L', text: string(rs[i+1 : j])})
			i = j + 1
		case r == '\\':
			if i+1 < len(rs) {
				out = append(out, fTok{k: 'L', text: string(rs[i+1])})
			}
			i += 2
		case r == '_' || r == '*':
			i += 2 // espaço ou preenchimento do Excel: não sai nada
		case r == '[':
			j := i + 1
			for j < len(rs) && rs[j] != ']' {
				j++
			}
			inner := strings.ToLower(string(rs[i+1 : j]))
			if inner != "" && strings.ContainsRune("hms", rune(inner[0])) && strings.Count(inner, inner[:1]) == len(inner) {
				out = append(out, fTok{k: 'R', ch: rune(inner[0]), n: len(inner)})
			}
			i = j + 1
		case lr == 'y' || lr == 'd' || lr == 'h' || lr == 's' || lr == 'm':
			j := i
			for j < len(rs) && unicode.ToLower(rs[j]) == lr {
				j++
			}
			out = append(out, fTok{k: letterKind(lr), ch: lr, n: j - i})
			i = j
		case lr == 'a' && strings.HasPrefix(strings.ToLower(string(rs[i:])), "am/pm"):
			out = append(out, fTok{k: 'A', n: 5})
			i += 5
		case lr == 'a' && strings.HasPrefix(strings.ToLower(string(rs[i:])), "a/p"):
			out = append(out, fTok{k: 'A', n: 3})
			i += 3
		case lr == 'e' && i+1 < len(rs) && (rs[i+1] == '+' || rs[i+1] == '-'):
			out = append(out, fTok{k: 'E', text: "E"})
			i += 2
		case r == '0' || r == '#' || r == '?':
			out = append(out, fTok{k: 'D', ch: r, text: string(r)})
			i++
		case r == '.':
			out = append(out, fTok{k: 'P', text: "."})
			i++
		case r == ',':
			out = append(out, fTok{k: 'C', text: ","})
			i++
		case r == '%':
			out = append(out, fTok{k: 'T', text: "%"})
			i++
		case r == '/':
			out = append(out, fTok{k: 'F', text: "/"})
			i++
		case r == '@':
			out = append(out, fTok{k: 'X', text: "@"})
			i++
		default:
			out = append(out, fTok{k: 'L', text: string(r)})
			i++
		}
	}
	resolveMinutes(out)
	return out
}

// resolveMinutes decide se "mm" é minuto (vem depois de hora ou antes de segundo) ou mês.
func resolveMinutes(toks []fTok) {
	for i := range toks {
		if toks[i].k != 'M' {
			continue
		}
		p, nx := neighbour(toks, i, -1), neighbour(toks, i, 1)
		hourBefore := p >= 0 && (toks[p].k == 'H' || toks[p].k == 'R' && toks[p].ch == 'h')
		secondAfter := nx >= 0 && (toks[nx].k == 'S' || toks[nx].k == 'R' && toks[nx].ch == 's')
		if hourBefore || secondAfter {
			toks[i].k = 'm'
		}
	}
}

// neighbour acha o token vizinho (dir = -1 ou 1) pulando separadores e textos.
func neighbour(toks []fTok, i, dir int) int {
	for j := i + dir; j >= 0 && j < len(toks); j += dir {
		switch toks[j].k {
		case 'L', 'P', 'C', 'F':
			continue
		}
		return j
	}
	return -1
}

func hasKind(toks []fTok, kinds string) bool {
	for _, t := range toks {
		if strings.IndexByte(kinds, t.k) >= 0 {
			return true
		}
	}
	return false
}

// isDateToks diz se a seção mostra data ou hora.
func isDateToks(toks []fTok) bool {
	return hasKind(toks, "YdHSRAMm")
}

// isDateFormat diz se o formato (uma seção) mostra data ou hora.
func isDateFormat(sec string) bool {
	return isDateToks(tokenize(sec))
}

// formatDigits formata um número com casas, milhar e %: só os dígitos do formato saem;
// texto, moeda e colchetes somem. Arredonda a metade para longe do zero, em decimal exato.
func formatDigits(r *big.Rat, toks []fTok) string {
	var nPct, intMin, fracMin, fracMax int
	thousands, afterPoint := false, false
	for _, t := range toks {
		switch t.k {
		case 'P':
			afterPoint = true
		case 'C':
			if !afterPoint {
				thousands = true
			}
		case 'T':
			nPct++
		case 'D':
			if afterPoint {
				fracMax++
				if t.ch == '0' {
					fracMin++
				}
			} else if t.ch == '0' {
				intMin++
			}
		}
	}
	intMin, fracMin, fracMax, nPct = min(intMin, maxPlaces), min(fracMin, maxPlaces), min(fracMax, maxPlaces), min(nPct, 3)
	// o valor, com % (x100) e as casas do formato, arredondado para inteiro
	x := new(big.Rat).Abs(r)
	scale := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(fracMax+2*nPct)), nil)
	x.Mul(x, new(big.Rat).SetInt(scale))
	x.Add(x, big.NewRat(1, 2))
	n := new(big.Int).Quo(x.Num(), x.Denom()) // x não é negativo: Quo é o piso
	neg := r.Sign() < 0 && n.Sign() != 0      // -0,00 sai como 0,00

	s := n.String()
	if len(s) <= fracMax {
		s = strings.Repeat("0", fracMax-len(s)+1) + s
	}
	ip, fp := s[:len(s)-fracMax], s[len(s)-fracMax:]
	for len(fp) > fracMin && strings.HasSuffix(fp, "0") {
		fp = fp[:len(fp)-1]
	}
	ip = strings.TrimLeft(ip, "0")
	if len(ip) < intMin {
		ip = strings.Repeat("0", intMin-len(ip)) + ip
	}
	if ip == "" {
		ip = "0"
	}
	if thousands {
		ip = groupThousands(ip)
	}
	out := ip
	if fp != "" {
		out += "," + fp
	}
	out += strings.Repeat("%", nPct)
	if neg {
		out = "-" + out
	}
	return out
}

// groupThousands põe ponto a cada três algarismos: "1234567" → "1.234.567".
func groupThousands(s string) string {
	var b strings.Builder
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(c)
	}
	return b.String()
}

// formatDate mostra um número de data/hora do Excel (serial) com o formato dado.
func formatDate(serial float64, toks []fTok, date1904 bool) string {
	ms := int64(math.Round(serial * 86400000)) // arredonda para o milissegundo
	days := ms / 86400000
	base := time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)
	switch {
	case date1904:
		base = time.Date(1904, 1, 1, 0, 0, 0, 0, time.UTC)
	case days < 60:
		base = time.Date(1899, 12, 31, 0, 0, 0, 0, time.UTC) // o Excel tem um 29/02/1900 que não existe
	}
	d := base.AddDate(0, 0, int(days))
	total := ms / 1000 // segundos desde o começo do dia 0: é o que [h]:mm soma
	hour := int(ms % 86400000 / 3600000)
	mi := int(total / 60 % 60)
	se := int(total % 60)
	h12 := hour % 12
	if h12 == 0 {
		h12 = 12
	}
	ampm := hasKind(toks, "A")
	var b strings.Builder
	for _, t := range toks {
		switch t.k {
		case 'L', 'P', 'C', 'T', 'F':
			b.WriteString(t.text)
		case 'Y':
			if t.n <= 2 {
				fmt.Fprintf(&b, "%02d", d.Year()%100)
			} else {
				fmt.Fprintf(&b, "%04d", d.Year())
			}
		case 'd':
			switch {
			case t.n >= 4:
				b.WriteString(diasLongo[int(d.Weekday())])
			case t.n == 3:
				b.WriteString(diasCurto[int(d.Weekday())])
			default:
				writeNum(&b, d.Day(), t.n)
			}
		case 'M':
			switch {
			case t.n >= 4:
				b.WriteString(mesesLongo[int(d.Month())-1])
			case t.n == 3:
				b.WriteString(mesesCurto[int(d.Month())-1])
			default:
				writeNum(&b, int(d.Month()), t.n)
			}
		case 'H':
			v := hour
			if ampm {
				v = h12
			}
			writeNum(&b, v, t.n)
		case 'm':
			writeNum(&b, mi, t.n)
		case 'S':
			writeNum(&b, se, t.n)
		case 'A':
			s := "AM"
			if hour >= 12 {
				s = "PM"
			}
			if t.n == 3 {
				s = s[:1] // "A/P"
			}
			b.WriteString(s)
		case 'R':
			v := total
			switch t.ch {
			case 'h':
				v = total / 3600
			case 'm':
				v = total / 60
			}
			writeNum(&b, int(v), t.n)
		}
	}
	return b.String()
}

// writeNum escreve v com pelo menos n dígitos (dd = 2).
func writeNum(b *strings.Builder, v, n int) {
	if n >= 2 {
		fmt.Fprintf(b, "%02d", v)
	} else {
		fmt.Fprintf(b, "%d", v)
	}
}

// letterKind diz o tipo de token de uma letra de data/hora (y, d, h, s, m).
func letterKind(lr rune) byte {
	switch lr {
	case 'y':
		return 'Y'
	case 'h':
		return 'H'
	case 's':
		return 'S'
	case 'm':
		return 'M' // mês ou minuto: resolveMinutes decide
	}
	return 'd'
}
