// Package zpl separa um arquivo ZPL em etiquetas, identifica grupos e separadores
// e monta o conteúdo final que vai para a impressora.
package zpl

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// DotsPerMM padrão das impressoras de 203 dpi.
const DotsPerMM = 8.0

// Size é o tamanho de uma etiqueta em milímetros. Columns > 1 indica rolo com colunas lado a lado.
type Size struct {
	WidthMM  float64 `json:"widthMM"`
	HeightMM float64 `json:"heightMM"`
	Columns  int     `json:"columns"`
	// PitchMM é a distância entre o começo de uma coluna e o da próxima (0 = largura ÷ colunas).
	PitchMM float64 `json:"pitchMM"`
}

// Label é uma etiqueta (um bloco ^XA ... ^XZ que imprime algo).
type Label struct {
	Index       int    `json:"index"`
	Raw         string `json:"-"`
	Fingerprint string `json:"-"`
	Group       int    `json:"group"`
	IsSeparator bool   `json:"isSeparator"`
	SKU         string `json:"sku"`
	Title       string `json:"title"`
	WidthDots   int    `json:"widthDots"`
	HeightDots  int    `json:"heightDots"`
	// Before é o que vem antes desta etiqueta e não imprime: texto solto e blocos sem impressão
	// (gráficos ~DG, modelos ^DF, configuração). Vai para a impressora junto com ela.
	Before string `json:"-"`
	// After é o que sobra no fim do arquivo (só na última etiqueta).
	After string `json:"-"`
	// Context é o mínimo para desenhar só esta etiqueta: os gráficos e modelos que ela usa.
	Context string `json:"-"`
}

// Document é um arquivo ZPL já separado em etiquetas.
type Document struct {
	Labels []Label
	// Unterminated diz que o texto tem um ^XA sem ^XZ no fim e nenhuma etiqueta foi achada.
	Unterminated bool
}

var (
	blockRe  = regexp.MustCompile(`(?is)\^XA.*?\^XZ`)
	startRe  = regexp.MustCompile(`(?i)\^XA`)
	closeRe  = regexp.MustCompile(`(?i)\^XZ`)
	fdRe     = regexp.MustCompile(`(?is)\^FD(.*?)(\^FS|\^XZ)`)
	fhRe     = regexp.MustCompile(`(?i)\^FH`)
	endRe    = regexp.MustCompile(`(?i)\^FS`)
	pwRe     = regexp.MustCompile(`(?i)\^PW(\d+)`)
	llRe     = regexp.MustCompile(`(?i)\^LL(\d+)`)
	skuRe    = regexp.MustCompile(`(?i)\bSKU\s*:?\s*([^\s]+)`)
	visualRe = regexp.MustCompile(`(?i)\^(GF|XG|B[0-9A-Z])`)
	spaceRe  = regexp.MustCompile(`\s+`)
	// printRe: comandos que desenham algo. ^BY (largura da barra) não conta, por isso fica de fora.
	printRe = regexp.MustCompile(`(?i)\^(FO|FT|FD|FV|SN|GB|GC|GD|GE|GS|GF|XG|IM|IL|XF)|\^B[0-9A-XZ]`)
	dfRe    = regexp.MustCompile(`(?i)\^DF`)
	// dgRe: um gráfico ~DG. Os dados vão até o próximo ^ ou ~ e podem ter quebras de linha.
	dgRe     = regexp.MustCompile(`(?i)~DG([^,^~\r\n]*),[^^~]*`)
	dfNameRe = regexp.MustCompile(`(?i)\^DF([^,^~\r\n]+)`)
	// xgRe e xfRe: gráficos (^XG, ^IM) e modelos (^XF) citados por um bloco.
	xgRe = regexp.MustCompile(`(?i)\^(?:XG|IM)([^,^~\r\n]+)`)
	xfRe = regexp.MustCompile(`(?i)\^XF([^,^~\r\n]+)`)
)

// maxModelDepth limita modelo dentro de modelo (^XF dentro de ^DF).
const maxModelDepth = 8

// printable diz se o bloco imprime algo. Bloco com ^DF só grava um modelo, e um ^ID sozinho só apaga gráfico.
func printable(raw string) bool {
	return printRe.MatchString(raw) && !dfRe.MatchString(raw)
}

// def é uma definição (gráfico ~DG ou modelo ^DF) com a posição dela no arquivo.
type def struct {
	pos  int
	text string
}

