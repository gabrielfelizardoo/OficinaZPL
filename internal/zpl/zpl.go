// Package zpl separa um arquivo ZPL em etiquetas, identifica grupos e separadores
// e monta o conteúdo final que vai para a impressora.
package zpl

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"regexp"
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

// Label é uma etiqueta (um bloco ^XA ... ^XZ).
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
}

// Document é um arquivo ZPL já separado em etiquetas.
type Document struct {
	// Preamble guarda comandos fora dos blocos ^XA..^XZ (ex.: ~DG gráficos), enviados antes de tudo.
	Preamble string
	Labels   []Label
}

var (
	blockRe  = regexp.MustCompile(`(?is)\^XA.*?\^XZ`)
	startRe  = regexp.MustCompile(`(?i)\^XA`)
	fdRe     = regexp.MustCompile(`(?is)\^FD(.*?)(\^FS|\^XZ)`)
	fhRe     = regexp.MustCompile(`(?i)\^FH`)
	hexRe    = regexp.MustCompile(`_([0-9A-Fa-f]{2})`)
	pwRe     = regexp.MustCompile(`(?i)\^PW(\d+)`)
	llRe     = regexp.MustCompile(`(?i)\^LL(\d+)`)
	skuRe    = regexp.MustCompile(`(?i)\bSKU\s*:?\s*([^\s]+)`)
	visualRe = regexp.MustCompile(`(?i)\^(GF|XG|B[0-9A-Z])`)
	spaceRe  = regexp.MustCompile(`\s+`)
)

// Parse separa o texto em etiquetas e calcula grupos (etiquetas iguais em sequência).
func Parse(text string) *Document {
	doc := &Document{}
	locs := blockRe.FindAllStringIndex(text, -1)
	var pre strings.Builder
	last := 0
	for i, loc := range locs {
		if outside := strings.TrimSpace(text[last:loc[0]]); outside != "" {
			pre.WriteString(outside)
			pre.WriteString("\n")
		}
		raw := text[loc[0]:loc[1]]
		doc.Labels = append(doc.Labels, analyze(i, raw))
		last = loc[1]
	}
	doc.Preamble = pre.String()
	assignGroups(doc.Labels)
	return doc
}

