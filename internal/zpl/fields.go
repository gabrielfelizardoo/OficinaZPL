package zpl

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding/charmap"
)

// Edição de etiquetas salvas: só o conteúdo dos textos muda.
// Códigos de barras, QR codes, textos que repetem o código, imagens e posições ficam como estão.

// FieldKind classifica um elemento da etiqueta.
type FieldKind string

const (
	KindText       FieldKind = "texto"
	KindBarcode    FieldKind = "codigo"
	KindQR         FieldKind = "qr"
	KindBarcodeTxt FieldKind = "codigo-texto"
)

// EditField é um elemento mostrado na tela de edição.
type EditField struct {
	Index    int       `json:"index"`
	Kind     FieldKind `json:"kind"`
	Text     string    `json:"text"`
	Editable bool      `json:"editable"`
	Note     string    `json:"note"`
	// Posição do elemento, em pontos.
	X int `json:"x"`
	Y int `json:"y"`
	// Column é a coluna do rolo onde o campo fica (0 = primeira).
	Column int `json:"column"`
	// Twin é o Index do campo igual na primeira coluna (etiquetas lado a lado repetem os
	// mesmos textos), ou -1. Editar o original deve mudar a cópia junto.
	Twin int `json:"twin"`
}

var (
	barcodeCmdRe = regexp.MustCompile(`^\^B[0-9A-Z]`)
	twoDRe       = regexp.MustCompile(`^\^B[QXO7]`) // QR, DataMatrix, Aztec, PDF417
	graphicRe    = regexp.MustCompile(`^\^(GF|GB|GC|GD|GE|XG|IM)`)
	ci28Re       = regexp.MustCompile(`(?i)\^CI28`)
)

type fieldInfo struct {
	kind    FieldKind
	fdPos   int // posição do comando ^FD/^FV em cmds (-1 se não houver)
	text    string
	hasFH   bool
	ind     byte // indicador do ^FH (_ se não diz outro)
	graphic bool
	fbPos   int // posição do ^FB (bloco de texto, aceita várias linhas) em cmds (-1 se não houver)
}

func inspect(f field) fieldInfo {
	info := fieldInfo{fdPos: -1, fbPos: -1}
	isBarcode, is2D := false, false
	for i, c := range f.cmds {
		up := strings.ToUpper(c)
		switch {
		case strings.HasPrefix(up, "^FD") || strings.HasPrefix(up, "^FV"):
			info.fdPos = i
			info.text = strings.TrimRight(c[3:], "\r\n")
		case strings.HasPrefix(up, "^FH"):
			info.hasFH = true
			info.ind = fhIndicator(c)
		case strings.HasPrefix(up, "^FB"):
			info.fbPos = i
		case strings.HasPrefix(up, "^BY"):
			// largura das barras: não indica código por si só
		case barcodeCmdRe.MatchString(up):
			isBarcode = true
			if twoDRe.MatchString(up) {
				is2D = true
			}
		case graphicRe.MatchString(up):
			info.graphic = true
		}
	}
	if info.hasFH {
		info.text = decodeFHWith(info.text, info.ind)
	}
	info.text = readable(info.text)
	if info.fbPos >= 0 {
		info.text = strings.ReplaceAll(info.text, "\\&", "\n") // quebra de linha dentro do bloco
	}
	switch {
	case is2D:
		info.kind = KindQR
		// QR: "QA,conteúdo" -> mostra só o conteúdo
		if len(info.text) > 3 && info.text[2] == ',' {
			info.text = info.text[3:]
		}
	case isBarcode:
		info.kind = KindBarcode
	default:
		info.kind = KindText
	}
	return info
}

// Fields lista os elementos de uma etiqueta para edição.
func Fields(raw string) []EditField {
	p := parse(raw)
	infos := make([]fieldInfo, len(p.fields))
	codes := map[string]bool{}
	for i, f := range p.fields {
		infos[i] = inspect(f)
		if infos[i].kind == KindBarcode || infos[i].kind == KindQR {
			codes[strings.TrimSpace(infos[i].text)] = true
		}
	}
	out := []EditField{}
	for i, info := range infos {
		if info.fdPos < 0 || info.graphic {
			continue // linhas, molduras, imagens: não aparecem
		}
		ef := EditField{Index: i, Kind: info.kind, Text: info.text, X: p.fields[i].x, Y: p.fields[i].y, Twin: -1}
		switch info.kind {
		case KindBarcode:
			ef.Note = "Código de barras — não pode ser alterado"
		case KindQR:
			ef.Note = "QR code — não pode ser alterado"
		default:
			if t := strings.TrimSpace(info.text); t != "" && codes[t] {
				ef.Kind = KindBarcodeTxt
				ef.Note = "Repete o número do código de barras — não pode ser alterado"
			} else {
				ef.Editable = true
			}
		}
		out = append(out, ef)
	}
	return out
}