// defs guarda, até um ponto do arquivo, a última definição de cada nome e o texto solto visto.
type defs struct {
	dg    map[string]def
	df    map[string]def
	loose []def
	// joined guarda os contextos já montados: mil etiquetas com os mesmos gráficos usam o mesmo texto.
	joined map[string]string
}

// looseRe: do texto solto, só fontes carregadas e nomes de fonte mudam o desenho.
var looseRe = regexp.MustCompile(`(?i)~DU|~DY|\^CW`)

// defKey põe o nome no formato de comparação: sem maiúsculas, com R: e a extensão padrão.
func defKey(name, ext string) string {
	n := strings.ToUpper(strings.TrimSpace(name))
	if !strings.Contains(n, ":") {
		n = "R:" + n
	}
	if !strings.Contains(n, ".") {
		n += ext
	}
	return n
}

// absorbLoose guarda os gráficos do trecho solto e o resto do texto; devolve o trecho limpo.
func (s *defs) absorbLoose(seg string, pos int) string {
	var rest strings.Builder
	cut := 0
	for _, m := range dgRe.FindAllStringSubmatchIndex(seg, -1) {
		s.dg[defKey(seg[m[2]:m[3]], ".GRF")] = def{pos: pos + m[0], text: seg[m[0]:m[1]]}
		rest.WriteString(seg[cut:m[0]])
		cut = m[1]
	}
	rest.WriteString(seg[cut:])
	if r := strings.TrimSpace(rest.String()); looseRe.MatchString(r) {
		s.loose = append(s.loose, def{pos: pos, text: r})
	}
	return strings.TrimSpace(seg)
}

// absorbBlock guarda os gráficos e modelos que um bloco define.
func (s *defs) absorbBlock(raw string, pos int) {
	for _, m := range dgRe.FindAllStringSubmatchIndex(raw, -1) {
		s.dg[defKey(raw[m[2]:m[3]], ".GRF")] = def{pos: pos + m[0], text: raw[m[0]:m[1]]}
	}
	for _, m := range dfNameRe.FindAllStringSubmatch(raw, -1) {
		s.df[defKey(m[1], ".ZPL")] = def{pos: pos, text: raw}
	}
}

// context junta, na ordem do arquivo, o que um bloco precisa para ser desenhado sozinho:
// o último gráfico de cada nome citado, o último modelo citado (e os gráficos dele) e o texto solto visto até ali.
func (s *defs) context(raw string) string {
	var parts []def
	seenG, seenF := map[string]bool{}, map[string]bool{}
	var visit func(src string, depth int)
	visit = func(src string, depth int) {
		for _, m := range xgRe.FindAllStringSubmatch(src, -1) {
			k := defKey(m[1], ".GRF")
			if d, ok := s.dg[k]; ok && !seenG[k] {
				seenG[k] = true
				parts = append(parts, d)
			}
		}
		for _, m := range xfRe.FindAllStringSubmatch(src, -1) {
			k := defKey(m[1], ".ZPL")
			if d, ok := s.df[k]; ok && !seenF[k] && depth < maxModelDepth {
				seenF[k] = true
				parts = append(parts, d)
				visit(d.text, depth+1)
			}
		}
	}
	visit(raw, 0)
	parts = append(parts, s.loose...)
	sort.SliceStable(parts, func(i, j int) bool { return parts[i].pos < parts[j].pos })
	texts := make([]string, len(parts))
	key := ""
	for i, p := range parts {
		texts[i] = p.text
		key += strconv.Itoa(p.pos) + " "
	}
	if t, ok := s.joined[key]; ok {
		return t
	}
	s.joined[key] = strings.Join(texts, "\n")
	return s.joined[key]
}

// JoinText junta trechos não vazios, uma linha por trecho (texto de Before/After).
func JoinText(parts ...string) string {
	var keep []string
	for _, p := range parts {
		if p != "" {
			keep = append(keep, p)
		}
	}
	return strings.Join(keep, "\n")
}

