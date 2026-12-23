// Package sheet lê planilhas de produtos (CSV/TXT/TSV e XLSX) para
// impressão de etiquetas em lote. Usa somente a biblioteca padrão.
//
// O resultado é sempre uma Table: uma linha de cabeçalho (a primeira linha
// não vazia da planilha) e as linhas de dados, todas com o mesmo número de
// colunas do cabeçalho.
package sheet

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	// MaxRows é o número máximo de linhas de dados (sem contar o cabeçalho).
	MaxRows = 50000
	// MaxFileSize é o tamanho máximo do arquivo, em bytes (20 MB).
	MaxFileSize = 20 << 20
	// maxCols limita as colunas lidas: planilhas de etiquetas têm poucas, e cada linha é
	// completada até a última coluna. Num .xlsx, as células além disso são ignoradas (é
	// comum sobrar algo perdido lá na coluna XFD); num CSV, a planilha é recusada.
	maxCols = 1000
	// maxCellLen é o maior texto de uma célula, em caracteres (o mesmo limite do Excel).
	maxCellLen = 32767
	// MaxQuantity é o máximo de etiquetas de uma linha (coluna de quantidade).
	MaxQuantity = 10000
	// MaxLabels é o máximo de etiquetas de uma planilha inteira, somando as quantidades.
	MaxLabels = 100000
)

// maxCells limita as células guardadas (linhas × colunas, com as linhas curtas já
// completadas): 5 milhões ocupam perto de 100 MB. É variável só para os testes.
var maxCells = 5_000_000

func errTooManyCells() error {
	return fmt.Errorf("a planilha tem células demais (mais de %d milhões); apague as colunas que não serão usadas ou divida o arquivo", maxCells/1_000_000)
}

func errCellTooLong(where string) error {
	if where == "" {
		return fmt.Errorf("uma célula da planilha tem mais de %d caracteres", maxCellLen)
	}
	return fmt.Errorf("a célula %s tem mais de %d caracteres", where, maxCellLen)
}

// cellTooLong diz se o texto passa de maxCellLen caracteres.
func cellTooLong(s string) bool {
	return len(s) > maxCellLen && utf8.RuneCountInString(s) > maxCellLen
}

// Table é o conteúdo de uma planilha já com cabeçalho separado.
type Table struct {
	Headers []string
	Rows    [][]string
	// Lines é o número da linha na planilha de cada Rows[i] (use Line).
	Lines []int
	// Hidden é quantas linhas com conteúdo estavam escondidas ou filtradas no Excel (não entraram).
	Hidden int
}

// rawCell é uma célula preenchida: a coluna (a partir de 0) e o texto sem espaços das pontas.
type rawCell struct {
	col int
	v   string
}

// rawRow é uma linha preenchida e o número dela na planilha.
type rawRow struct {
	line  int
	cells []rawCell
}

// rawSheet são as linhas lidas de um arquivo, antes de virarem Table.
type rawSheet struct {
	rows   []rawRow
	hidden int
}

// Line devolve o número da linha na planilha de Rows[i] (a do cabeçalho é a 1).
func (t *Table) Line(i int) int {
	if i >= 0 && i < len(t.Lines) {
		return t.Lines[i]
	}
	return i + 2
}

// Read abre o arquivo em path e o interpreta conforme a extensão.
func Read(path string) (*Table, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("não foi possível abrir a planilha: %w", err)
	}
	if info.IsDir() {
		return nil, fmt.Errorf("o caminho %q é uma pasta, não uma planilha", path)
	}
	if info.Size() > MaxFileSize {
		return nil, errTooBig(info.Size())
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("não foi possível ler a planilha: %w", err)
	}
	return Parse(data, filepath.Base(path))
}

// Parse interpreta o conteúdo de uma planilha já carregada em memória.
// filename é usado apenas para descobrir o formato pela extensão.
func Parse(data []byte, filename string) (*Table, error) {
	if len(data) > MaxFileSize {
		return nil, errTooBig(int64(len(data)))
	}
	ext := strings.ToLower(filepath.Ext(filename))
	var (
		rs  rawSheet
		err error
	)
	switch ext {
	case ".csv", ".txt", ".tsv":
		rs, err = readCSV(data)
	case ".xlsx", ".xlsm":
		rs, err = readXLSX(data)
	case ".xls":
		return nil, fmt.Errorf("o formato .xls (Excel 97-2003) não é suportado; abra no Excel e use \"Salvar como\" .xlsx ou .csv")
	case ".ods":
		return nil, fmt.Errorf("o formato .ods não é suportado; salve a planilha como .xlsx ou .csv")
	case "":
		return nil, fmt.Errorf("o arquivo não tem extensão; use uma planilha .xlsx, .csv, .txt ou .tsv")
	default:
		return nil, fmt.Errorf("formato %q não suportado; use uma planilha .xlsx, .csv, .txt ou .tsv", ext)
	}
	if err != nil {
		return nil, err
	}
	return buildTable(rs)
}