// ColumnFields é Fields para rolos de várias colunas: diz em que coluna cada campo está e
// liga cada cópia ao campo igual da primeira coluna (mesmo tipo, mesmo texto, mesma posição
// relativa). pitchDots é a distância entre o começo de uma coluna e o da próxima.
func ColumnFields(raw string, cols, pitchDots int) []EditField {
	out := Fields(raw)
	if cols < 2 || pitchDots <= 0 {
		return out
	}
	const tol = 16 // 2 mm de folga
	for i := range out {
		c := out[i].X / pitchDots
		if c >= cols {
			c = cols - 1
		}
		out[i].Column = c
	}
	for i := range out {
		f := &out[i]
		if f.Column == 0 {
			continue
		}
		for _, o := range out {
			if o.Column != 0 || o.Kind != f.Kind || strings.TrimSpace(o.Text) != strings.TrimSpace(f.Text) {
				continue
			}
			dx := f.X - f.Column*pitchDots - o.X
			dy := f.Y - o.Y
			if dx >= -tol && dx <= tol && dy >= -tol && dy <= tol {
				f.Twin = o.Index
				break
			}
		}
	}
	return out
}

// ErrNoAccents é devolvido quando a etiqueta não está em UTF-8 e o texto novo tem acentos.
var ErrNoAccents = errors.New("esta etiqueta não usa o padrão de acentos UTF-8 (^CI28); escreva sem acentos")

// SetTexts troca o conteúdo dos campos de texto editáveis. Campos bloqueados são ignorados.
func SetTexts(raw string, values map[int]string) (string, error) {
	p := parse(raw)
	allowed := map[int]bool{}
	for _, ef := range Fields(raw) {
		if ef.Editable {
			allowed[ef.Index] = true
		}
	}
	utf := ci28Re.MatchString(raw)
	oldTable := !anyCIRe.MatchString(ci0Re.ReplaceAllString(raw, "")) // sem ^CI, ou só ^CI0
	for idx, val := range values {
		if !allowed[idx] || idx < 0 || idx >= len(p.fields) {
			continue
		}
		val = strings.TrimRight(strings.ReplaceAll(val, "\r", ""), "\n")
		f := &p.fields[idx]
		info := inspect(*f)
		if val == strings.TrimRight(strings.ReplaceAll(info.text, "\r", ""), "\n") {
			continue // a tela manda todos os campos: o que não mudou fica byte a byte como estava
		}
		if !utf && !isASCII(val) {
			// Com ^FH e a tabela padrão da Zebra (850), o acento vai no código dela.
			enc, err := charmap.CodePage850.NewEncoder().String(val)
			if err != nil || !oldTable || !info.hasFH {
				return "", ErrNoAccents
			}
			val = enc
		}
		cmd := f.cmds[info.fdPos][:3]
		lines := strings.Split(val, "\n")
		for i, l := range lines {
			if info.hasFH {
				lines[i] = EncodeFHWith(l, info.ind)
			} else {
				lines[i] = strings.NewReplacer("^", " ", "~", " ").Replace(l)
			}
		}
		cmds := append([]string(nil), f.cmds...)
		cmds[info.fdPos] = cmd + strings.Join(lines, "\\&")
		if len(lines) > 1 {
			// várias linhas precisam de um bloco de texto (^FB) com linhas suficientes
			if info.fbPos >= 0 {
				cmds[info.fbPos] = fbWithLines(cmds[info.fbPos], len(lines))
			} else {
				width := labelWidth(raw) - f.x
				if width < 80 {
					width = 80
				}
				fb := fmt.Sprintf("^FB%d,%d,0,L,0", width, len(lines))
				cmds = append(cmds[:info.fdPos], append([]string{fb}, cmds[info.fdPos:]...)...)
			}
		}
		f.cmds = cmds
	}
	return build(p.setup, p.fields, 0), nil
}

var (
	anyCIRe = regexp.MustCompile(`(?i)\^CI\d+`)
	ci0Re   = regexp.MustCompile(`(?i)\^CI0(?:\D|$)`)
)

// readable mostra o texto de uma etiqueta que não está em UTF-8: a tabela padrão da Zebra é a
// 850, em que "Pre\87o" é "Preço".
func readable(s string) string {
	if utf8.ValidString(s) {
		return s
	}
	out, err := charmap.CodePage850.NewDecoder().String(s)
	if err != nil {
		return s
	}
	return out
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

// EncodeFH escreve em hexadecimal (_XX) o que não pode ir direto: acentos, ^, ~ e _.
func EncodeFH(s string) string { return EncodeFHWith(s, '_') }

// EncodeFHWith é EncodeFH com o indicador do campo (ex.: \ no ^FH\). O próprio indicador também é escapado.
func EncodeFHWith(s string, ind byte) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < 0x20 || c >= 0x7f || c == '^' || c == '~' || c == ind {
			fmt.Fprintf(&b, "%c%02X", ind, c)
		} else {
			b.WriteByte(c)
		}
	}
	return b.String()
}

var fieldPwRe = regexp.MustCompile(`(?i)\^PW(\d+)`)

// labelWidth é a largura da etiqueta em pontos (^PW), ou 800 (10 cm) se o arquivo não disser.
func labelWidth(raw string) int {
	if m := fieldPwRe.FindStringSubmatch(raw); m != nil {
		var w int
		fmt.Sscan(m[1], &w)
		if w > 0 {
			return w
		}
	}
	return 800
}

// fbWithLines garante que o ^FB tenha pelo menos n linhas (o segundo parâmetro).
func fbWithLines(fb string, n int) string {
	parts := strings.Split(fb[3:], ",")
	for len(parts) < 2 {
		parts = append(parts, "")
	}
	var cur int
	fmt.Sscan(parts[1], &cur)
	if cur < n {
		parts[1] = fmt.Sprint(n)
	}
	return fb[:3] + strings.Join(parts, ",")
}