// Parse separa o texto em etiquetas e calcula grupos (etiquetas iguais em sequência).
// O que não imprime (texto solto, ~DG, modelos ^DF, blocos de configuração) vai para Before
// da próxima etiqueta, e o que sobra no fim vai para After da última.
func Parse(text string) *Document {
	doc := &Document{}
	st := &defs{dg: map[string]def{}, df: map[string]def{}, joined: map[string]string{}}
	var pending []string
	last := 0
	for _, loc := range blockRe.FindAllStringIndex(text, -1) {
		if t := st.absorbLoose(text[last:loc[0]], last); t != "" {
			pending = append(pending, t)
		}
		raw := text[loc[0]:loc[1]]
		if !printable(raw) {
			st.absorbBlock(raw, loc[0])
			pending = append(pending, strings.TrimSpace(raw))
			last = loc[1]
			continue
		}
		l := analyze(len(doc.Labels), raw)
		l.Before = JoinText(pending...)
		if l.Context = st.context(raw); l.Context != "" {
			// O mesmo ^XG pode puxar imagens diferentes (~DG redefinido): não são etiquetas iguais.
			l.Fingerprint = fingerprint(l.Context + raw)
		}
		st.absorbBlock(raw, loc[0])
		pending = nil
		doc.Labels = append(doc.Labels, l)
		last = loc[1]
	}
	if t := st.absorbLoose(text[last:], last); t != "" {
		pending = append(pending, t)
	}
	if n := len(doc.Labels); n > 0 {
		doc.Labels[n-1].After = JoinText(pending...)
	}
	doc.Unterminated = len(doc.Labels) == 0 && lastPos(startRe, text) > lastPos(closeRe, text)
	assignGroups(doc.Labels)
	return doc
}

// lastPos devolve onde está a última ocorrência de re no texto (-1 se não há).
func lastPos(re *regexp.Regexp, s string) int {
	all := re.FindAllStringIndex(s, -1)
	if len(all) == 0 {
		return -1
	}
	return all[len(all)-1][0]
}

func analyze(i int, raw string) Label {
	l := Label{Index: i, Raw: raw}
	l.Fingerprint = fingerprint(raw)

	texts := FieldTexts(raw)
	for _, t := range texts {
		if m := skuRe.FindStringSubmatch(t); m != nil && l.SKU == "" {
			l.SKU = m[1]
		}
	}
	for _, t := range texts {
		t = strings.TrimSpace(t)
		if len([]rune(t)) >= 8 && !strings.HasPrefix(strings.ToUpper(t), "SKU") && strings.Contains(t, " ") {
			l.Title = t
			break
		}
	}
	if l.Title == "" {
		for _, t := range texts {
			if strings.TrimSpace(t) != "" {
				l.Title = strings.TrimSpace(t)
				break
			}
		}
	}
	hasText := false
	for _, t := range texts {
		if strings.TrimSpace(t) != "" {
			hasText = true
			break
		}
	}
	l.IsSeparator = !hasText && !visualRe.MatchString(raw)
	l.WidthDots = lastMatch(pwRe, raw)
	l.HeightDots = lastMatch(llRe, raw)
	return l
}

// fpDataRe: os comandos cujo dado conta exato (^FD, ^FV, ^SN); o dado vai até o ^FS ou ^XZ.
var fpDataRe = regexp.MustCompile(`(?is)\^(FD|FV|SN)(.*?)(\^FS|\^XZ|\z)`)

// fingerprint identifica a etiqueta para juntar as iguais em sequência. O dado de ^FD/^FV/^SN
// entra exato (só \r\n do fim sai); o resto vai sem espaços e em maiúsculas, então
// formatação diferente não separa etiquetas iguais.
func fingerprint(raw string) string {
	var b strings.Builder
	last := 0
	for _, m := range fpDataRe.FindAllStringSubmatchIndex(raw, -1) {
		b.WriteString(normRest(raw[last:m[4]]))
		b.WriteString("\x00")
		b.WriteString(strings.TrimRight(raw[m[4]:m[5]], "\r\n"))
		b.WriteString("\x00")
		last = m[5]
	}
	b.WriteString(normRest(raw[last:]))
	sum := sha1.Sum([]byte(b.String()))
	return hex.EncodeToString(sum[:8])
}

// normRest tira espaços e põe em maiúsculas o que não é dado.
func normRest(s string) string {
	return strings.ToUpper(spaceRe.ReplaceAllString(s, ""))
}

func lastMatch(re *regexp.Regexp, s string) int {
	all := re.FindAllStringSubmatch(s, -1)
	if len(all) == 0 {
		return 0
	}
	n, _ := strconv.Atoi(all[len(all)-1][1])
	return n
}

