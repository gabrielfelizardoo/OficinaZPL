package render

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/gabrielfelizardoo/oficinazpl/internal/graphic"
)

// O zebrash ignora alguns códigos de barras e comandos. Aqui eles são trocados antes do desenho:
//   - ^BU (UPC-A) vira ^BE (EAN-13 com 0 na frente), que o zebrash desenha;
//   - ^SN (número de série) vira ^FD com o primeiro valor;
//   - ^B8 (EAN-8) e ^B9 (UPC-E) são gerados aqui como imagem (^GFA) na posição que o zebrash usaria.
//
// O que não tem troca continua sem desenho e aparece em Unsupported.

// symState guarda o que vale para os próximos comandos: ^BY (módulo e altura) e ^FW (orientação).
type symState struct {
	module int
	height int
	ratio  float64 // proporção largo/estreito (^BY, 2 a 3; padrão 3)
	orient byte
}

func newSymState() symState { return symState{module: 2, height: 10, ratio: 3, orient: 'N'} }

// observe atualiza o estado com um comando (os de ^BY e ^FW).
func (s *symState) observe(t string) {
	p := strings.Split(paramsOf(t), ",")
	switch tokCode(t) {
	case "^BY":
		if v, err := strconv.Atoi(strings.TrimSpace(p[0])); err == nil && v > 0 {
			s.module = v
		}
		if len(p) > 1 {
			if v, err := strconv.ParseFloat(strings.TrimSpace(p[1]), 64); err == nil && v >= 2 && v <= 3 {
				s.ratio = v
			}
		}
		if len(p) > 2 {
			if v, err := strconv.Atoi(strings.TrimSpace(p[2])); err == nil && v > 0 {
				s.height = v
			}
		}
	case "^FW":
		if o := p[0]; o != "" && strings.ContainsRune("NRIB", rune(o[0])) {
			s.orient = o[0]
		}
	}
}

// symElement é um campo: os comandos entre ^FO/^FT e ^FS.
type symElement struct {
	toks  []string
	start string    // o comando de posição inteiro (^FO ou ^FT, com x,y)
	snap  *symState // estado no momento do código de barras (^BY e ^FW antes dele)
}

// maxSymbols limita quantos códigos são gerados aqui por etiqueta (cada um vira uma imagem).
const maxSymbols = 60

// expandSymbols troca os códigos que o zebrash não conhece (ver o comentário do arquivo).
// Dados inválidos para um código viram erro, para o usuário saber em vez de ver a etiqueta sem o código.
func expandSymbols(raw string) (string, error) {
	st := newSymState()
	var out []string
	var el *symElement
	symbols := 0
	for _, t := range splitTokens(raw) {
		if tokCode(t) == "^SN" {
			t = "^FD" + strings.SplitN(paramsOf(t), ",", 2)[0]
		}
		st.observe(t)
		c := tokCode(t)
		if c == "^FO" || c == "^FT" {
			if el != nil { // campo sem ^FS: passa como está
				out = append(out, el.toks...)
			}
			el = &symElement{start: t}
		}
		if el == nil {
			out = append(out, t)
			continue
		}
		if el.snap == nil && isSymbolCode(c) {
			if symbols++; symbols > maxSymbols {
				return raw, errors.New("há códigos de barras demais numa etiqueta só")
			}
			s := st
			el.snap = &s
		}
		el.toks = append(el.toks, t)
		if c == "^FS" {
			r, err := el.expand(st)
			if err != nil {
				return raw, err
			}
			out = append(out, r...)
			el = nil
		}
	}
	if el != nil {
		out = append(out, el.toks...)
	}
	return strings.Join(out, ""), nil
}

func isSymbolCode(c string) bool {
	return c == "^BU" || c == "^B8" || c == "^B9" || c == "^BA" || c == "^BK"
}

// expand devolve os comandos do campo já trocados. st é o estado do fim do campo (usado se não houver snap).
func (e *symElement) expand(st symState) ([]string, error) {
	bi := -1
	for i, t := range e.toks {
		if isSymbolCode(tokCode(t)) {
			bi = i
			break
		}
	}
	if bi < 0 {
		return e.toks, nil
	}
	s := st
	if e.snap != nil {
		s = *e.snap
	}
	data := fieldData(e.toks)
	if tokCode(e.toks[bi]) == "^BU" {
		return upcABE(e.toks, bi, data)
	}
	return e.drawBars(bi, data, s)
}