func errTooBig(size int64) error {
	return fmt.Errorf("a planilha tem %.1f MB; o limite é %d MB", float64(size)/(1<<20), MaxFileSize>>20)
}

func errTooManyRows() error {
	return fmt.Errorf("a planilha tem mais de %d linhas; divida o arquivo em partes menores", MaxRows)
}

// buildTable monta a Table: a primeira linha com conteúdo é o cabeçalho. Se a tabela passar
// do limite, colunas depois do último cabeçalho com no máximo 1 célula preenchida são
// descartadas: costuma ser uma célula perdida lá no canto da planilha.
func buildTable(rs rawSheet) (*Table, error) {
	rows := rs.rows
	if len(rows) == 0 {
		return nil, fmt.Errorf("a planilha está vazia")
	}
	if len(rows)-1 > MaxRows {
		return nil, errTooManyRows()
	}
	hdr := rows[0].cells
	hdrCols := 0
	for _, c := range hdr {
		if c.col+1 > hdrCols {
			hdrCols = c.col + 1
		}
	}
	// quantas células cada coluna sem cabeçalho tem nas linhas de dados
	count := map[int]int{}
	for _, r := range rows[1:] {
		for _, c := range r.cells {
			if c.col >= hdrCols {
				count[c.col]++
			}
		}
	}
	least := 1 // células que uma coluna sem cabeçalho precisa ter para entrar
	keep := func(col int) bool { return col < hdrCols || count[col] >= least }
	widthNow := func() int {
		w := hdrCols
		for col := range count {
			if keep(col) && col+1 > w {
				w = col + 1
			}
		}
		return w
	}
	width := widthNow()
	if width*(len(rows)-1) > maxCells {
		least = 2
		width = widthNow()
	}
	if width*(len(rows)-1) > maxCells {
		return nil, errTooManyCells()
	}

	names := make([]string, width)
	for _, c := range hdr {
		names[c.col] = c.v
	}
	t := &Table{
		Headers: make([]string, width),
		Rows:    make([][]string, 0, len(rows)-1),
		Lines:   make([]int, 0, len(rows)-1),
		Hidden:  rs.hidden,
	}
	used := make(map[string]bool, width)
	for i := 0; i < width; i++ {
		h := names[i]
		if h == "" {
			h = "Coluna " + strconv.Itoa(i+1)
		}
		name := h
		for n := 2; used[name]; n++ {
			name = h + " (" + strconv.Itoa(n) + ")"
		}
		used[name] = true
		t.Headers[i] = name
	}
	for _, r := range rows[1:] {
		row := make([]string, width)
		for _, c := range r.cells {
			if c.col < width && keep(c.col) {
				row[c.col] = c.v
			}
		}
		t.Rows = append(t.Rows, row)
		t.Lines = append(t.Lines, r.line)
	}
	return t, nil
}

// Quantity lê a quantidade de uma célula: "3", " 12 ", "+3", "2 un", "3,0" e "3,00" valem
// o número; "1.000", "1.000,00" e "1 000" valem mil (ponto e espaço são milhar). Vazio, 0 e
// negativo valem 0 (a linha não é impressa). Fração diferente de zero, texto que não
// começa com número, datas ("12/05/2026") e valores acima de MaxQuantity devolvem erro.
// "1,000" também: pode ser mil (em inglês) ou um, e adivinhar imprimiria errado.
func Quantity(cell string) (int, error) {
	orig := strings.TrimSpace(cell)
	s := strings.TrimSpace(strings.ReplaceAll(cell, "\u202f", " "))
	if s == "" || s == "-" { // o "-" é como o Excel mostra zero em algumas planilhas
		return 0, nil
	}
	neg := false
	switch s[0] {
	case '+':
		s = s[1:]
	case '-':
		neg, s = true, s[1:]
	}
	rs := []rune(s)
	if len(rs) == 0 || !isDigit(rs[0]) {
		return 0, fmt.Errorf("não entendi a quantidade %q; escreva só o número", orig)
	}
	var digits strings.Builder
	i := 0
	for ; i < len(rs) && isDigit(rs[i]); i++ {
		digits.WriteRune(rs[i])
	}
	// grupos de milhar: só depois de um primeiro grupo de até 3 algarismos
	if digits.Len() <= 3 {
		for i < len(rs) && isThousandSep(rs[i]) && groupAt(rs, i) {
			digits.WriteString(string(rs[i+1 : i+4]))
			i += 4
		}
	}
	// parte decimal: só conta se tiver algarismo diferente de zero
	fraction, ambiguous := false, false
	if i+1 < len(rs) && (rs[i] == ',' || rs[i] == '.') && isDigit(rs[i+1]) {
		ambiguous = rs[i] == ',' && groupAt(rs, i)
		for i++; i < len(rs) && isDigit(rs[i]); i++ {
			if rs[i] != '0' {
				fraction = true
			}
		}
	}
	n := 0
	for _, d := range digits.String() {
		if n <= MaxQuantity { // para de crescer quando já passou do máximo
			n = n*10 + int(d-'0')
		}
	}
	if i < len(rs) && !unicode.IsLetter(rs[i]) && !unicode.IsSpace(rs[i]) { // "2 un" e "3x" valem
		return 0, fmt.Errorf("não entendi a quantidade %q; escreva só o número", orig)
	}
	if neg {
		return 0, nil
	}
	if ambiguous && !fraction {
		return 0, fmt.Errorf("não sei se a quantidade %q é mil ou um; escreva sem vírgula", orig)
	}
	if n > MaxQuantity {
		return 0, fmt.Errorf("a quantidade %q passa do máximo de %d etiquetas por linha", orig, MaxQuantity)
	}
	if fraction {
		return 0, fmt.Errorf("a quantidade %q não é um número inteiro", orig)
	}
	return n, nil
}

