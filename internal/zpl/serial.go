package zpl

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Numeração que a própria impressora faz: ^SN e ^SF mudam o campo a cada etiqueta do ^PQ. Quem
// desenha a etiqueta (TSPL, EPL, driver e PDF) precisa fazer essa conta, porque cada número é um
// desenho diferente. Regras do manual ZPL II da Zebra.

var serialRe = regexp.MustCompile(`(?i)\^S[NF]`)

// SerialRun é um desenho da etiqueta: em que passo da numeração ela está e quantas saem iguais.
type SerialRun struct{ Step, Copies int }

// Serialized diz se a etiqueta (ou o modelo que ela usa, em context) numera sozinha.
func Serialized(raw, context string) bool {
	return serialRe.MatchString(raw) || serialRe.MatchString(context)
}

// SerialRuns divide as etiquetas do ^PQ em desenhos. Sem numeração, é um desenho só, com todas as
// cópias. O total é sempre Copies(raw): confira o limite antes, porque um ^PQ enorme vira uma lista enorme.
func SerialRuns(raw, context string) []SerialRun {
	total := Copies(raw)
	if !Serialized(raw, context) {
		return []SerialRun{{0, total}}
	}
	each := replicates(raw)
	var runs []SerialRun
	for step := 0; total > 0; step++ {
		n := min(each, total)
		runs = append(runs, SerialRun{step, n})
		total -= n
	}
	return runs
}

// replicates lê quantas etiquetas saem com cada número: o terceiro valor do último ^PQ. 0 e 1 dão
// no mesmo (cada número sai uma vez).
func replicates(raw string) int {
	i := strings.LastIndex(strings.ToUpper(raw), "^PQ")
	if i < 0 {
		return 1
	}
	params, _, _ := strings.Cut(raw[i+3:], "^")
	p := strings.Split(params, ",")
	if len(p) < 3 {
		return 1
	}
	n, _ := strconv.Atoi(strings.TrimSpace(p[2]))
	return max(n, 1)
}

// SerialStep troca ^SN e ^SF pelo dado que sai no passo pedido (0 = primeira etiqueta). Os modelos
// (^XF) já devem estar dentro de raw (ver ExpandFormats).
func SerialStep(raw string, step int) (string, error) {
	if !serialRe.MatchString(raw) {
		return raw, nil
	}
	toks := splitCommands(raw)
	start := 0 // começo do campo atual (um campo vai até o ^FS)
	for i, t := range toks {
		if commandCode(t) != "FS" && i < len(toks)-1 {
			continue
		}
		if err := serialField(toks[start:i+1], step); err != nil {
			return raw, err
		}
		start = i + 1
	}
	return strings.Join(toks, ""), nil
}

// splitCommands separa raw antes de cada ^. Juntar tudo devolve o original.
func splitCommands(raw string) []string {
	var out []string
	start := 0
	for i := 1; i < len(raw); i++ {
		if raw[i] == '^' {
			out = append(out, raw[start:i])
			start = i
		}
	}
	return append(out, raw[start:])
}

func commandCode(t string) string {
	if len(t) < 3 || t[0] != '^' {
		return ""
	}
	return strings.ToUpper(t[1:3])
}

// serialField troca, no próprio trecho, a numeração de um campo.
func serialField(toks []string, step int) error {
	escape := byte(0) // caractere do ^FH deste campo (0 = sem ^FH)
	fd, sf := -1, -1
	for i, t := range toks {
		switch commandCode(t) {
		case "FH":
			escape = '_'
			if len(t) > 3 && t[3] > ' ' {
				escape = t[3]
			}
		case "FD", "FV":
			fd = i
		case "SF":
			sf = i
		case "SN":
			data, err := serialNumber(strings.TrimRight(t[3:], "\r\n"), escape, step)
			if err != nil {
				return err
			}
			toks[i] = "^FD" + data
		}
	}
	if sf < 0 {
		return nil
	}
	if fd >= 0 {
		mask, inc, _ := strings.Cut(strings.TrimRight(toks[sf][3:], "\r\n"), ",")
		toks[fd] = toks[fd][:3] + serialMask(strings.TrimRight(toks[fd][3:], "\r\n"), mask, inc, escape, step)
	}
	toks[sf] = ""
	return nil
}

// unit é um caractere do dado. ch é o valor quando é ASCII (0 nos outros); text é como ele está
// escrito, porque com ^FH um caractere pode vir como _41.
type unit struct {
	text string
	ch   byte
}

func unitsOf(data string, escape byte) []unit {
	var out []unit
	for i := 0; i < len(data); {
		if escape != 0 && data[i] == escape && i+2 < len(data) {
			if v, err := strconv.ParseUint(data[i+1:i+3], 16, 8); err == nil {
				u := unit{text: data[i : i+3]}
				if v < 0x80 {
					u.ch = byte(v)
				}
				if v&0xC0 == 0x80 && len(out) > 0 { // continuação de um acento em UTF-8
					out[len(out)-1].text += u.text
				} else {
					out = append(out, u)
				}
				i += 3
				continue
			}
		}
		_, w := utf8.DecodeRuneInString(data[i:])
		u := unit{text: data[i : i+w]}
		if w == 1 && data[i] < 0x80 {
			u.ch = data[i]
		}
		out = append(out, u)
		i += w
	}
	return out
}