// upcABE troca ^BU por ^BE: UPC-A vira EAN-13 com 0 na frente (11 números; o 12º, se vier, é ignorado).
func upcABE(toks []string, bi int, data string) ([]string, error) {
	digits, err := digitsOf(data)
	if err != nil {
		return nil, err
	}
	if len(digits) == 0 || len(digits) > 12 {
		return nil, errors.New("o código UPC-A aceita de 1 a 12 números")
	}
	if len(digits) == 12 {
		digits = digits[:11]
	}
	digits = strings.Repeat("0", 11-len(digits)) + digits
	out := append([]string(nil), toks...)
	out[bi] = "^BE" + paramsOf(toks[bi])
	for i, t := range out {
		if tokCode(t) == "^FD" {
			out[i] = "^FD0" + digits
		}
	}
	return out, nil
}

// drawBars gera o EAN-8 (^B8) ou o UPC-E (^B9) como imagem e posiciona como o zebrash posiciona o ^BC.
func (e *symElement) drawBars(bi int, data string, st symState) ([]string, error) {
	bt := e.toks[bi]
	p := strings.Split(paramsOf(bt), ",")
	o := st.orient
	if p[0] != "" && strings.ContainsRune("NRIB", rune(p[0][0])) {
		o = p[0][0]
	}
	h := st.height
	if len(p) > 1 {
		if v, err := strconv.Atoi(strings.TrimSpace(p[1])); err == nil && v > 0 {
			h = v
		}
	}
	// Os parâmetros de f (texto embaixo) e g (texto em cima) têm posição diferente no ^BK (que tem
	// um parâmetro a mais, e). Os códigos com texto embaixo por padrão: f=Y, g=N.
	off := 0
	if tokCode(bt) == "^BK" {
		off = 1
		h = st.height
		if len(p) > 2 {
			if v, err := strconv.Atoi(strings.TrimSpace(p[2])); err == nil && v > 0 {
				h = v
			}
		}
	}
	showBelow, showAbove := true, false
	if len(p) > 2+off && p[2+off] != "" {
		showBelow = p[2+off][0] == 'Y'
	}
	if len(p) > 3+off && p[3+off] != "" {
		showAbove = p[3+off][0] == 'Y'
	}

	// Os limites da impressora (módulo até 10) e do desenho: um ^BY ou uma altura absurdos não
	// podem ocupar a memória toda.
	mod := min(st.module, 10)
	h = min(h, MaxCanvasSide)
	bars, text, err := symbolBars(bt, p, data, mod, st.ratio, h)
	if err != nil {
		return nil, err
	}
	rot := rotateMono(bars, o)
	x, y := symPos(e.start, o, bars.W, bars.H)

	var out []string
	for i, t := range e.toks {
		if i == 0 || i == bi || tokCode(t) == "^FD" || tokCode(t) == "^FH" || tokCode(t) == "^FS" {
			continue
		}
		out = append(out, t)
	}
	out = append(out, fmt.Sprintf("^FO%d,%d", x, y), graphic.GFA(rot), "^FS")

	// Texto: com ^A0 na orientação do código; gira com ele. Embaixo (N) vira esquerda (R), em cima (I), direita (B).
	fSide := map[byte]string{'N': "bottom", 'R': "left", 'I': "top", 'B': "right"}[o]
	gSide := map[string]string{"bottom": "top", "top": "bottom", "left": "right", "right": "left"}[fSide]
	th, gap := 10*mod, 2*mod
	for _, s := range []struct {
		on   bool
		side string
	}{{showBelow, fSide}, {showAbove, gSide}} {
		if !s.on {
			continue
		}
		tx, ty := textAt(s.side, x, y, rot.W, rot.H, gap, th)
		out = append(out, fmt.Sprintf("^FO%d,%d^A0%c,%d,%d^FB%d,1,0,C,0^FD%s^FS", tx, ty, o, th, th, bars.W, text))
	}
	return out, nil
}

