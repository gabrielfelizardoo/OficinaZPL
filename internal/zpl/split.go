package zpl

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Linhas com várias etiquetas lado a lado (rolos de 2 colunas) são separadas aqui em
// etiquetas individuais ("unidades"), e unidades são juntadas de novo em linhas para imprimir.

type field struct {
	cmds []string
	x, y int
	// largura conhecida do elemento (^GB ou ^FB), para saber se atravessa a divisa das colunas
	width int
}

type parsed struct {
	setup  []string
	fields []field
}

var (
	coordRe = regexp.MustCompile(`^\^(?i:FO|FT)(-?\d*),?(-?\d*)`)
	gbRe    = regexp.MustCompile(`^\^(?i:GB)(\d+)`)
	fbRe    = regexp.MustCompile(`^\^(?i:FB)(\d+)`)
)

// tokens divide o conteúdo em comandos que começam com ^ (os dados de ^FD não contêm ^).
func tokens(raw string) []string {
	var out []string
	start := -1
	for i, r := range raw {
		if r == '^' {
			if start >= 0 {
				out = append(out, raw[start:i])
			}
			start = i
		}
	}
	if start >= 0 {
		out = append(out, raw[start:])
	}
	return out
}

func code(tok string) string {
	if len(tok) < 3 {
		return strings.ToUpper(tok[1:])
	}
	return strings.ToUpper(tok[1:3])
}

// parse separa comandos gerais (setup) dos elementos posicionados (^FO/^FT ... ^FS).
func parse(raw string) parsed {
	var p parsed
	var cur *field
	for _, t := range tokens(raw) {
		c := code(t)
		switch {
		case c == "XA" || c == "XZ":
			continue
		case c == "FO" || c == "FT":
			if cur != nil {
				p.fields = append(p.fields, *cur)
			}
			f := field{cmds: []string{strings.TrimRight(t, "\r\n")}}
			if m := coordRe.FindStringSubmatch(t); m != nil {
				f.x, _ = strconv.Atoi(m[1])
				f.y, _ = strconv.Atoi(m[2])
			}
			cur = &f
		case cur != nil:
			cur.cmds = append(cur.cmds, strings.TrimRight(t, "\r\n"))
			if m := gbRe.FindStringSubmatch(t); m != nil {
				cur.width, _ = strconv.Atoi(m[1])
			} else if m := fbRe.FindStringSubmatch(t); m != nil {
				cur.width, _ = strconv.Atoi(m[1])
			}
			if c == "FS" {
				p.fields = append(p.fields, *cur)
				cur = nil
			}
		default:
			switch c {
			case "PW", "LL", "LT", "LS", "PQ":
				// tamanho, deslocamento e quantidade são definidos na hora de imprimir
			default:
				p.setup = append(p.setup, strings.TrimSpace(t))
			}
		}
	}
	if cur != nil {
		p.fields = append(p.fields, *cur)
	}
	return p
}

func (f field) shifted(dx int) string {
	cmds := append([]string(nil), f.cmds...)
	if m := coordRe.FindStringSubmatch(cmds[0]); m != nil {
		cmd := strings.ToUpper(cmds[0][1:3])
		rest := cmds[0][len(m[0]):]
		cmds[0] = fmt.Sprintf("^%s%d,%d%s", cmd, f.x+dx, f.y, rest)
	}
	return strings.Join(cmds, "")
}

// ContentKey identifica o conteúdo de uma etiqueta sem considerar a posição dos elementos.
// Duas etiquetas com os mesmos textos e códigos (mesmo que deslocadas) têm a mesma chave.
func ContentKey(raw string) string {
	p := parse(raw)
	var b strings.Builder
	for _, s := range p.setup {
		b.WriteString(s)
	}
	for _, f := range p.fields {
		for i, c := range f.cmds {
			if i == 0 {
				b.WriteString("^F*")
				continue
			}
			b.WriteString(c)
		}
	}
	norm := strings.ToUpper(spaceRe.ReplaceAllString(b.String(), ""))
	sum := sha1.Sum([]byte(norm))
	return hex.EncodeToString(sum[:10])
}

// Columns descreve a divisão de uma linha em colunas, em pontos.
type Columns struct {
	Count    int `json:"count"`
	Boundary int `json:"boundary"` // onde começa a 2ª coluna
	Pitch    int `json:"pitch"`    // quanto a 2ª coluna está deslocada em relação à 1ª
	// Detected indica que as colunas vieram do conteúdo, apesar do tamanho escolhido ser de 1 coluna.
	Detected bool `json:"detected"`
}

