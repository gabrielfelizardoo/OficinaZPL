package render

import (
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/gabrielfelizardoo/oficinazpl/internal/graphic"
)

// Code 93 (^BA) e Codabar (^BK), desenhados aqui porque o zebrash não os tem.

// maxBarChars limita o dado: com mais que isto o código não cabe em etiqueta nenhuma, e o desenho
// ocuparia a memória à toa.
const maxBarChars = 200

var errLongBars = fmt.Errorf("o código de barras tem mais de %d caracteres e não cabe na etiqueta", maxBarChars)

// code93Chars são os 43 caracteres do Code 93, na ordem dos valores 0 a 42.
const code93Chars = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ-. $/+%"

// code93Pats são os padrões de 9 módulos (1 = barra) dos 47 símbolos, na ordem de code93Chars,
// seguidos pelos quatro especiais.
var code93Pats = [47]string{
	"100010100", "101001000", "101000100", "101000010", "100101000", "100100100", "100100010", "101010000", "100010010", "100001010", // 0-9
	"110101000", "110100100", "110100010", "110010100", "110010010", "110001010", "101101000", "101100100", "101100010", "100110100", // A-J
	"100011010", "101011000", "101001100", "101000110", "100101100", "100010110", "110110100", "110110010", "110101100", "110100110", // K-T
	"110010110", "110011010", "101101100", "101100110", "100110110", "100111010", // U-Z
	"100101110", "111010100", "111010010", "111001010", "101101110", "101110110", "110101110", // - . espaço $ / + %
	"100100110", "111011010", "111010110", "100110010", // ($) (%) (/) (+)
}

// code93Stop é o padrão do "*" (início e fim) e code93Term a barra final de 1 módulo.
const (
	code93Stop = "101011110"
	code93Term = "1"
)

// Valores dos quatro símbolos especiais: ($) (%) (/) (+). São símbolos próprios, diferentes dos
// caracteres $ % / + do dado.
const (
	c93Dollar = 43 + iota
	c93Percent
	c93Slash
	c93Plus
)

// code93Symbols devolve os símbolos de um caractere do ^FD (tabela do Code 93 completo). Como na
// impressora, & ' ( ) no dado são os próprios especiais: ")A" é a letra "a".
func code93Symbols(c byte) ([]int, error) {
	if v := strings.IndexByte(code93Chars, c); v >= 0 {
		return []int{v}, nil
	}
	pair := func(special int, first, base byte) ([]int, error) {
		return []int{special, strings.IndexByte(code93Chars, first+c-base)}, nil
	}
	switch {
	case c == '&':
		return []int{c93Dollar}, nil
	case c == '\'':
		return []int{c93Percent}, nil
	case c == '(':
		return []int{c93Slash}, nil
	case c == ')':
		return []int{c93Plus}, nil
	case c == 0:
		return pair(c93Percent, 'U', 0)
	case c <= 26:
		return pair(c93Dollar, 'A', 1)
	case c <= 31:
		return pair(c93Percent, 'A', 27)
	case c >= '!' && c <= ',':
		return pair(c93Slash, 'A', '!')
	case c == ':':
		return pair(c93Slash, 'Z', ':')
	case c >= ';' && c <= '?':
		return pair(c93Percent, 'F', ';')
	case c == '@':
		return pair(c93Percent, 'V', '@')
	case c >= '[' && c <= '_':
		return pair(c93Percent, 'K', '[')
	case c == '`':
		return pair(c93Percent, 'W', '`')
	case c >= 'a' && c <= 'z':
		return pair(c93Plus, 'A', 'a')
	case c >= '{' && c <= 127:
		return pair(c93Percent, 'P', '{')
	}
	return nil, errors.New("o Code 93 não aceita acento nem símbolo fora do teclado comum")
}

// code93Check escreve um verificador embaixo do código; os especiais saem como & ' ( ).
func code93Check(v int) string { return string((code93Chars + "&'()")[v]) }

