package sheet

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"path"
	"sort"
	"strconv"
	"strings"
	"time"
)

// maxXMLPart limita o tamanho descompactado de cada parte do XLSX, para
// que um arquivo pequeno não exploda em gigabytes de memória. A aba é lida aos
// poucos; da tabela de textos compartilhados fica na memória no máximo
// maxSharedBytes, e dos estilos no máximo maxStyles formatos.
const (
	maxXMLPart     = 256 << 20
	maxSharedBytes = 64 << 20
	maxStyles      = 65536 // o Excel aceita até 64 mil formatos de célula
)

// maxCellBytes interrompe a leitura de uma célula muito antes de ela ocupar memória
// demais (cada caractere tem no máximo 4 bytes); o limite exato é conferido depois.
const maxCellBytes = 4 * maxCellLen

var errNotXLSX = errors.New("o arquivo não é uma planilha .xlsx válida (talvez esteja corrompido ou seja outro formato com extensão trocada)")

// readXLSX lê a PRIMEIRA aba visível da pasta de trabalho.
func readXLSX(data []byte) (rawSheet, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return rawSheet{}, errNotXLSX
	}
	files := make(map[string]*zip.File, len(zr.File))
	for _, f := range zr.File {
		files[strings.TrimPrefix(f.Name, "/")] = f
	}
	if files["xl/workbook.xml"] == nil {
		return rawSheet{}, errNotXLSX
	}

	sheetPath, date1904, err := firstSheetPath(files)
	if err != nil {
		return rawSheet{}, err
	}
	shared, err := readSharedStrings(files["xl/sharedStrings.xml"])
	if err != nil {
		return rawSheet{}, err
	}
	formats, err := readFormats(files["xl/styles.xml"])
	if err != nil {
		return rawSheet{}, err
	}
	f := files[sheetPath]
	if f == nil {
		return rawSheet{}, fmt.Errorf("a primeira aba da planilha não foi encontrada no arquivo (%s)", sheetPath)
	}
	rc, err := openPart(f)
	if err != nil {
		return rawSheet{}, err
	}
	defer rc.Close()
	return parseSheet(rc, shared, formats, date1904)
}

func openPart(f *zip.File) (io.ReadCloser, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, fmt.Errorf("não foi possível ler %s dentro do .xlsx: %w", f.Name, err)
	}
	return struct {
		io.Reader
		io.Closer
	}{io.LimitReader(rc, maxXMLPart), rc}, nil
}

func xmlErr(part string, err error) error {
	return fmt.Errorf("a planilha está corrompida (erro em %s): %v", part, err)
}

