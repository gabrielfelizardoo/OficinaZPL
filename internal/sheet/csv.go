package sheet

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// readCSV decodifica o texto (UTF-8, UTF-16 com BOM ou Windows-1252), detecta o separador
// e devolve as linhas com conteúdo. Uma primeira linha "sep=;" (gravada pelo Excel) define
// o separador e é descartada, mas continua contando nas linhas.
func readCSV(data []byte) (rawSheet, error) {
	text := decodeText(data)
	delim := detectDelimiter(text)
	sepLine := false
	if d, ok := sepDelimiter(text); ok {
		delim, sepLine = d, true
	}
	// O leitor de CSV monta a linha inteira antes de devolver: uma linha com milhões de
	// separadores ocuparia centenas de MB. As colunas são contadas antes.
	if err := checkColumns(text, delim); err != nil {
		return rawSheet{}, err
	}

	r := csv.NewReader(strings.NewReader(text))
	r.Comma = delim
	r.LazyQuotes = true
	r.FieldsPerRecord = -1
	if sepLine {
		if _, err := r.Read(); err != nil {
			return rawSheet{}, fmt.Errorf("erro ao ler o CSV: %w", err)
		}
	}

	var out rawSheet
	cells := 0
	for {
		rec, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			var pe *csv.ParseError
			if errors.As(err, &pe) {
				return rawSheet{}, fmt.Errorf("erro ao ler o CSV na linha %d: %v", pe.Line, pe.Err)
			}
			return rawSheet{}, fmt.Errorf("erro ao ler o CSV: %w", err)
		}
		line, _ := r.FieldPos(0)
		var row []rawCell
		for i, f := range rec {
			if cellTooLong(f) {
				fl, _ := r.FieldPos(i)
				return rawSheet{}, errCellTooLong(fmt.Sprintf("da linha %d", fl))
			}
			if v := csvValue(f); v != "" {
				row = append(row, rawCell{col: i, v: v})
			}
		}
		if len(row) == 0 {
			continue // linha vazia
		}
		if cells += len(row); cells > maxCells {
			return rawSheet{}, errTooManyCells()
		}
		out.rows = append(out.rows, rawRow{line: line, cells: row})
		// +1 do cabeçalho
		if len(out.rows) > MaxRows+1 {
			return rawSheet{}, errTooManyRows()
		}
	}
	return out, nil
}

// sepDelimiter reconhece a primeira linha "sep=X" e devolve o separador X.
func sepDelimiter(text string) (rune, bool) {
	if !strings.HasPrefix(text, "sep=") {
		return 0, false
	}
	rest := text[len("sep="):]
	c, size := utf8.DecodeRuneInString(rest)
	if c == utf8.RuneError || c == '"' || c == '\r' || c == '\n' {
		return 0, false
	}
	after := rest[size:]
	if !strings.HasPrefix(after, "\n") && !strings.HasPrefix(after, "\r\n") {
		return 0, false
	}
	return c, true
}

// csvValue tira os espaços das pontas e o ="..." que o Excel grava para forçar texto
// (="0789" vira 0789).
func csvValue(f string) string {
	s := strings.TrimSpace(f)
	if len(s) >= 3 && strings.HasPrefix(s, `="`) && strings.HasSuffix(s, `"`) {
		s = s[2 : len(s)-1]
	}
	return strings.TrimSpace(s)
}

// checkColumns recusa o CSV com alguma linha de mais de maxCols colunas. Segue as mesmas
// regras de aspas do leitor (com LazyQuotes): aspas só abrem no começo do campo, "" é uma
// aspa dentro do texto e uma aspa solta no meio do texto entre aspas não fecha nada.
func checkColumns(text string, delim rune) error {
	cols, line := 1, 1
	fieldStart, inQuotes, quote := true, false, false
	for _, r := range text {
		if inQuotes {
			switch {
			case quote && r == '"': // "" dentro das aspas
				quote = false
				continue
			case quote && (r == delim || r == '\n' || r == '\r'):
				inQuotes, quote = false, false // fecha as aspas; r é tratado abaixo
			default:
				quote = r == '"'
				if r == '\n' {
					line++
				}
				continue
			}
		}
		switch {
		case r == delim:
			if cols++; cols > maxCols {
				return fmt.Errorf("a linha %d da planilha tem mais de %d colunas", line, maxCols)
			}
			fieldStart = true
			continue
		case r == '\n':
			cols, fieldStart = 1, true
			line++
			continue
		case r == '"' && fieldStart:
			inQuotes = true
		}
		fieldStart = false
	}
	return nil
}