func isDigit(r rune) bool { return r >= '0' && r <= '9' }

// isThousandSep diz se o caractere pode separar milhar: ponto, espaço ou espaço sem quebra.
func isThousandSep(r rune) bool {
	return r == '.' || r == ' ' || r == '\u00a0' || r == '\u202f'
}

// groupAt diz se rs[i] separa milhar e vem seguido de exatamente 3 algarismos.
func groupAt(rs []rune, i int) bool {
	if i+3 >= len(rs) {
		return false
	}
	for _, r := range rs[i+1 : i+4] {
		if !isDigit(r) {
			return false
		}
	}
	return i+4 == len(rs) || !isDigit(rs[i+4])
}

// IsErrorValue diz se o texto é um erro de fórmula do Excel (#N/A, #DIV/0!, #VALOR! etc.).
func IsErrorValue(s string) bool {
	return errorValues[strings.ToUpper(strings.TrimSpace(s))]
}

var errorValues = map[string]bool{
	"#N/A": true, "#N/D": true, "#REF!": true, "#VALUE!": true, "#VALOR!": true,
	"#DIV/0!": true, "#NAME?": true, "#NOME?": true, "#NULL!": true, "#NUM!": true, "#NÚM!": true,
}

// Quantities devolve quantas etiquetas cada linha pede, pela coluna de quantidade
// ("" ou coluna que não existe: 1 por linha), conferindo o máximo por linha e no total.
func (t *Table) Quantities(column string) ([]int, error) {
	col := -1
	if column != "" {
		col = t.Column(column)
	}
	out := make([]int, len(t.Rows))
	total := 0
	for r, row := range t.Rows {
		out[r] = 1
		if col >= 0 {
			n, err := Quantity(row[col])
			if err != nil {
				return nil, fmt.Errorf("linha %d da planilha: %v", t.Line(r), err)
			}
			out[r] = n
		}
		total += out[r]
		if total > MaxLabels {
			return nil, fmt.Errorf("a planilha pede mais de %d etiquetas; divida em partes menores", MaxLabels)
		}
	}
	return out, nil
}

// Column devolve o índice da coluna chamada name: primeiro por nome
// exato, depois comparando NormalizeKey dos dois lados. Devolve -1 se não
// encontrar. Assim "{{codigo_ean}}" encontra a coluna "Código EAN".
func (t *Table) Column(name string) int {
	for i, h := range t.Headers {
		if h == name {
			return i
		}
	}
	key := NormalizeKey(name)
	if key == "" {
		return -1
	}
	for i, h := range t.Headers {
		if NormalizeKey(h) == key {
			return i
		}
	}
	return -1
}

// NormalizeKey transforma um texto em chave de variável: minúsculas, sem
// acentos, tudo que não for letra/dígito vira "_" (sem "_" repetidos nem
// nas pontas). Ex.: "Código EAN" → "codigo_ean".
func NormalizeKey(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	pendingSep := false
	for _, r := range strings.ToLower(s) {
		if f, ok := foldAccent[r]; ok {
			r = f
		} else if f, ok := foldAccent[unicode.ToLower(r)]; ok {
			r = f
		}
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			if pendingSep && b.Len() > 0 {
				b.WriteByte('_')
			}
			pendingSep = false
			b.WriteRune(r)
			continue
		}
		pendingSep = true
	}
	return b.String()
}

// foldAccent mapeia letras acentuadas (minúsculas) para a letra base.
var foldAccent = map[rune]rune{
	'á': 'a', 'à': 'a', 'â': 'a', 'ã': 'a', 'ä': 'a', 'å': 'a', 'ª': 'a',
	'é': 'e', 'è': 'e', 'ê': 'e', 'ë': 'e',
	'í': 'i', 'ì': 'i', 'î': 'i', 'ï': 'i',
	'ó': 'o', 'ò': 'o', 'ô': 'o', 'õ': 'o', 'ö': 'o', 'ø': 'o', 'º': 'o', '°': 'o',
	'ú': 'u', 'ù': 'u', 'û': 'u', 'ü': 'u',
	'ç': 'c', 'ñ': 'n', 'ý': 'y', 'ÿ': 'y',
}
