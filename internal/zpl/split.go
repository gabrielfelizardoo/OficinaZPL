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
	// state são os comandos de estado (BY, CF, FW, LR, LH, CI) que valem quando o elemento começa.
	// Eles não ficam no setup: cada elemento leva o seu, para a etiqueta sair igual ao separar.
	state []stateCmd
}

// stateCmd é um comando de estado com o texto completo, ex.: "^CF0,70".
type stateCmd struct {
	code string
	text string
}

// stateDefault é o valor de cada comando de estado quando a etiqueta não define o seu.
var stateDefault = map[string]string{
	"BY": "^BY2,3,10", "CF": "^CFA,9,5", "FW": "^FWN", "LR": "^LRN", "LH": "^LH0,0", "CI": "^CI0",
}

// stateCodes é a ordem padrão desses códigos, para voltar ao padrão quando a etiqueta não define.
var stateCodes = []string{"BY", "CF", "FW", "LR", "LH", "CI"}

// stateNeed diz quantos parâmetros um comando precisa para trocar o anterior por inteiro.
// Com menos (ex.: "^CFA" depois de "^CF0,70") a sequência é guardada, porque o comando
// só muda parte do que estava valendo. BY junta por parâmetro (ver mergeBY).
var stateNeed = map[string]int{"CF": 2, "FW": 1, "LR": 1, "LH": 2, "CI": 1}

func isState(c string) bool {
	_, ok := stateDefault[c]
	return ok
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
	// st é o estado que está valendo no ponto atual do arquivo (inclusive o que vem de dentro
	// dos elementos anteriores). Cada ^FO/^FT leva uma cópia dele.
	var st []stateCmd
	for _, t := range tokens(raw) {
		c := code(t)
		switch {
		case c == "XA" || c == "XZ":
			continue
		case c == "FO" || c == "FT":
			if cur != nil {
				p.fields = append(p.fields, *cur)
			}
			f := field{cmds: []string{strings.TrimRight(t, "\r\n")}, state: st}
			if m := coordRe.FindStringSubmatch(t); m != nil {
				f.x, _ = strconv.Atoi(m[1])
				f.y, _ = strconv.Atoi(m[2])
			}
			cur = &f
		case cur != nil:
			cur.cmds = append(cur.cmds, strings.TrimRight(t, "\r\n"))
			if isState(c) {
				st = stateNext(st, strings.TrimSpace(t))
			}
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
				if isState(c) {
					st = stateNext(st, strings.TrimSpace(t))
				} else {
					p.setup = append(p.setup, strings.TrimSpace(t))
				}
			}
		}
	}
	if cur != nil {
		p.fields = append(p.fields, *cur)
	}
	return p
}

// seqOf devolve os comandos de estado de um código; sem nenhum, vale o padrão.
func seqOf(st []stateCmd, c string) []string {
	var out []string
	for _, s := range st {
		if s.code == c {
			out = append(out, s.text)
		}
	}
	if len(out) == 0 {
		return []string{stateDefault[c]}
	}
	return out
}

// setSeq troca os comandos de um código e mantém a posição em que ele apareceu pela 1ª vez.
// Sempre devolve um slice novo, então quem guardou o estado antigo não muda.
func setSeq(st []stateCmd, c string, seq []string) []stateCmd {
	var out []stateCmd
	placed := false
	for _, s := range st {
		if s.code != c {
			out = append(out, s)
			continue
		}
		if !placed {
			placed = true
			for _, t := range seq {
				out = append(out, stateCmd{c, t})
			}
		}
	}
	if !placed {
		for _, t := range seq {
			out = append(out, stateCmd{c, t})
		}
	}
	return out
}

// stateNext aplica o comando de estado t ao estado atual.
func stateNext(st []stateCmd, t string) []stateCmd {
	c := code(t)
	cur := seqOf(st, c)
	args := ""
	if len(t) > 3 {
		args = t[3:]
	}
	var next []string
	switch {
	case c == "BY":
		next = []string{mergeBY(cur[0], args)}
	case complete(c, args):
		next = []string{t}
	case cur[len(cur)-1] == t:
		next = cur // repetido logo em seguida: nada muda
	default:
		next = append(append([]string(nil), cur...), t)
	}
	return setSeq(st, c, next)
}