// decodeText converte os bytes em string UTF-8, removendo BOM.
func decodeText(data []byte) string {
	switch {
	case bytes.HasPrefix(data, []byte{0xEF, 0xBB, 0xBF}):
		data = data[3:]
	case bytes.HasPrefix(data, []byte{0xFF, 0xFE}):
		return decodeUTF16(data[2:], false) // "Texto Unicode" do Excel
	case bytes.HasPrefix(data, []byte{0xFE, 0xFF}):
		return decodeUTF16(data[2:], true)
	}
	if utf8.Valid(data) {
		return string(data)
	}
	return decodeWindows1252(data)
}

func decodeUTF16(b []byte, bigEndian bool) string {
	u := make([]uint16, len(b)/2)
	for i := range u {
		if bigEndian {
			u[i] = uint16(b[2*i])<<8 | uint16(b[2*i+1])
		} else {
			u[i] = uint16(b[2*i+1])<<8 | uint16(b[2*i])
		}
	}
	return string(utf16.Decode(u))
}

// cp1252 cobre a faixa 0x80–0x9F, onde o Windows-1252 difere do Latin-1.
// Posições indefinidas ficam com o próprio código (como no Latin-1).
var cp1252 = [32]rune{
	0x20AC, 0x0081, 0x201A, 0x0192, 0x201E, 0x2026, 0x2020, 0x2021,
	0x02C6, 0x2030, 0x0160, 0x2039, 0x0152, 0x008D, 0x017D, 0x008F,
	0x0090, 0x2018, 0x2019, 0x201C, 0x201D, 0x2022, 0x2013, 0x2014,
	0x02DC, 0x2122, 0x0161, 0x203A, 0x0153, 0x009D, 0x017E, 0x0178,
}

func decodeWindows1252(data []byte) string {
	var b strings.Builder
	b.Grow(len(data) + len(data)/4)
	for _, c := range data {
		if c >= 0x80 && c <= 0x9F {
			b.WriteRune(cp1252[c-0x80])
		} else {
			b.WriteRune(rune(c)) // Latin-1
		}
	}
	return b.String()
}

// detectDelimiter escolhe entre ';', '\t' e ',' olhando as primeiras
// linhas (fora de aspas). Vence o separador que aparece na primeira linha
// e se repete com a mesma contagem no maior número de linhas.
func detectDelimiter(text string) rune {
	const maxLines = 20
	cands := []rune{';', '\t', ','}
	counts := make([][]int, len(cands))
	line := make([]int, len(cands))
	inQuotes, nonEmpty, lines := false, false, 0
	flush := func() {
		if nonEmpty {
			for i := range cands {
				counts[i] = append(counts[i], line[i])
			}
			lines++
		}
		clear(line)
		nonEmpty = false
	}
	for i, r := range text {
		if i > 256<<10 || lines >= maxLines {
			break
		}
		switch {
		case r == '"':
			inQuotes = !inQuotes
			nonEmpty = true
		case inQuotes:
		case r == '\n':
			flush()
		case r == '\r':
		default:
			nonEmpty = true
			for k, c := range cands {
				if r == c {
					line[k]++
				}
			}
		}
	}
	if lines < maxLines {
		flush()
	}

	best, bestScore, bestFirst := ',', -1, 0
	for k, c := range cands {
		if len(counts[k]) == 0 || counts[k][0] == 0 {
			continue
		}
		first := counts[k][0]
		score := 0
		for _, n := range counts[k] {
			if n == first {
				score++
			}
		}
		if score > bestScore || (score == bestScore && first > bestFirst) {
			best, bestScore, bestFirst = c, score, first
		}
	}
	return best
}