// symbolBars desenha o código pelo tipo: EAN-8, UPC-E, Code 93 e Codabar. p são os parâmetros do
// comando; mod, ratio e h já têm os limites. Devolve as barras e o texto que vai embaixo.
func symbolBars(bt string, p []string, data string, mod int, ratio float64, h int) (graphic.Mono, string, error) {
	switch tokCode(bt) {
	case "^BK":
		k, l := paramAt(p, 5, "A"), paramAt(p, 6, "A")
		widths, text, err := codabarElems(data, k, l, mod, ratio)
		if err != nil {
			return graphic.Mono{}, "", err
		}
		return barsPx(widths, h), text, nil
	case "^BA":
		bits, text, err := code93Bits(data, paramAt(p, 4, "N") == "Y")
		if err != nil {
			return graphic.Mono{}, "", err
		}
		return barsMono(bits, mod, h), text, nil
	}
	var bits, text string
	var err error
	if tokCode(bt) == "^B8" {
		bits, text, err = ean8Bits(data)
	} else {
		bits, text, err = upcEBits(data)
	}
	if err != nil {
		return graphic.Mono{}, "", err
	}
	return barsMono(bits, mod, h), text, nil
}

// paramAt devolve o parâmetro i (em letras maiúsculas) ou def, se ele não veio.
func paramAt(p []string, i int, def string) string {
	if i < len(p) && p[i] != "" {
		return strings.ToUpper(p[i][:1])
	}
	return def
}

// symPos devolve o canto de cima-esquerda do código, como o zebrash faz para ^FO e ^FT.
// w e h são o tamanho do código na orientação N (sem girar).
func symPos(start string, o byte, w, h int) (int, int) {
	x, y := posOf(start)
	if tokCode(start) == "^FT" {
		switch o {
		case 'N':
			y -= h
		case 'I':
			x -= w
		case 'B':
			x, y = x-h, y-w
		}
	}
	return max(x, 0), max(y, 0)
}

// textAt devolve o canto de cima-esquerda da caixa do texto, do lado indicado.
func textAt(side string, x, y, rw, rh, gap, th int) (int, int) {
	var tx, ty int
	switch side {
	case "top":
		tx, ty = x, y-gap-th
	case "bottom":
		tx, ty = x, y+rh+gap
	case "left":
		tx, ty = x-gap-th, y
	case "right":
		tx, ty = x+rw+gap, y
	}
	return max(tx, 0), max(ty, 0)
}

// Padrões do EAN (L = ímpar, R = par à direita; G = R invertido, usado no UPC-E).
var (
	eanL = [10]string{"0001101", "0011001", "0010011", "0111101", "0100011", "0110001", "0101111", "0111011", "0110111", "0001011"}
	eanR = [10]string{"1110010", "1100110", "1101100", "1000010", "1011100", "1001110", "1010000", "1000100", "1001000", "1110100"}
	// Paridade do UPC-E pelo dígito verificador (E = par/G, O = ímpar/L), para o sistema numérico 0.
	upceParity = [10]string{"EEEOOO", "EEOEOO", "EEOOEO", "EEOOOE", "EOEEOO", "EOOEEO", "EOOOEE", "EOEOEO", "EOEOOE", "EOOEOE"}
)

func reverse(s string) string {
	b := []byte(s)
	for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {
		b[i], b[j] = b[j], b[i]
	}
	return string(b)
}

// ean8Bits devolve os módulos do EAN-8 (67 módulos) e os 8 números do texto.
// Segue a impressora: ela usa os 7 primeiros números, completa com zeros à esquerda se vierem
// menos e calcula o verificador.
func ean8Bits(data string) (string, string, error) {
	digits, err := digitsOf(data)
	if err != nil {
		return "", "", err
	}
	if digits == "" {
		return "", "", errors.New("o código EAN-8 está vazio")
	}
	if len(digits) < 7 {
		digits = strings.Repeat("0", 7-len(digits)) + digits
	}
	d := digits[:7]
	check := checkDigit(d)
	full := d + strconv.Itoa(check)
	var b strings.Builder
	b.WriteString("101")
	for i := 0; i < 4; i++ {
		b.WriteString(eanL[full[i]-'0'])
	}
	b.WriteString("01010")
	for i := 4; i < 8; i++ {
		b.WriteString(eanR[full[i]-'0'])
	}
	b.WriteString("101")
	return b.String(), full, nil
}

// checkDigit calcula o verificador do EAN/UPC: pesos 3 e 1 a partir da esquerda (a conta com 1-based ímpar tem peso 3).
// Para o EAN-8 (7 números) e para o UPC-A (11 números) a conta é a mesma.
func checkDigit(d string) int {
	sum := 0
	for i := 0; i < len(d); i++ {
		w := 1
		if (len(d)-i)%2 == 1 {
			w = 3
		}
		sum += int(d[i]-'0') * w
	}
	return (10 - sum%10) % 10
}