// FieldTexts devolve os textos dos campos ^FD. Cada campo é decodificado só se tem ^FH antes do
// ^FD (no mesmo campo), com o indicador que vem logo depois do ^FH (padrão _).
func FieldTexts(raw string) []string {
	var out []string
	last := 0 // fim do campo anterior: um ^FH de antes disso é dele
	for _, m := range fdRe.FindAllStringSubmatchIndex(raw, -1) {
		t := raw[m[2]:m[3]]
		if ind, ok := fieldIndicator(raw[last:m[0]]); ok {
			t = decodeFHWith(t, ind)
		}
		last = m[1]
		out = append(out, readable(t))
	}
	return out
}

// fieldIndicator diz se o campo tem ^FH, e qual é o indicador. before é o que vem entre o fim do
// campo anterior e o ^FD dele.
func fieldIndicator(before string) (byte, bool) {
	all := fhRe.FindAllStringIndex(before, -1)
	if len(all) == 0 {
		return 0, false
	}
	at := all[len(all)-1][0]
	if lastPos(endRe, before) > at {
		return 0, false // o ^FH é de um campo anterior
	}
	return fhIndicator(before[at:]), true
}

// fhIndicator lê o indicador de um ^FH (cmd começa em ^FH): o caractere logo depois, ou _ se não há.
func fhIndicator(cmd string) byte {
	if len(cmd) > 3 && cmd[3] != '^' && cmd[3] != '\r' && cmd[3] != '\n' && cmd[3] != ' ' {
		return cmd[3]
	}
	return '_'
}