// firstSheetPath descobre o caminho da primeira aba visível usando xl/workbook.xml e
// xl/_rels/workbook.xml.rels. Abas escondidas (state="hidden" ou "veryHidden") são puladas.
func firstSheetPath(files map[string]*zip.File) (string, bool, error) {
	rc, err := openPart(files["xl/workbook.xml"])
	if err != nil {
		return "", false, err
	}
	defer rc.Close()

	var visible []string // r:id das abas visíveis, na ordem
	total := 0
	date1904 := false
	dec := xml.NewDecoder(rc)
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return "", false, xmlErr("workbook.xml", err)
		}
		se, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		switch se.Name.Local {
		case "workbookPr":
			for _, a := range se.Attr {
				if a.Name.Local == "date1904" && (a.Value == "1" || a.Value == "true") {
					date1904 = true
				}
			}
		case "sheet":
			total++
			relID, state := "", ""
			for _, a := range se.Attr {
				switch {
				case a.Name.Local == "id" && a.Name.Space != "": // r:id (transicional ou strict)
					relID = a.Value
				case a.Name.Local == "state":
					state = a.Value
				}
			}
			if relID == "" {
				return "", false, fmt.Errorf("a planilha está corrompida: aba sem identificador em workbook.xml")
			}
			if state != "hidden" && state != "veryHidden" {
				visible = append(visible, relID)
			}
		}
	}
	if total == 0 {
		return "", false, fmt.Errorf("a planilha não tem nenhuma aba")
	}
	if len(visible) == 0 {
		return "", false, fmt.Errorf("todas as abas da planilha estão escondidas; mostre uma aba no Excel e salve o arquivo de novo")
	}
	relID := visible[0]

	fallback := func() (string, bool, error) {
		// Sem rels legíveis: usa a primeira worksheet em ordem alfabética.
		var names []string
		for name := range files {
			if strings.HasPrefix(name, "xl/worksheets/") && strings.HasSuffix(name, ".xml") {
				names = append(names, name)
			}
		}
		if len(names) == 0 {
			return "", false, fmt.Errorf("a planilha não tem nenhuma aba")
		}
		sort.Strings(names)
		return names[0], date1904, nil
	}

	relsFile := files["xl/_rels/workbook.xml.rels"]
	if relsFile == nil {
		return fallback()
	}
	rr, err := openPart(relsFile)
	if err != nil {
		return "", false, err
	}
	defer rr.Close()
	var rels struct {
		Rel []struct {
			ID     string `xml:"Id,attr"`
			Target string `xml:"Target,attr"`
		} `xml:"Relationship"`
	}
	if err := xml.NewDecoder(rr).Decode(&rels); err != nil {
		return "", false, xmlErr("workbook.xml.rels", err)
	}
	for _, r := range rels.Rel {
		if r.ID != relID {
			continue
		}
		t := strings.ReplaceAll(r.Target, "\\", "/")
		if strings.HasPrefix(t, "/") {
			t = path.Clean(strings.TrimPrefix(t, "/"))
		} else {
			t = path.Clean(path.Join("xl", t))
		}
		return t, date1904, nil
	}
	return fallback()
}

// readSharedStrings lê a tabela de textos compartilhados, juntando os
// trechos de rich text (<r><t>) e ignorando a fonética (<rPh>).
func readSharedStrings(f *zip.File) ([]string, error) {
	if f == nil {
		return nil, nil
	}
	rc, err := openPart(f)
	if err != nil {
		return nil, err
	}
	defer rc.Close()

	var (
		out   []string
		cur   strings.Builder
		inSI  bool
		inT   bool
		rph   int
		total int
	)
	dec := xml.NewDecoder(rc)
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, xmlErr("sharedStrings.xml", err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "si":
				inSI = true
				cur.Reset()
			case "rPh":
				rph++
			case "t":
				inT = inSI && rph == 0
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "si":
				if cellTooLong(cur.String()) {
					return nil, errCellTooLong(fmt.Sprintf("com o texto %q…", truncate(cur.String(), 20)))
				}
				out = append(out, cur.String())
				inSI = false
				if total += cur.Len(); total > maxSharedBytes || len(out) > maxCells {
					return nil, errTooManyCells()
				}
			case "rPh":
				rph--
			case "t":
				inT = false
			}
		case xml.CharData:
			if inT {
				if cur.Len()+len(t) > maxCellBytes {
					return nil, errCellTooLong(fmt.Sprintf("com o texto %q…", truncate(cur.String(), 20)))
				}
				cur.Write(t)
			}
		}
	}
	return out, nil
}

// truncate corta s em n caracteres, para mostrar numa mensagem.
func truncate(s string, n int) string {
	for i := range s {
		if n == 0 {
			return s[:i]
		}
		n--
	}
	return s
}