func joinUnits(us []unit) string {
	var b strings.Builder
	for _, u := range us {
		b.WriteString(u.text)
	}
	return b.String()
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

// maxSerialDigits é quantos números do fim a impressora faz andar no ^SN.
const maxSerialDigits = 12

// serialNumber faz a conta do ^SNv,n,z: soma n, a cada passo, ao último número que aparece em v.
// Com z = Y os zeros à esquerda ficam; sem ele, saem (inclusive na primeira etiqueta).
func serialNumber(params string, escape byte, step int) (string, error) {
	p := append(strings.Split(params, ","), "", "")
	start := p[0]
	if start == "" {
		start = "1"
	}
	inc, err := strconv.ParseInt(strings.TrimSpace(p[1]), 10, 64)
	if err != nil || inc > 999_999_999_999 || inc < -999_999_999_999 {
		inc = 1
	}
	zeros := strings.EqualFold(strings.TrimSpace(p[2]), "Y")

	us := unitsOf(start, escape)
	end := len(us)
	for end > 0 && !isDigit(us[end-1].ch) {
		end--
	}
	begin := end
	for begin > 0 && end-begin < maxSerialDigits && isDigit(us[begin-1].ch) {
		begin--
	}
	if begin == end { // nenhum número para andar
		return start, nil
	}
	digits := make([]byte, 0, end-begin)
	for _, u := range us[begin:end] {
		digits = append(digits, u.ch)
	}
	n, err := strconv.ParseInt(string(digits), 10, 64)
	if err != nil {
		return "", err
	}
	if n += inc * int64(step); n < 0 {
		return "", errors.New("a numeração do arquivo (^SN) desce abaixo de zero: peça menos etiquetas")
	}
	num := strconv.FormatInt(n, 10)
	// Se há mais números antes dos 12 que andam, eles ficam parados e a largura não muda.
	if longer := begin > 0 && isDigit(us[begin-1].ch); longer || zeros {
		num = strings.Repeat("0", max(len(digits)-len(num), 0)) + num
		if longer {
			num = num[len(num)-len(digits):]
		}
	}
	return joinUnits(us[:begin]) + num + joinUnits(us[end:]), nil
}

// serialMask faz a conta do ^SF: a máscara e o incremento se alinham pelo fim do dado, e cada posição
// tem a sua base (D decimal, H hexadecimal, O octal, A letra, N número ou letra, % não muda).
func serialMask(data, mask, inc string, escape byte, step int) string {
	us := unitsOf(data, escape)
	add := make([]int, len(mask)) // quanto somar em cada posição, a partir do fim
	if inc == "" {
		for i := range add { // sem incremento, soma 1 na última posição que muda
			if maskBase(mask[len(mask)-1-i]) > 0 {
				add[i] = 1
				break
			}
		}
	} else {
		for i := range add {
			if i < len(inc) {
				if v, ok := maskValue(mask[len(mask)-1-i], inc[len(inc)-1-i]); ok {
					add[i] = v
				}
			}
		}
	}
	carry := 0
	for i := 0; i < len(mask) && i < len(us); i++ {
		m, u := mask[len(mask)-1-i], &us[len(us)-1-i]
		v, ok := maskValue(m, u.ch)
		if !ok { // % ou caractere que não combina com a máscara: fica, e o "vai um" passa adiante
			continue
		}
		base := maskBase(m)
		sum := v + add[i]*step + carry
		carry = sum / base
		if d := sum % base; d != v {
			u.text = maskChar(m, u.ch, d)
		}
	}
	return joinUnits(us)
}

func maskBase(m byte) int {
	switch m | 0x20 {
	case 'd':
		return 10
	case 'h':
		return 16
	case 'o':
		return 8
	case 'a':
		return 26
	case 'n':
		return 36
	}
	return 0
}

// maskValue é o valor de c na base da máscara (ok=false se c não cabe nela).
func maskValue(m, c byte) (int, bool) {
	base := maskBase(m)
	v := -1
	switch low := c | 0x20; {
	case isDigit(c) && base != 26:
		v = int(c - '0')
	case low >= 'a' && low <= 'z' && base == 26:
		v = int(low - 'a')
	case low >= 'a' && low <= 'z':
		v = int(low-'a') + 10
	}
	return v, v >= 0 && v < base
}

// maskChar escreve o valor v. A letra segue a caixa da que estava ali; no lugar de um número, a da máscara.
func maskChar(m, old byte, v int) string {
	first := 10 // valor da letra A nas bases com números
	if maskBase(m) == 26 {
		first = 0
	}
	if v < first {
		return string(rune('0' + v))
	}
	like := old
	if isDigit(old) {
		like = m
	}
	if like >= 'a' {
		return string(rune('a' + v - first))
	}
	return string(rune('A' + v - first))
}
