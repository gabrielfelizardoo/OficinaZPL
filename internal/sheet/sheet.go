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
		raw [][]string
		err error
	)
	switch ext {
	case ".csv", ".txt", ".tsv":
		raw, err = readCSV(data)
	case ".xlsx", ".xlsm":
		raw, err = readXLSX(data)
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
	return buildTable(raw)
}

func errTooBig(size int64) error {
	return fmt.Errorf("a planilha tem %.1f MB; o limite é %d MB", float64(size)/(1<<20), MaxFileSize>>20)
}

func errTooManyRows() error {
	return fmt.Errorf("a planilha tem mais de %d linhas; divida o arquivo em partes menores", MaxRows)
}

// buildTable separa o cabeçalho, descarta linhas vazias, normaliza a
// largura das linhas e trata cabeçalhos vazios ou repetidos.
func buildTable(raw [][]string) (*Table, error) {
	var rows [][]string
	width := 0
	for _, r := range raw {
		last := -1
		for i := range r {
			r[i] = strings.TrimSpace(r[i])
			if r[i] != "" {
				last = i
			}
		}
		if last < 0 {
			continue // linha totalmente vazia
		}
		r = r[:last+1]
		if len(r) > width {
			width = len(r)
		}
		rows = append(rows, r)
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("a planilha está vazia")
	}
	if len(rows)-1 > MaxRows {
		return nil, errTooManyRows()
	}
	if width*(len(rows)-1) > maxCells {
		return nil, errTooManyCells()
	}

	t := &Table{Headers: make([]string, width), Rows: make([][]string, 0, len(rows)-1)}
	used := make(map[string]bool, width)
	for i := 0; i < width; i++ {
		h := ""
		if i < len(rows[0]) {
			h = rows[0][i]
		}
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
		if len(r) < width {
			r = append(r, make([]string, width-len(r))...)
		}
		t.Rows = append(t.Rows, r[:width:width])
	}
	return t, nil
}

// Quantity lê a quantidade de uma célula ("3", " 12 ", "3,0", "2 un"): só os algarismos
// do começo contam. Vazio, texto ou número negativo valem 0 (a linha não é impressa).
// Acima de MaxQuantity devolve erro.
func Quantity(cell string) (int, error) {
	s := strings.TrimSpace(cell)
	s = strings.TrimPrefix(s, "+")
	if strings.HasPrefix(s, "-") {
		return 0, nil
	}
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			break
		}
		n = n*10 + int(r-'0')
		if n > MaxQuantity {
			return 0, fmt.Errorf("a quantidade %q passa do máximo de %d etiquetas por linha", strings.TrimSpace(cell), MaxQuantity)
		}
	}
	return n, nil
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
				return nil, fmt.Errorf("linha %d da planilha: %v", r+2, err)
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