func analyze(i int, raw string) Label {
	l := Label{Index: i, Raw: raw}
	norm := spaceRe.ReplaceAllString(raw, "")
	sum := sha1.Sum([]byte(strings.ToUpper(norm)))
	l.Fingerprint = hex.EncodeToString(sum[:8])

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

func lastMatch(re *regexp.Regexp, s string) int {
	all := re.FindAllStringSubmatch(s, -1)
	if len(all) == 0 {
		return 0
	}
	n, _ := strconv.Atoi(all[len(all)-1][1])
	return n
}

// FieldTexts devolve os textos dos campos ^FD, já decodificando ^FH (_XX em hexadecimal).
func FieldTexts(raw string) []string {
	useFH := fhRe.MatchString(raw)
	var out []string
	for _, m := range fdRe.FindAllStringSubmatch(raw, -1) {
		t := m[1]
		if useFH {
			t = decodeFH(t)
		}
		out = append(out, t)
	}
	return out
}

func decodeFH(s string) string {
	b := hexRe.ReplaceAllFunc([]byte(s), func(h []byte) []byte {
		v, err := strconv.ParseUint(string(h[1:]), 16, 8)
		if err != nil {
			return h
		}
		return []byte{byte(v)}
	})
	return string(b)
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

// SpeedDarknessOf lê velocidade e densidade (1-15) que um trabalho ZPL pede, 0 se não pede.
func SpeedDarknessOf(data string) (speed, darkness int) {
	if m := regexp.MustCompile(`\^PR(\d+)`).FindStringSubmatch(data); m != nil {
		fmt.Sscan(m[1], &speed)
	}
	if m := regexp.MustCompile(`~SD(\d+)`).FindStringSubmatch(data); m != nil {
		fmt.Sscan(m[1], &darkness)
		darkness = (darkness + 1) / 2
	}
	return
}

// Prefix devolve os comandos colocados logo depois de cada ^XA.
// Vêm antes do resto da etiqueta, então o tamanho do próprio arquivo continua valendo.
func (a Adjust) Prefix() string {
	var b strings.Builder
	if a.Size != nil {
		fmt.Fprintf(&b, "^MNY^PW%d^LL%d", Dots(a.Size.WidthMM), Dots(a.Size.HeightMM))
	}
	lt := clamp(-Dots(a.UpMM), -120, 120)
	fmt.Fprintf(&b, "^LT%d^LS%d", lt, -Dots(a.RightMM))
	b.WriteString(SpeedDarknessPrefix(a.Speed, a.Darkness))
	return b.String()
}

// Apply insere o prefixo de ajuste depois de cada ^XA do texto.
func (a Adjust) Apply(raw string) string {
	return startRe.ReplaceAllLiteralString(raw, "^XA"+a.Prefix())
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
	if r := []rune(name); len(r) > 28 {
		name = string(r[:28])
	}
	cols, colW := 1, 0
	if size != nil && size.Columns > 1 {
		cols = size.Columns
		colW = size.PitchDots()
	}
	var b strings.Builder
	b.WriteString("^XA^CI28")
	for c := 0; c < cols; c++ {
		x := 16 + c*colW
		fmt.Fprintf(&b, "^FO%d,16^A0N,26,26^FD>>> PROXIMO <<<^FS", x)
		fmt.Fprintf(&b, "^FO%d,52^A0N,24,24^FD%s^FS", x, name)
		fmt.Fprintf(&b, "^FO%d,86^A0N,22,22^FD%d etiqueta(s)^FS", x, count)
	}
	b.WriteString("^XZ")
	return b.String()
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

// BuildJob monta a sequência final a partir das etiquetas escolhidas (na ordem do arquivo).
// Com separador ligado, os separadores antigos do arquivo são trocados pelos novos.
// Etiqueta de envio 10 x 15 nunca ganha separador (é uma por pacote): vale para qualquer
// caminho de impressão (Arquivos, pasta monitorada…).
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
	for _, l := range labels {
		if l.IsSeparator {
			if opts.RemoveExisting || opts.Separator != SeparatorNone {
				continue
			}
			out = append(out, JobItem{Raw: l.Raw})
			continue
		}
		if opts.Separator != SeparatorNone && prevGroup != -2 && l.Group != prevGroup {
			out = append(out, JobItem{Raw: SeparatorLabel(opts.Separator, l, counts[l.Group], opts.Adjust.Size), Generated: true})
		}
		prevGroup = l.Group
		out = append(out, JobItem{Raw: l.Raw})
	}
	return out
}

// Join junta preâmbulo e etiquetas (já com ajustes) em um único texto para a impressora.
func Join(preamble string, items []JobItem, adj Adjust, copies int) string {
	var body strings.Builder
	for _, it := range items {
		body.WriteString(adj.Apply(it.Raw))
		body.WriteString("\n")
	}
	if copies < 1 {
		copies = 1
	}
	var b strings.Builder
	if strings.TrimSpace(preamble) != "" {
		b.WriteString(preamble)
		b.WriteString("\n")
	}
	for i := 0; i < copies; i++ {
		b.WriteString(body.String())
	}
	return b.String()
}

// TestLabel desenha uma moldura em cada coluna, para conferir alinhamento.
func TestLabel(size Size) string {
	cols := size.Columns
	if cols < 1 {
		cols = 1
	}
	h := Dots(size.HeightMM)
	pitch := size.PitchDots()
	colMM := size.WidthMM
	if cols > 1 {
		colMM = size.WidthMM/float64(cols) - 2.5
	}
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