// upcEBits devolve os módulos do UPC-E (51 módulos) e o texto (sistema, 6 números e verificador).
// Aceita 6 números (sem sistema), 7 (sistema + 6), 10 (UPC-A sem sistema e verificador) ou 11 (UPC-A sem verificador).
func upcEBits(data string) (string, string, error) {
	digits, err := digitsOf(data)
	if err != nil {
		return "", "", err
	}
	var ns, body string
	var a string // UPC-A de 11 números (sem o verificador)
	switch len(digits) {
	case 6:
		ns, body = "0", digits
		a = expandUPCE(body, 0)
	case 7:
		ns, body = digits[:1], digits[1:]
		if ns != "0" && ns != "1" {
			return "", "", errors.New("o sistema do UPC-E (primeiro número) é 0 ou 1")
		}
		a = expandUPCE(body, int(ns[0]-'0'))
	case 10, 11:
		u := digits
		ns = "0"
		if len(digits) == 11 {
			ns, u = digits[:1], digits[1:]
			if ns != "0" && ns != "1" {
				return "", "", errors.New("o sistema do UPC-E (primeiro número) é 0 ou 1")
			}
		}
		body, err = compressUPCE(u)
		if err != nil {
			return "", "", err
		}
		a = expandUPCE(body, int(ns[0]-'0'))
	default:
		return "", "", errors.New("o código UPC-E aceita 6, 7, 10 ou 11 números")
	}
	check := checkDigit(a)
	parity := upceParity[check]
	if ns == "1" { // sistema 1 inverte a paridade
		parity = strings.NewReplacer("E", "O", "O", "E").Replace(parity)
	}
	var b strings.Builder
	b.WriteString("101")
	for i := 0; i < 6; i++ {
		d := body[i] - '0'
		if parity[i] == 'E' {
			b.WriteString(reverse(eanR[d]))
		} else {
			b.WriteString(eanL[d])
		}
	}
	b.WriteString("010101")
	return b.String(), ns + body + strconv.Itoa(check), nil
}

// expandUPCE converte os 6 números do UPC-E no UPC-A de 11 números (sem verificador).
func expandUPCE(b string, ns int) string {
	x := b
	var m, it string
	switch x[5] {
	case '0', '1', '2':
		m = x[0:2] + x[5:6] + "00"
		it = "00" + x[2:5]
	case '3':
		m = x[0:3] + "00"
		it = "000" + x[3:5]
	case '4':
		m = x[0:4] + "0"
		it = "0000" + x[4:5]
	default:
		m = x[0:5]
		it = "0000" + x[5:6]
	}
	return strconv.Itoa(ns) + m + it
}

// compressUPCE converte 10 números (fabricante e produto do UPC-A) nos 6 do UPC-E, se der.
func compressUPCE(u string) (string, error) {
	m, it := u[:5], u[5:]
	switch {
	case it[0:2] == "00" && m[3] == '0' && m[4] == '0' && m[2] <= '2':
		return m[0:2] + it[2:5] + m[2:3], nil
	case it[0:3] == "000" && m[3] == '0' && m[4] == '0':
		return m[0:3] + it[3:5] + "3", nil
	case it[0:4] == "0000" && m[4] == '0':
		return m[0:4] + it[4:5] + "4", nil
	case it[0:4] == "0000" && it[4] >= '5':
		return m + it[4:5], nil
	}
	return "", errors.New("esse número não vira UPC-E")
}

// barsMono desenha a sequência de módulos (1 = barra) com módulo de mod pontos e altura h.
func barsMono(bits string, mod, h int) graphic.Mono {
	m := graphic.NewMono(len(bits)*mod, h)
	for i, c := range bits {
		if c != '1' {
			continue
		}
		for dx := 0; dx < mod; dx++ {
			for y := 0; y < h; y++ {
				m.Set(i*mod+dx, y, true)
			}
		}
	}
	return m
}