// complete diz se o comando traz os parâmetros necessários para valer sozinho.
func complete(c, args string) bool {
	need := stateNeed[c]
	ps := strings.Split(args, ",")
	if len(ps) < need {
		return false
	}
	for _, p := range ps[:need] {
		if strings.TrimSpace(p) == "" {
			return false
		}
	}
	return true
}

// mergeBY junta ^BY por parâmetro: largura, proporção e altura omitidas continuam as de antes.
func mergeBY(old, args string) string {
	o := strings.Split(old[3:], ",")
	n := strings.Split(args, ",")
	m := len(o)
	if len(n) > m {
		m = len(n)
	}
	res := make([]string, m)
	for i := range res {
		switch {
		case i < len(n) && strings.TrimSpace(n[i]) != "":
			res[i] = strings.TrimSpace(n[i])
		case i < len(o):
			res[i] = o[i]
		}
	}
	return "^BY" + strings.Join(res, ",")
}

// stateOrder põe os códigos de estado na ordem em que aparecem no elemento; os demais vêm depois.
func stateOrder(st []stateCmd) []string {
	var codes []string
	seen := map[string]bool{}
	for _, s := range st {
		if !seen[s.code] {
			seen[s.code] = true
			codes = append(codes, s.code)
		}
	}
	for _, c := range stateCodes {
		if !seen[c] {
			codes = append(codes, c)
		}
	}
	return codes
}

// fo devolve o comando ^FO/^FT do elemento com a coordenada X deslocada em dx.
func (f field) fo(dx int) string {
	if m := coordRe.FindStringSubmatch(f.cmds[0]); m != nil {
		cmd := strings.ToUpper(f.cmds[0][1:3])
		rest := f.cmds[0][len(m[0]):]
		return fmt.Sprintf("^%s%d,%d%s", cmd, f.x+dx, f.y, rest)
	}
	return f.cmds[0]
}

// stateWriter escreve os elementos e guarda o estado que está valendo na saída, para escrever
// só o que muda antes de cada um. Cada linha do rolo sai completa: ela também é desenhada
// sozinha (prévia, TSPL, EPL, PDF), então não pode depender do que a linha anterior deixou.
type stateWriter struct {
	out   []stateCmd      // estado valendo nesta linha
	wrote map[string]bool // códigos já escritos nesta linha (só deles se sabe o valor)
	// left são os códigos que linhas anteriores mudaram: na impressora eles continuam valendo,
	// então quem não define o seu volta ao padrão.
	left map[string]bool
	// key liga a escrita para a chave de conteúdo (ver ContentKey).
	key bool
}

func newStateWriter() *stateWriter {
	return &stateWriter{wrote: map[string]bool{}, left: map[string]bool{}}
}

// newRow começa outra linha do rolo.
func (w *stateWriter) newRow() {
	for c := range w.wrote {
		w.left[c] = true
	}
	w.out, w.wrote = nil, map[string]bool{}
}

func (w *stateWriter) put(b *strings.Builder, s string) {
	if w.key {
		s = keyCmd(s)
	}
	b.WriteString(s)
}

// writeField escreve o estado que falta e depois o elemento, deslocado em dx pontos.
func (w *stateWriter) writeField(b *strings.Builder, f field, dx int) {
	// Na chave, um código que o próprio elemento define não repete o estado que veio antes:
	// a 2ª coluna de um desenho tem o mesmo texto da 1ª mesmo que a 1ª tenha deixado outro valor.
	own := map[string]bool{}
	if w.key {
		for _, c := range f.cmds[1:] {
			if isState(code(c)) {
				own[code(c)] = true
			}
		}
	}
	explicit := map[string]bool{}
	for _, s := range f.state {
		explicit[s.code] = true
	}
	for _, c := range stateOrder(f.state) {
		// O que a etiqueta define é sempre escrito, mesmo igual ao padrão: a impressora pode ter
		// ficado com outro valor do trabalho anterior.
		if !explicit[c] && !w.wrote[c] && !w.left[c] {
			continue
		}
		want := seqOf(f.state, c)
		var have []string
		if w.wrote[c] {
			have = seqOf(w.out, c)
		}
		if !equalSeq(want, have) && !(w.key && own[c]) {
			add := want
			if len(have) > 0 && hasPrefix(want, have) {
				add = want[len(have):] // só o que foi acrescentado depois
			}
			for _, t := range add {
				w.put(b, t)
			}
		}
		w.out = setSeq(w.out, c, want)
		w.wrote[c] = true
	}
	if w.key {
		w.put(b, "^F*")
	} else {
		w.put(b, f.fo(dx))
	}
	for _, c := range f.cmds[1:] {
		w.put(b, c)
		if k := code(c); isState(k) {
			w.out = stateNext(w.out, strings.TrimSpace(c))
			w.wrote[k] = true
		}
	}
}