// readFormats devolve o código de formato numérico de cada estilo de célula (atributo s):
// o do styles.xml, ou o embutido do Excel, ou General.
func readFormats(f *zip.File) ([]string, error) {
	if f == nil {
		return nil, nil
	}
	rc, err := openPart(f)
	if err != nil {
		return nil, err
	}
	defer rc.Close()

	custom := map[int]string{}
	var xfFmts []int
	inCellXfs := false
	dec := xml.NewDecoder(rc)
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, xmlErr("styles.xml", err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "numFmt":
				id, code := -1, ""
				for _, a := range t.Attr {
					switch a.Name.Local {
					case "numFmtId":
						id, _ = strconv.Atoi(a.Value)
					case "formatCode":
						code = a.Value
					}
				}
				if id >= 0 && len(custom) < maxStyles {
					custom[id] = code
				}
			case "cellXfs":
				inCellXfs = true
			case "xf":
				if inCellXfs && len(xfFmts) < maxStyles {
					id := 0
					for _, a := range t.Attr {
						if a.Name.Local == "numFmtId" {
							id, _ = strconv.Atoi(a.Value)
						}
					}
					xfFmts = append(xfFmts, id)
				}
			}
		case xml.EndElement:
			if t.Name.Local == "cellXfs" {
				inCellXfs = false
			}
		}
	}
	out := make([]string, len(xfFmts))
	for i, id := range xfFmts {
		if code, ok := custom[id]; ok {
			out[i] = code
		} else if code, ok := builtinFormats[id]; ok {
			out[i] = code
		} else {
			out[i] = "General"
		}
	}
	return out, nil
}

type cellState struct {
	col   int
	ref   string
	typ   string
	style int
	v     strings.Builder
	is    strings.Builder
}

// parseSheet lê as linhas da aba, colocando cada valor na coluna indicada pela referência
// da célula (ex.: "C7"), mesmo com células omitidas. Linhas escondidas ou filtradas ficam
// de fora e são contadas. Só as células preenchidas são guardadas.
func parseSheet(r io.Reader, shared []string, formats []string, date1904 bool) (rawSheet, error) {
	var (
		out     rawSheet
		row     []rawCell
		rowNum  int // número da linha atual (atributo r; sem ele, a anterior + 1)
		hidden  bool
		lastCol = -1
		c       cellState
		inCell  bool
		inV     bool
		inIs    bool
		inT     bool
		rph     int
		cells   int
	)
	dec := xml.NewDecoder(r)
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return rawSheet{}, xmlErr("aba da planilha", err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "row":
				row = nil
				lastCol = -1
				hidden = false
				rowNum++
				for _, a := range t.Attr {
					switch a.Name.Local {
					case "r":
						if n, err := strconv.Atoi(a.Value); err == nil {
							rowNum = n
						}
					case "hidden":
						hidden = a.Value == "1" || a.Value == "true"
					}
				}
			case "c":
				inCell = true
				c.col, c.ref, c.typ, c.style = lastCol+1, "", "", 0
				c.v.Reset()
				c.is.Reset()
				for _, a := range t.Attr {
					switch a.Name.Local {
					case "r":
						c.ref = a.Value
						if col, ok := colIndex(a.Value); ok {
							c.col = col
						}
					case "t":
						c.typ = a.Value
					case "s":
						c.style, _ = strconv.Atoi(a.Value)
					}
				}
			case "v":
				inV = inCell
			case "is":
				inIs = inCell
			case "rPh":
				rph++
			case "t":
				inT = inIs && rph == 0
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "v":
				inV = false
			case "is":
				inIs = false
			case "rPh":
				rph--
			case "t":
				inT = false
			case "c":
				inCell = false
				lastCol = c.col
				if c.col >= maxCols {
					continue // célula perdida lá à direita: ignorada
				}
				val := cellValue(&c, shared, formats, date1904)
				if cellTooLong(val) {
					return rawSheet{}, errCellTooLong(c.ref)
				}
				if val = strings.TrimSpace(val); val != "" {
					row = append(row, rawCell{col: c.col, v: val})
				}
			case "row":
				if len(row) == 0 {
					break // linha vazia é descartada
				}
				if hidden {
					out.hidden++
					break
				}
				out.rows = append(out.rows, rawRow{line: rowNum, cells: row})
				if len(out.rows) > MaxRows+1 { // +1 do cabeçalho
					return rawSheet{}, errTooManyRows()
				}
				if cells += len(row); cells > maxCells {
					return rawSheet{}, errTooManyCells()
				}
			}
		case xml.CharData:
			if inV {
				c.v.Write(t)
			} else if inT {
				c.is.Write(t)
			}
			if c.v.Len() > maxCellBytes || c.is.Len() > maxCellBytes {
				return rawSheet{}, errCellTooLong(c.ref)
			}
		}
	}
	return out, nil
}