// code93Bits devolve os módulos do Code 93 (com * de início e fim, C e K sempre) e o texto
// embaixo. Com showCheck, o texto mostra também C e K (e=Y).
func code93Bits(data string, showCheck bool) (string, string, error) {
	if data == "" {
		return "", "", errors.New("o código Code 93 está vazio")
	}
	if len(data) > maxBarChars {
		return "", "", errLongBars
	}
	var syms []int // valores 0-46 dos símbolos de dado (escapes já aplicados)
	for i := 0; i < len(data); i++ {
		v, err := code93Symbols(data[i])
		if err != nil {
			return "", "", err
		}
		syms = append(syms, v...)
	}
	c := checkSum(syms, 20)
	syms = append(syms, c)
	k := checkSum(syms, 15)
	syms = append(syms, k)
	var b strings.Builder
	b.WriteString(code93Stop)
	for _, v := range syms {
		b.WriteString(code93Pats[v])
	}
	b.WriteString(code93Stop + code93Term)
	text := data
	if showCheck {
		text += code93Check(c) + code93Check(k)
	}
	return b.String(), text, nil
}

// checkSum soma os valores com pesos 1, 2, … (até maxW, depois recomeça) a partir da direita, mod 47.
// Para C, maxW é 20 e a conta não inclui os verificadores; para K, 15 e inclui o C.
func checkSum(vals []int, maxW int) int {
	sum := 0
	for i := 0; i < len(vals); i++ {
		w := (len(vals)-1-i)%maxW + 1
		sum += vals[i] * w
	}
	return sum % 47
}

// codabarBits são os 7 elementos de cada caractere do Codabar (0 = estreito, 1 = largo).
var codabarBits = map[byte]string{
	'0': "0000011", '1': "0000110", '2': "0001001", '3': "1100000", '4': "0010010",
	'5': "1000010", '6': "0100001", '7': "0100100", '8': "0110000", '9': "1001000",
	'-': "0001100", '$': "0011000", ':': "1000101", '/': "1010001", '.': "1010100",
	'+': "0010101", 'A': "0011010", 'B': "0101001", 'C': "0001011", 'D': "0001110",
}

// codabarElems devolve a largura, em pontos, de cada barra e espaço (barra primeiro) e o texto
// embaixo (início + dado + fim). Estreito = mod; largo = mod × ratio; um espaço estreito entre caracteres.
func codabarElems(data, start, stop string, mod int, ratio float64) ([]int, string, error) {
	start, stop = strings.ToUpper(start), strings.ToUpper(stop)
	if !strings.Contains("ABCD", start) || len(start) != 1 || !strings.Contains("ABCD", stop) || len(stop) != 1 {
		return nil, "", errors.New("o início e o fim do Codabar são A, B, C ou D")
	}
	if data == "" {
		return nil, "", errors.New("o código Codabar está vazio")
	}
	for i := 0; i < len(data); i++ {
		c := data[i]
		if _, ok := codabarBits[c]; !ok || strings.IndexByte("ABCD", c) >= 0 {
			return nil, "", fmt.Errorf("o Codabar não aceita o caractere %q (aceita 0-9 - $ : / . +)", c)
		}
	}
	if len(data) > maxBarChars {
		return nil, "", errLongBars
	}
	narrow := mod
	wide := int(math.Round(float64(mod) * ratio))
	full := start + data + stop
	var out []int
	for i := 0; i < len(full); i++ {
		if i > 0 {
			out = append(out, narrow) // espaço estreito entre caracteres
		}
		for _, bit := range codabarBits[full[i]] {
			if bit == '1' {
				out = append(out, wide)
			} else {
				out = append(out, narrow)
			}
		}
	}
	return out, full, nil
}

// barsPx desenha barras e espaços com as larguras dadas em pontos (a primeira é barra).
func barsPx(widths []int, h int) graphic.Mono {
	total := 0
	for _, w := range widths {
		total += w
	}
	m := graphic.NewMono(total, h)
	x := 0
	for i, w := range widths {
		if i%2 == 0 {
			for dx := 0; dx < w; dx++ {
				for y := 0; y < h; y++ {
					m.Set(x+dx, y, true)
				}
			}
		}
		x += w
	}
	return m
}
