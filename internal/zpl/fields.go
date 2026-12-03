package zpl

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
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
	graphic bool
}

func inspect(f field) fieldInfo {
	info := fieldInfo{fdPos: -1}
	isBarcode, is2D := false, false
	for i, c := range f.cmds {
		up := strings.ToUpper(c)
		switch {
		case strings.HasPrefix(up, "^FD") || strings.HasPrefix(up, "^FV"):
			info.fdPos = i
			info.text = strings.TrimRight(c[3:], "\r\n")
		case strings.HasPrefix(up, "^FH"):
			info.hasFH = true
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
		info.text = decodeFH(info.text)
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
		ef := EditField{Index: i, Kind: info.kind, Text: info.text}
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
	for idx, val := range values {
		if !allowed[idx] || idx < 0 || idx >= len(p.fields) {
			continue
		}
		val = strings.NewReplacer("\r", " ", "\n", " ").Replace(val)
		if !utf && !isASCII(val) {
			return "", ErrNoAccents
		}
		f := &p.fields[idx]
		info := inspect(*f)
		cmd := f.cmds[info.fdPos][:3]
		var data string
		if info.hasFH {
			data = EncodeFH(val)
		} else {
			data = strings.NewReplacer("^", " ", "~", " ").Replace(val)
		}
		cmds := append([]string(nil), f.cmds...)
		cmds[info.fdPos] = cmd + data
		f.cmds = cmds
	}
	return build(p.setup, p.fields, 0), nil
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
func EncodeFH(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < 0x20 || c >= 0x7f || c == '^' || c == '~' || c == '_' {
			fmt.Fprintf(&b, "_%02X", c)
		} else {
			b.WriteByte(c)
		}
	}
	return b.String()
}