// rotateMono gira o código como o ^FW/orientação pede: R 90° no sentido horário, I 180°, B 270°.
func rotateMono(m graphic.Mono, o byte) graphic.Mono {
	w, h := m.W, m.H
	switch o {
	case 'R':
		out := graphic.NewMono(h, w)
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				out.Set(h-1-y, x, m.At(x, y))
			}
		}
		return out
	case 'I':
		out := graphic.NewMono(w, h)
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				out.Set(w-1-x, h-1-y, m.At(x, y))
			}
		}
		return out
	case 'B':
		out := graphic.NewMono(h, w)
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				out.Set(y, w-1-x, m.At(x, y))
			}
		}
		return out
	}
	return m
}

// digitsOf confere que o dado é só números.
func digitsOf(data string) (string, error) {
	data = strings.TrimSpace(data)
	for i := 0; i < len(data); i++ {
		if data[i] < '0' || data[i] > '9' {
			return "", errors.New("o código de barras aceita só números")
		}
	}
	return data, nil
}

var hexEscRe = regexp.MustCompile(`_([0-9A-Fa-f]{2})`)

// fieldData devolve o último ^FD do campo, já decodificando ^FH (_XX).
func fieldData(toks []string) string {
	data, fh := "", false
	for _, t := range toks {
		switch tokCode(t) {
		case "^FD":
			data = strings.TrimRight(t[3:], "\r\n")
		case "^FH":
			fh = true
		}
	}
	if fh {
		data = hexEscRe.ReplaceAllStringFunc(data, func(h string) string {
			v, _ := strconv.ParseUint(h[1:], 16, 8)
			return string([]byte{byte(v)})
		})
	}
	return data
}

// posOf lê x,y de um ^FO ou ^FT.
func posOf(t string) (int, int) {
	p := strings.Split(paramsOf(t), ",")
	x, _ := strconv.Atoi(strings.TrimSpace(p[0]))
	y := 0
	if len(p) > 1 {
		y, _ = strconv.Atoi(strings.TrimSpace(p[1]))
	}
	return x, y
}

// splitTokens separa o ZPL em comandos; cada um começa com ^ ou ~ (como o zebrash). Juntar tudo devolve o original.
func splitTokens(raw string) []string {
	var out []string
	start := 0
	for i := 1; i < len(raw); i++ {
		if raw[i] == '^' || raw[i] == '~' {
			out = append(out, raw[start:i])
			start = i
		}
	}
	if start < len(raw) {
		out = append(out, raw[start:])
	}
	return out
}

// tokCode devolve o nome do comando (ex.: ^FO), ou "" se o trecho não é um comando.
func tokCode(t string) string {
	if len(t) < 3 || (t[0] != '^' && t[0] != '~') {
		return ""
	}
	return strings.ToUpper(t[:3])
}

// paramsOf devolve o texto depois do nome do comando, sem a quebra de linha do fim.
func paramsOf(t string) string {
	if len(t) < 3 {
		return ""
	}
	return strings.TrimRight(t[3:], "\r\n")
}

// unsupportedNames lista o que o zebrash não desenha e a troca não cobre, com nome para ler.
var unsupportedNames = []struct{ prefix, name string }{
	{"^BR", "GS1 DataBar"},
	{"^BZ", "código postal"},
	{"^BP", "Plessey"},
	{"^BI", "2 de 5 industrial"},
	{"^BJ", "2 de 5 padrão"},
	{"^BL", "LOGMARS"},
	{"^BM", "MSI"},
	{"^BF", "MicroPDF417"},
	{"^BT", "TLC39"},
	{"^BB", "CODABLOCK"},
	{"^BS", "extensão UPC/EAN"},
	{"^GE", "elipse"},
	{"^IM", "imagem gravada na impressora"},
	{"^IL", "imagem gravada na impressora"},
	{"^PMY", "impressão espelhada"},
	{"^B0", "Australian Post"},
	{"^B1", "Code 11"},
	{"^B4", "Code 49"},
	{"^B5", "Planet"},
}

// Unsupported devolve, em ordem de aparição e sem repetir, os nomes do que continua sem desenho.
// Recebe o ZPL já trocado por expandSymbols.
func Unsupported(raw string) []string {
	seen := map[string]bool{}
	var out []string
	for _, t := range splitTokens(raw) {
		for _, u := range unsupportedNames {
			if len(t) >= len(u.prefix) && strings.EqualFold(t[:len(u.prefix)], u.prefix) && !seen[u.name] {
				seen[u.name] = true
				out = append(out, u.name)
			}
		}
	}
	return out
}