func equalSeq(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func hasPrefix(a, p []string) bool {
	if len(p) > len(a) {
		return false
	}
	return equalSeq(a[:len(p)], p)
}

// keyCmd normaliza um comando para a chave: dados (^FD, ^FV, ^SN) entram exatos, o resto
// sem espaços e em maiúsculas.
func keyCmd(s string) string {
	switch code(s) {
	case "FD", "FV", "SN":
		return s
	}
	return strings.ToUpper(spaceRe.ReplaceAllString(s, ""))
}

// ContentKey identifica o conteúdo de uma etiqueta sem considerar a posição dos elementos.
// Duas etiquetas com os mesmos textos e códigos (mesmo que deslocadas) têm a mesma chave.
// Os dados de ^FD, ^FV e ^SN entram exatos: "AB 1" e "A B1" são etiquetas diferentes.
func ContentKey(raw string) string {
	p := parse(raw)
	var b strings.Builder
	w := newStateWriter()
	w.key = true
	for _, s := range p.setup {
		w.put(&b, s)
	}
	for _, f := range p.fields {
		w.writeField(&b, f, 0)
	}
	sum := sha1.Sum([]byte(b.String()))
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
			if mirroredRows(labels, boundary) && twoLabels(labels, boundary) {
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
		if ok && checked > 0 && anyRight(labels, boundary) && twoLabels(labels, boundary) {
			return Columns{Count: 2, Boundary: boundary, Pitch: pitchFor(labels, boundary, 0)}
		}
	}
	return Columns{Count: 1}
}

// twoLabels diz se alguma linha mostra, dos dois lados da divisa, a mesma etiqueta: um mesmo
// texto (^FD) ou código de barras/QR de cada lado. Sem isso, uma etiqueta larga com textos
// diferentes não é cortada ao meio.
func twoLabels(labels []Label, boundary int) bool {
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
		if len(left) == 0 || len(right) == 0 {
			continue
		}
		texts := map[string]bool{}
		leftBC, rightBC := false, false
		for _, f := range left {
			for _, c := range f.cmds {
				if t, ok := fdText(c); ok {
					texts[t] = true
				} else if isBarcode(c) {
					leftBC = true
				}
			}
		}
		for _, f := range right {
			for _, c := range f.cmds {
				if t, ok := fdText(c); ok && texts[t] {
					return true
				} else if isBarcode(c) {
					rightBC = true
				}
			}
		}
		if leftBC && rightBC {
			return true
		}
	}
	return false
}

// fdText devolve o texto de um ^FD.
func fdText(c string) (string, bool) {
	if len(c) >= 3 && code(c) == "FD" {
		return c[3:], true
	}
	return "", false
}

// isBarcode diz se o comando desenha um código de barras ou QR (não é ^BY, que só ajusta).
func isBarcode(c string) bool {
	k := code(c)
	return len(c) >= 2 && c[0] == '^' && strings.HasPrefix(k, "B") && k != "BY"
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
	w := newStateWriter()
	for _, f := range fs {
		w.writeField(&b, f, dx)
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
	// Cada unidade começa do padrão: o que outra deixou (ex.: ^FWR) é desfeito antes dela.
	w := newStateWriter()
	flush := func() {
		if len(row) == 0 {
			return
		}
		w.newRow()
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
				w.writeField(&b, f, i*pitch)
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
			if sep == SeparatorText {
				w.left["CI"] = true // a etiqueta separadora usa ^CI28
			}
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