// mirroredRows diz se, em todas as linhas com a 2ª coluna preenchida, ela repete o desenho da 1ª
// (mesmos comandos, mesma ordem, mesmo deslocamento horizontal com folga de 2 mm). O texto pode mudar.
func mirroredRows(labels []Label, boundary int) bool {
	const tol = 16 // 2 mm
	found := false
	for _, l := range labels {
		if l.IsSeparator {
			continue
		}
		var left, right []field
		for _, f := range parse(l.Raw).fields {
			if f.x >= boundary {
				right = append(right, f)
			} else {
				left = append(left, f)
			}
		}
		if len(right) == 0 {
			continue
		}
		if len(left) != len(right) {
			return false
		}
		dx0 := right[0].x - left[0].x
		if dx0 < boundary/2 {
			return false
		}
		for i := range left {
			if abs(right[i].y-left[i].y) > tol || abs(right[i].x-left[i].x-dx0) > tol || fieldShape(left[i]) != fieldShape(right[i]) {
				return false
			}
		}
		found = true
	}
	return found
}

// fieldShape resume os comandos de um elemento sem coordenadas nem conteúdo (ex.: "BY BC FD FS").
func fieldShape(f field) string {
	var b strings.Builder
	for _, c := range f.cmds[1:] {
		b.WriteString(code(c))
		b.WriteByte(' ')
	}
	return b.String()
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// GuessColumns olha as etiquetas do arquivo e tenta descobrir se cada linha tem 2 colunas.
// size (opcional) é o tamanho escolhido pelo usuário.
func GuessColumns(labels []Label, size *Size) Columns {
	if size != nil && size.Columns > 1 {
		b := Dots(size.WidthMM / float64(size.Columns))
		return Columns{Count: size.Columns, Boundary: b, Pitch: pitchFor(labels, b, size.PitchDots())}
	}
	if size != nil {
		// Tamanho de 1 coluna escolhido (ex.: "Envio 100 x 150" que ficou de outro serviço), mas o
		// arquivo pode ser de 2 colunas. Só separa se as duas metades tiverem o mesmo desenho
		// deslocado, para nunca cortar uma etiqueta larga de verdade.
		for _, boundary := range []int{340, 400, 320} {
			if mirroredRows(labels, boundary) {
				return Columns{Count: 2, Boundary: boundary, Pitch: pitchFor(labels, boundary, 0), Detected: true}
			}
		}
		return Columns{Count: 1}
	}
	// Sem tamanho escolhido: procura linhas com elementos dos dois lados de uma divisa
	// e com a mesma quantidade de elementos em cada lado.
	for _, boundary := range []int{340, 400, 320} {
		ok, checked := true, 0
		for _, l := range labels {
			if l.IsSeparator {
				continue
			}
			if l.WidthDots > 0 && l.WidthDots < 2*boundary-40 {
				ok = false
				break
			}
			left, right := 0, 0
			for _, f := range parse(l.Raw).fields {
				if f.x >= boundary {
					right++
				} else {
					left++
				}
			}
			checked++
			if right == 0 {
				continue // linha com só a coluna da esquerda preenchida
			}
			if left == 0 || left != right {
				ok = false
				break
			}
		}
		if ok && checked > 0 && anyRight(labels, boundary) {
			return Columns{Count: 2, Boundary: boundary, Pitch: pitchFor(labels, boundary, 0)}
		}
	}
	return Columns{Count: 1}
}

func anyRight(labels []Label, boundary int) bool {
	for _, l := range labels {
		for _, f := range parse(l.Raw).fields {
			if f.x >= boundary {
				return true
			}
		}
	}
	return false
}

// pitchFor mede o deslocamento real entre colunas (menor x da direita - menor x da esquerda).
func pitchFor(labels []Label, boundary, fallback int) int {
	for _, l := range labels {
		minL, minR := -1, -1
		for _, f := range parse(l.Raw).fields {
			if f.x >= boundary {
				if minR < 0 || f.x < minR {
					minR = f.x
				}
			} else if minL < 0 || f.x < minL {
				minL = f.x
			}
		}
		if minL >= 0 && minR >= 0 {
			return minR - minL
		}
	}
	if fallback > 0 {
		return fallback
	}
	return boundary
}

// Unit é uma etiqueta individual tirada de uma linha.
type Unit struct {
	Raw        string
	Key        string
	Column     int
	Splittable bool
}

// Split separa uma linha em unidades. Com 1 coluna, devolve a própria etiqueta.
// Se algum elemento atravessar a divisa das colunas, devolve a linha inteira (Splittable = false).
func Split(raw string, cols Columns) []Unit {
	p := parse(raw)
	if cols.Count < 2 || cols.Boundary <= 0 {
		u := build(p.setup, p.fields, 0)
		return []Unit{{Raw: u, Key: ContentKey(u), Splittable: true}}
	}
	buckets := make([][]field, cols.Count)
	for _, f := range p.fields {
		c := f.x / cols.Boundary
		if c >= cols.Count {
			c = cols.Count - 1
		}
		if c < 0 {
			c = 0
		}
		if f.width > 0 && c < cols.Count-1 && f.x+f.width > (c+1)*cols.Boundary+8 {
			u := build(p.setup, p.fields, 0)
			return []Unit{{Raw: u, Key: ContentKey(u), Splittable: false}}
		}
		buckets[c] = append(buckets[c], f)
	}
	var out []Unit
	for c, fs := range buckets {
		if len(fs) == 0 {
			continue
		}
		u := build(p.setup, fs, -c*cols.Pitch)
		out = append(out, Unit{Raw: u, Key: ContentKey(u), Column: c, Splittable: true})
	}
	return out
}

func build(setup []string, fs []field, dx int) string {
	var b strings.Builder
	b.WriteString("^XA")
	for _, s := range setup {
		b.WriteString(s)
	}
	for _, f := range fs {
		b.WriteString(f.shifted(dx))
	}
	b.WriteString("^XZ")
	return b.String()
}

// ComposeItem é uma etiqueta salva com a quantidade desejada.
type ComposeItem struct {
	Raw      string
	Name     string
	Quantity int
	// Raws, quando preenchido, traz uma etiqueta diferente para cada unidade
	// (etiquetas com variáveis, como número sequencial). Nesse caso Quantity = len(Raws).
	Raws []string
}

// Compose monta as linhas para imprimir, encaixando as unidades nas colunas do rolo.
// Com separador, cada produto começa numa linha nova e ganha uma etiqueta separadora antes.
func Compose(items []ComposeItem, size Size, sep SeparatorMode) []string {
	// Etiqueta de envio 10 x 15 nunca ganha separador (fila, Estação, planilha…).
	if sep == "" || (size.Columns <= 1 && IsShipping(size.WidthMM, size.HeightMM)) {
		sep = SeparatorNone
	}
	cols := size.Columns
	if cols < 1 {
		cols = 1
	}
	pitch := size.PitchDots()
	var rows []string
	var row []parsed
	flush := func() {
		if len(row) == 0 {
			return
		}
		var b strings.Builder
		b.WriteString("^XA")
		seen := map[string]bool{}
		for _, u := range row {
			for _, s := range u.setup {
				if !seen[s] {
					seen[s] = true
					b.WriteString(s)
				}
			}
		}
		for i, u := range row {
			for _, f := range u.fields {
				b.WriteString(f.shifted(i * pitch))
			}
		}
		b.WriteString("^XZ")
		rows = append(rows, b.String())
		row = nil
	}
	first := true
	for _, it := range items {
		if it.Quantity <= 0 && len(it.Raws) == 0 {
			continue
		}
		if len(it.Raws) > 0 {
			it.Quantity = len(it.Raws)
		}
		if sep != SeparatorNone && !first {
			flush()
			rows = append(rows, SeparatorLabel(sep, Label{Title: it.Name}, it.Quantity, &size))
		}
		first = false
		units := it.Raws
		if len(units) == 0 {
			units = make([]string, it.Quantity)
			for q := range units {
				units[q] = it.Raw
			}
		}
		cache := map[string]parsed{}
		for _, raw := range units {
			p, ok := cache[raw]
			if !ok {
				p = parse(raw)
				cache[raw] = p
			}
			row = append(row, p)
			if len(row) == cols {
				flush()
			}
		}
	}
	flush()
	return rows
}

// PitchDots devolve a distância entre o início de uma coluna e o da próxima.
func (s Size) PitchDots() int {
	if s.PitchMM > 0 {
		return Dots(s.PitchMM)
	}
	cols := s.Columns
	if cols < 1 {
		cols = 1
	}
	return Dots(s.WidthMM / float64(cols))
}