func cellValue(c *cellState, shared []string, formats []string, date1904 bool) string {
	v := c.v.String()
	switch c.typ {
	case "s":
		i, err := strconv.Atoi(strings.TrimSpace(v))
		if err != nil || i < 0 || i >= len(shared) {
			return ""
		}
		return shared[i]
	case "inlineStr":
		if c.is.Len() > 0 {
			return c.is.String()
		}
		return v
	case "str", "e":
		return v
	case "b":
		switch strings.TrimSpace(v) {
		case "1", "true":
			return "VERDADEIRO"
		case "0", "false":
			return "FALSO"
		}
		return v
	case "d":
		// data ISO 8601 (raro; gerado por algumas ferramentas)
		for _, layout := range []string{"2006-01-02T15:04:05Z", "2006-01-02T15:04:05", "2006-01-02"} {
			if tm, err := time.Parse(layout, strings.TrimSpace(v)); err == nil {
				return tm.Format("02/01/2006")
			}
		}
		return v
	}
	// numérico ("n" ou sem tipo): o formato da célula (atributo s) decide como sai
	v = strings.TrimSpace(v)
	if v == "" {
		return ""
	}
	code := "General"
	if c.style >= 0 && c.style < len(formats) {
		code = formats[c.style]
	}
	return formatCell(v, code, date1904)
}

// formatNumber devolve o número como texto no padrão brasileiro (General): expande
// notação científica (7.891000315507E12 → 7891000315507, para EANs), arredonda ruído de
// ponto flutuante a 15 dígitos (como o Excel exibe), tira zeros finais (12.0 → 12) e usa
// vírgula decimal (39.9 → 39,9).
func formatNumber(v string) string {
	if isPlainInteger(v) {
		return v
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return v
	}
	s := trimZeros(expandExponent(strconv.FormatFloat(f, 'g', 15, 64)))
	return strings.ReplaceAll(s, ".", ",")
}

func isPlainInteger(s string) bool {
	s = strings.TrimPrefix(s, "-")
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// expandExponent reescreve "1.5e+03" como "1500" sem passar por float,
// evitando qualquer perda de dígitos.
func expandExponent(s string) string {
	i := strings.IndexAny(s, "eE")
	if i < 0 {
		return s
	}
	mant, expStr := s[:i], s[i+1:]
	exp, err := strconv.Atoi(expStr)
	if err != nil {
		return s
	}
	sign := ""
	if strings.HasPrefix(mant, "-") {
		sign, mant = "-", mant[1:]
	} else {
		mant = strings.TrimPrefix(mant, "+")
	}
	intPart, frac, _ := strings.Cut(mant, ".")
	digits := intPart + frac
	point := len(intPart) + exp // posição da vírgula decimal em digits
	switch {
	case point <= 0:
		digits = "0." + strings.Repeat("0", -point) + digits
	case point >= len(digits):
		digits += strings.Repeat("0", point-len(digits))
	default:
		digits = digits[:point] + "." + digits[point:]
	}
	digits = strings.TrimLeft(digits, "0")
	if digits == "" || digits[0] == '.' {
		digits = "0" + digits
	}
	return sign + digits
}

func trimZeros(s string) string {
	if !strings.Contains(s, ".") {
		return s
	}
	s = strings.TrimRight(s, "0")
	s = strings.TrimSuffix(s, ".")
	if s == "-0" || s == "" {
		return "0"
	}
	return s
}

// colIndex converte uma referência como "C7" (ou "AA12") no índice da
// coluna, começando em 0.
func colIndex(ref string) (int, bool) {
	col := 0
	n := 0
	for _, r := range ref {
		switch {
		case r >= 'A' && r <= 'Z':
			col = col*26 + int(r-'A'+1)
		case r >= 'a' && r <= 'z':
			col = col*26 + int(r-'a'+1)
		default:
			if n == 0 {
				return 0, false
			}
			return col - 1, true
		}
		n++
		if col > maxCols {
			return maxCols, true
		}
	}
	if n == 0 {
		return 0, false
	}
	return col - 1, true
}