// decodeFHWith troca ind + XX (hexadecimal) pelo byte correspondente.
func decodeFHWith(s string, ind byte) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == ind && i+2 < len(s) && isHexDigit(s[i+1]) && isHexDigit(s[i+2]) {
			v, _ := strconv.ParseUint(s[i+1:i+3], 16, 8)
			b.WriteByte(byte(v))
			i += 2
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

func isHexDigit(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F'
}

// assignGroups numera grupos de etiquetas iguais e consecutivas, ignorando separadores.
func assignGroups(labels []Label) {
	group := -1
	prev := ""
	for i := range labels {
		if labels[i].IsSeparator {
			labels[i].Group = -1
			continue
		}
		if labels[i].Fingerprint != prev {
			group++
			prev = labels[i].Fingerprint
		}
		labels[i].Group = group
	}
}

// Dots converte milímetros em pontos da impressora.
func Dots(mm float64) int {
	if mm < 0 {
		return -int(-mm*DotsPerMM + 0.5)
	}
	return int(mm*DotsPerMM + 0.5)
}

// Adjust são as correções aplicadas a cada etiqueta antes de imprimir.
type Adjust struct {
	Size    *Size   `json:"size"`
	UpMM    float64 `json:"upMM"`
	RightMM float64 `json:"rightMM"`
	// Speed é a velocidade em polegadas por segundo (0 = a que está na impressora).
	Speed int `json:"speed"`
	// Darkness é a densidade de 1 a 15, como no painel das térmicas (0 = a da impressora).
	Darkness int `json:"darkness"`
}

// Comandos de velocidade e densidade, para trocar numa reimpressão.
var (
	speedRe    = regexp.MustCompile(`\^PR\d+(,\d+)*`)
	darknessRe = regexp.MustCompile(`~SD\d+`)
)

// Comandos que o arquivo pode trazer e que o painel anula. Aceitam minúsculas e quebras de linha.
var (
	ltRe    = regexp.MustCompile(`(?i)\^LT\s*(-?\d+)`)
	lsRe    = regexp.MustCompile(`(?i)\^LS\s*(-?\d+)`)
	prAnyRe = regexp.MustCompile(`(?i)\^PR\s*\d+(\s*,\s*\d+)*`)
	sdAnyRe = regexp.MustCompile(`(?i)~SD\s*\d+`)
	mdAnyRe = regexp.MustCompile(`(?i)\^MD\s*-?\d+`)
)

// SpeedDarknessPrefix devolve ^PR (velocidade) e ~SD (densidade, 0-30 no ZPL) para pôr depois de ^XA.
func SpeedDarknessPrefix(speed, darkness int) string {
	var b strings.Builder
	if speed > 0 {
		fmt.Fprintf(&b, "^PR%d", clamp(speed, 1, 14))
	}
	if darkness > 0 {
		fmt.Fprintf(&b, "~SD%02d", clamp(darkness*2, 0, 30))
	}
	return b.String()
}

// SetSpeedDarkness troca velocidade e densidade de um trabalho pronto. -1 mantém o que já está;
// 0 tira o comando (volta a valer o da impressora).
func SetSpeedDarkness(data string, speed, darkness int) string {
	if speed >= 0 {
		data = speedRe.ReplaceAllString(data, "")
	}
	if darkness >= 0 {
		data = darknessRe.ReplaceAllString(data, "")
	}
	add := SpeedDarknessPrefix(max(speed, 0), max(darkness, 0))
	if add == "" {
		return data
	}
	return startRe.ReplaceAllLiteralString(data, "^XA"+add)
}

// SpeedDarknessOf lê velocidade e densidade (1-15) que um trabalho ZPL pede, 0 se não pede: o que
// está valendo na primeira etiqueta (um bloco de configuração antes dela pode dizer outra coisa).
func SpeedDarknessOf(data string) (speed, darkness int) {
	for pos := 0; pos < len(data); {
		loc := blockRe.FindStringIndex(data[pos:])
		if loc == nil {
			break
		}
		raw := data[pos+loc[0] : pos+loc[1]]
		pos += loc[1]
		if printable(raw) {
			data = data[:pos]
			break
		}
	}
	speed = lastMatch(prValRe, data)
	return speed, (lastMatch(sdValRe, data) + 1) / 2
}

var (
	prValRe = regexp.MustCompile(`(?i)\^PR\s*(\d+)`)
	sdValRe = regexp.MustCompile(`(?i)~SD\s*(\d+)`)
)

// Copies lê a quantidade do último ^PQ da etiqueta (1 se não houver; ^PQ0 também conta 1).
func Copies(raw string) int {
	up := strings.ToUpper(raw)
	i := strings.LastIndex(up, "^PQ")
	if i < 0 {
		return 1
	}
	q := 0
	for _, c := range strings.TrimLeft(up[i+3:], " ") {
		if c < '0' || c > '9' {
			break
		}
		q = min(q*10+int(c-'0'), 99_999_999) // o maior ^PQ que a impressora aceita
	}
	return max(q, 1)
}

// Prefix devolve os comandos colocados logo depois de cada ^XA.
// Vêm antes do resto da etiqueta, então o tamanho do próprio arquivo continua valendo.
func (a Adjust) Prefix() string {
	return a.prefixWith(0, 0)
}

// prefixWith é o prefixo somando a posição que o arquivo já pede (fLT, fLS) com a do painel.
func (a Adjust) prefixWith(fLT, fLS int) string {
	var b strings.Builder
	if a.Size != nil {
		fmt.Fprintf(&b, "^MNY^PW%d^LL%d", Dots(a.Size.WidthMM), Dots(a.Size.HeightMM))
	}
	lt := clamp(fLT-Dots(a.UpMM), -120, 120)
	fmt.Fprintf(&b, "^LT%d^LS%d", lt, fLS-Dots(a.RightMM))
	b.WriteString(SpeedDarknessPrefix(a.Speed, a.Darkness))
	return b.String()
}

// Apply insere o prefixo de ajuste depois de cada ^XA do texto. A posição do arquivo (^LT/^LS)
// é somada à do painel e escrita só no prefixo; a velocidade e a densidade do arquivo só saem
// quando o painel escolhe (senão ficam). O tamanho do arquivo continua valendo.
func (a Adjust) Apply(raw string) string {
	fLT := lastMatch(ltRe, raw)
	fLS := lastMatch(lsRe, raw)
	body := ltRe.ReplaceAllString(raw, "")
	body = lsRe.ReplaceAllString(body, "")
	if a.Speed > 0 {
		body = prAnyRe.ReplaceAllString(body, "")
	}
	if a.Darkness > 0 {
		body = sdAnyRe.ReplaceAllString(body, "")
		body = mdAnyRe.ReplaceAllString(body, "")
	}
	return startRe.ReplaceAllLiteralString(body, "^XA"+a.prefixWith(fLT, fLS))
}

// ShiftJob soma dLT e dLS a todos os ^LT/^LS de um trabalho pronto (para reimprimir em outra impressora).
func ShiftJob(data string, dLT, dLS int) string {
	data = ltRe.ReplaceAllStringFunc(data, func(m string) string {
		return fmt.Sprintf("^LT%d", lastMatch(ltRe, m)+dLT)
	})
	return lsRe.ReplaceAllStringFunc(data, func(m string) string {
		return fmt.Sprintf("^LS%d", lastMatch(lsRe, m)+dLS)
	})
}

// IsShipping diz se o tamanho é o de etiqueta de envio (10 x 15 cm, em pé ou deitada).
// Etiqueta de envio é uma por pacote: separador entre elas só gasta etiqueta.
func IsShipping(widthMM, heightMM float64) bool {
	near := func(v, want float64) bool { return v >= want-5 && v <= want+5 }
	return (near(widthMM, 100) && near(heightMM, 150)) || (near(widthMM, 150) && near(heightMM, 100))
}

// LabelSizeMM devolve o tamanho que a própria etiqueta declara (^PW/^LL), ou 0 se não declara.
func (l Label) LabelSizeMM() (float64, float64) {
	return float64(l.WidthDots) / DotsPerMM, float64(l.HeightDots) / DotsPerMM
}

// SeparatorMode define como separar produtos diferentes.
type SeparatorMode string

const (
	SeparatorNone  SeparatorMode = "nenhum"
	SeparatorBlank SeparatorMode = "branco"
	SeparatorText  SeparatorMode = "texto"
)

// BlankLabel faz a impressora avançar uma etiqueta sem imprimir nada (padrão usado pelos sistemas de etiqueta).
const BlankLabel = "^XA^FO0,0^GB1,1,1,W^FS^XZ"

// SeparatorLabel monta a etiqueta separadora para o próximo grupo.
func SeparatorLabel(mode SeparatorMode, next Label, count int, size *Size) string {
	if mode != SeparatorText {
		return BlankLabel
	}
	name := next.Title
	if next.SKU != "" {
		name = "SKU " + next.SKU
	}
	name = sanitize(name)
	// Até 28 letras cabe numa linha. Acima, o nome vai em 2 linhas (até 60 letras) e a quantidade desce.
	r := []rune(name)
	long := len(r) > 28
	if len(r) > 60 {
		name = string(r[:60])
	}
	cols, colW := 1, 0
	if size != nil && size.Columns > 1 {
		cols = size.Columns
		colW = size.PitchDots()
	}
	countY := 86
	if long {
		countY = 110
	}
	var b strings.Builder
	b.WriteString("^XA^CI28")
	for c := 0; c < cols; c++ {
		x := 16 + c*colW
		fmt.Fprintf(&b, "^FO%d,16^A0N,26,26^FD>>> PROXIMO <<<^FS", x)
		if long {
			fmt.Fprintf(&b, "^FO%d,52^A0N,24,24^FB%d,2,0,L,0^FD%s^FS", x, separatorWidth(size), name)
		} else {
			fmt.Fprintf(&b, "^FO%d,52^A0N,24,24^FD%s^FS", x, name)
		}
		fmt.Fprintf(&b, "^FO%d,%d^A0N,22,22^FD%d etiqueta%s^FS", x, countY, count, sPlural(count))
	}
	b.WriteString("^XZ")
	return b.String()
}

// separatorWidth é a largura do nome do separador (uma coluna do rolo, com folga de 16 pontos
// de cada lado); sem tamanho escolhido, 600 pontos (75 mm).
func separatorWidth(size *Size) int {
	if size == nil {
		return 600
	}
	if size.Columns > 1 {
		return max(size.PitchDots()-32, 80)
	}
	return max(Dots(size.LabelWidthMM())-32, 80)
}

func sanitize(s string) string {
	return strings.NewReplacer("^", " ", "~", " ", "\n", " ", "\r", " ").Replace(s)
}

// JobOptions descreve como montar o trabalho a partir das etiquetas escolhidas.
type JobOptions struct {
	Separator      SeparatorMode `json:"separator"`
	RemoveExisting bool          `json:"removeExisting"`
	Adjust         Adjust        `json:"adjust"`
}

// JobItem é uma etiqueta do trabalho final (original ou separador criado pelo app).
type JobItem struct {
	Raw       string
	Generated bool
	// Before e After: o que vai antes e depois da etiqueta (ver Label).
	Before, After string
	// Context: o que é preciso para desenhar só esta etiqueta (prévia e PDF).
	Context string
}

// shippingJob diz se o trabalho sai em etiqueta de envio 10 x 15: pelo rolo escolhido, se houver;
// senão pelo tamanho que a primeira etiqueta de verdade declara.
func shippingJob(labels []Label, adj Adjust) bool {
	if adj.Size != nil {
		return adj.Size.Columns <= 1 && IsShipping(adj.Size.WidthMM, adj.Size.HeightMM)
	}
	for _, l := range labels {
		if !l.IsSeparator && l.WidthDots > 0 && l.HeightDots > 0 {
			w, h := l.LabelSizeMM()
			return IsShipping(w, h)
		}
	}
	return false
}

// Pick escolhe etiquetas na ordem do arquivo (idx são os Index). O Before das não escolhidas
// passa para a próxima escolhida, e o que vem depois da última escolhida vai para o After dela,
// para nenhuma definição se perder.
func Pick(labels []Label, idx []int) []Label {
	want := map[int]bool{}
	for _, i := range idx {
		want[i] = true
	}
	var out []Label
	carry := ""
	for _, l := range labels {
		if !want[l.Index] {
			carry = JoinText(carry, l.Before, l.After)
			continue
		}
		l.Before = JoinText(carry, l.Before)
		carry = ""
		out = append(out, l)
	}
	if carry != "" && len(out) > 0 {
		last := &out[len(out)-1]
		last.After = JoinText(last.After, carry)
	}
	return out
}

// BuildJob monta a sequência final a partir das etiquetas escolhidas (na ordem do arquivo).
// Com separador ligado, os separadores antigos do arquivo são trocados pelos novos.
// Etiqueta de envio 10 x 15 nunca ganha separador (é uma por pacote): vale para qualquer
// caminho de impressão (Arquivos, pasta monitorada…).
// O texto de um separador do arquivo que sai passa para a próxima etiqueta (Before).
func BuildJob(labels []Label, opts JobOptions) []JobItem {
	if opts.Separator == "" || shippingJob(labels, opts.Adjust) {
		opts.Separator = SeparatorNone
	}
	counts := map[int]int{}
	for _, l := range labels {
		if !l.IsSeparator {
			counts[l.Group]++
		}
	}
	var out []JobItem
	prevGroup := -2
	carry, tail := "", "" // texto de separadores tirados: antes da próxima e no fim
	for _, l := range labels {
		if l.IsSeparator {
			if opts.RemoveExisting || opts.Separator != SeparatorNone {
				carry = JoinText(carry, l.Before)
				tail = JoinText(tail, l.After)
				continue
			}
			out = append(out, JobItem{Raw: l.Raw, Before: JoinText(carry, l.Before), After: l.After, Context: l.Context})
			carry = ""
			continue
		}
		if opts.Separator != SeparatorNone && prevGroup != -2 && l.Group != prevGroup {
			out = append(out, JobItem{Raw: SeparatorLabel(opts.Separator, l, counts[l.Group], opts.Adjust.Size), Generated: true})
		}
		prevGroup = l.Group
		out = append(out, JobItem{Raw: l.Raw, Before: JoinText(carry, l.Before), After: l.After, Context: l.Context})
		carry = ""
	}
	if len(out) > 0 && (carry != "" || tail != "") {
		last := &out[len(out)-1]
		last.After = JoinText(last.After, carry, tail)
	}
	return out
}

// Join junta as etiquetas (já com ajustes) em um único texto para a impressora: para cada cópia,
// para cada item, Before + Raw ajustado + After. Se copies > 1 e nenhum item depois do primeiro
// traz gráfico, modelo ou ^ID, o Before do primeiro item vai só uma vez (não repete à toa).
func Join(items []JobItem, adj Adjust, copies int) string {
	if copies < 1 {
		copies = 1
	}
	once := copies > 1 && !definesAfterFirst(items)
	raws := make([]string, len(items))
	for i, it := range items {
		raws[i] = adj.Apply(it.Raw)
	}
	var b strings.Builder
	if once && len(items) > 0 && items[0].Before != "" {
		b.WriteString(items[0].Before)
		b.WriteString("\n")
	}
	for i := 0; i < copies; i++ {
		for j, it := range items {
			if it.Before != "" && !(once && j == 0) {
				b.WriteString(it.Before)
				b.WriteString("\n")
			}
			b.WriteString(raws[j])
			b.WriteString("\n")
			if it.After != "" {
				b.WriteString(it.After)
				b.WriteString("\n")
			}
		}
	}
	return b.String()
}

var definesRe = regexp.MustCompile(`(?i)~DG|\^ID|\^DF`)

// definesAfterFirst diz se, depois do Before do primeiro item, algo traz gráfico, ^ID ou modelo
// (inclusive no fim: um ^ID apaga a imagem que a segunda cópia ainda vai usar).
func definesAfterFirst(items []JobItem) bool {
	if len(items) > 0 && definesRe.MatchString(items[0].After) {
		return true
	}
	for _, it := range items[min(1, len(items)):] {
		if definesRe.MatchString(it.Before) || definesRe.MatchString(it.After) {
			return true
		}
	}
	return false
}

// TestLabel desenha uma moldura em cada coluna, para conferir alinhamento.
func TestLabel(size Size) string {
	cols := size.Columns
	if cols < 1 {
		cols = 1
	}
	h := Dots(size.HeightMM)
	pitch := size.PitchDots()
	colMM := size.LabelWidthMM() // largura de uma coluna, não do rolo inteiro
	colW := Dots(colMM)
	big := clamp(h/6, 20, 48)
	small := clamp(h/10, 16, 28)
	var b strings.Builder
	b.WriteString("^XA^CI28")
	for c := 0; c < cols; c++ {
		x := c * pitch
		fmt.Fprintf(&b, "^FO%d,8^GB%d,%d,3^FS", x+8, colW-16, h-16)
		fmt.Fprintf(&b, "^FO%d,24^A0N,%d,%d^FDTESTE^FS", x+24, big, big)
		fmt.Fprintf(&b, "^FO%d,%d^A0N,%d,%d^FD%s x %s mm^FS", x+24, 24+big+8, small, small, FormatMM(colMM), FormatMM(size.HeightMM))
		if h >= 400 {
			fmt.Fprintf(&b, "^FO%d,%d^BY2^BCN,100,Y,N,N^FD123456789^FS", x+24, 24+big+small+40)
		}
	}
	b.WriteString("^XZ")
	return b.String()
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// FormatMM formata milímetros no padrão brasileiro (vírgula).
func FormatMM(mm float64) string {
	if mm == float64(int(mm)) {
		return strconv.Itoa(int(mm))
	}
	return strings.Replace(strconv.FormatFloat(mm, 'f', 1, 64), ".", ",", 1)
}

// CalibrateCommand pede para a impressora medir as etiquetas.
const CalibrateCommand = "~JC"

// LabelWidthMM é a largura de uma etiqueta (uma coluna) do rolo.
func (s Size) LabelWidthMM() float64 {
	if s.Columns > 1 {
		return s.WidthMM - float64(s.PitchDots())/DotsPerMM*float64(s.Columns-1)
	}
	return s.WidthMM
}

// AlignmentLabel é a etiqueta de teste da calibração: uma moldura rente à borda
// de cada etiqueta do rolo, com risquinhos a cada 1 mm (maiores a cada 5 mm).
// Se a moldura sair cortada, dá para contar quantos milímetros falta mover.
func AlignmentLabel(size Size) string {
	cols := size.Columns
	if cols < 1 {
		cols = 1
	}
	h := Dots(size.HeightMM)
	w := Dots(size.LabelWidthMM())
	pitch := size.PitchDots()
	const in, t = 4, 3 // moldura a 0,5 mm da borda, 3 pontos de espessura
	big := clamp(h/3, 30, 120)
	small := clamp(h/12, 14, 28)
	var b strings.Builder
	b.WriteString("^XA^CI28")
	for c := 0; c < cols; c++ {
		x := c * pitch
		fmt.Fprintf(&b, "^FO%d,%d^GB%d,%d,%d^FS", x+in, in, w-2*in, h-2*in, t)
		for mm := 1; Dots(float64(mm)) < w/2; mm++ { // régua em cima, a partir da esquerda
			l := 12
			if mm%5 == 0 {
				l = 24
			}
			fmt.Fprintf(&b, "^FO%d,%d^GB2,%d,2^FS", x+in+Dots(float64(mm)), in, l)
		}
		for mm := 1; Dots(float64(mm)) < h/2; mm++ { // régua do lado esquerdo, de cima para baixo
			l := 12
			if mm%5 == 0 {
				l = 24
			}
			fmt.Fprintf(&b, "^FO%d,%d^GB%d,2,2^FS", x+in, in+Dots(float64(mm)), l)
		}
		fmt.Fprintf(&b, "^FO%d,%d^FB%d,1,0,C^A0N,%d,%d^FD%d^FS", x, h/2-big/2-small/2, w, big, big, c+1)
		fmt.Fprintf(&b, "^FO%d,%d^FB%d,1,0,C^A0N,%d,%d^FDA moldura deve caber inteira^FS", x+in, h/2+big/2-small/2+4, w-2*in, small, small)
	}
	b.WriteString("^XZ")
	return b.String()
}

// sPlural devolve "s" para mais de uma etiqueta (o texto impresso sai em português).
func sPlural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}
