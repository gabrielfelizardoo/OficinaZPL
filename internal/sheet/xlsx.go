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

// readXLSX lê a PRIMEIRA aba da pasta de trabalho.
func readXLSX(data []byte) ([][]string, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, errNotXLSX
	}
	files := make(map[string]*zip.File, len(zr.File))
	for _, f := range zr.File {
		files[strings.TrimPrefix(f.Name, "/")] = f
	}
	if files["xl/workbook.xml"] == nil {
		return nil, errNotXLSX
	}

	sheetPath, date1904, err := firstSheetPath(files)
	if err != nil {
		return nil, err
	}
	shared, err := readSharedStrings(files["xl/sharedStrings.xml"])
	if err != nil {
		return nil, err
	}
	dateStyles, err := readDateStyles(files["xl/styles.xml"])
	if err != nil {
		return nil, err
	}
	f := files[sheetPath]
	if f == nil {
		return nil, fmt.Errorf("a primeira aba da planilha não foi encontrada no arquivo (%s)", sheetPath)
	}
	rc, err := openPart(f)
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	return parseSheet(rc, shared, dateStyles, date1904)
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

// firstSheetPath descobre o caminho da primeira aba usando
// xl/workbook.xml e xl/_rels/workbook.xml.rels.
func firstSheetPath(files map[string]*zip.File) (string, bool, error) {
	rc, err := openPart(files["xl/workbook.xml"])
	if err != nil {
		return "", false, err
	}
	defer rc.Close()

	var relID string
	date1904 := false
	dec := xml.NewDecoder(rc)
	for relID == "" {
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
			for _, a := range se.Attr {
				// r:id (namespace de relationships, transicional ou strict)
				if a.Name.Local == "id" && a.Name.Space != "" {
					relID = a.Value
				}
			}
			if relID == "" {
				return "", false, fmt.Errorf("a planilha está corrompida: aba sem identificador em workbook.xml")
			}
		}
	}
	if relID == "" {
		return "", false, fmt.Errorf("a planilha não tem nenhuma aba")
	}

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

// readDateStyles devolve, para cada índice de estilo de célula (atributo
// s), se o formato numérico é de data.
func readDateStyles(f *zip.File) ([]bool, error) {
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
	out := make([]bool, len(xfFmts))
	for i, id := range xfFmts {
		if id >= 14 && id <= 22 {
			out[i] = true
		} else if code, ok := custom[id]; ok {
			out[i] = isDateFormat(code)
		}
	}
	return out, nil
}

// isDateFormat diz se um formatCode personalizado representa data:
// ignora textos entre aspas, trechos entre colchetes ([Red], [$-416]) e
// caracteres escapados, e procura d, m ou y (m sem h/s, para não
// confundir com minutos em "h:mm").
func isDateFormat(code string) bool {
	// só a primeira seção (números positivos) interessa
	var b strings.Builder
	inQuote, inBracket, escape := false, false, false
	for _, r := range strings.ToLower(code) {
		switch {
		case escape:
			escape = false
		case inQuote:
			inQuote = r != '"'
		case inBracket:
			inBracket = r != ']'
		case r == '"':
			inQuote = true
		case r == '[':
			inBracket = true
		case r == '\\' || r == '_' || r == '*':
			escape = true
		case r == ';':
			goto done
		default:
			b.WriteRune(r)
		}
	}
done:
	s := b.String()
	if strings.ContainsAny(s, "dy") {
		return true
	}
	return strings.Contains(s, "m") && !strings.ContainsAny(s, "hs")
}

type cellState struct {
	col   int
	ref   string
	typ   string
	style int
	v     strings.Builder
	is    strings.Builder
}

// parseSheet lê as linhas da aba, colocando cada valor na coluna indicada
// pela referência da célula (ex.: "C7"), mesmo com células omitidas.
func parseSheet(r io.Reader, shared []string, dateStyles []bool, date1904 bool) ([][]string, error) {
	var (
		rows    [][]string
		row     []string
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
			return nil, xmlErr("aba da planilha", err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "row":
				row = nil
				lastCol = -1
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
				val := cellValue(&c, shared, dateStyles, date1904)
				if val == "" {
					continue
				}
				if cellTooLong(val) {
					return nil, errCellTooLong(c.ref)
				}
				if c.col >= len(row) {
					row = append(row, make([]string, c.col+1-len(row))...)
				}
				row[c.col] = val
			case "row":
				if countNonEmpty([][]string{row}) > 0 { // linhas vazias são descartadas
					rows = append(rows, row)
					if len(rows) > MaxRows+1 { // +1 do cabeçalho
						return nil, errTooManyRows()
					}
					if cells += len(row); cells > maxCells {
						return nil, errTooManyCells()
					}
				}
				row = nil
			}
		case xml.CharData:
			if inV {
				c.v.Write(t)
			} else if inT {
				c.is.Write(t)
			}
			if c.v.Len() > maxCellBytes || c.is.Len() > maxCellBytes {
				return nil, errCellTooLong(c.ref)
			}
		}
	}
	return rows, nil
}

func countNonEmpty(rows [][]string) int {
	n := 0
	for _, r := range rows {
		for _, v := range r {
			if strings.TrimSpace(v) != "" {
				n++
				break
			}
		}
	}
	return n
}

func cellValue(c *cellState, shared []string, dateStyles []bool, date1904 bool) string {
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
	// numérico ("n" ou sem tipo)
	v = strings.TrimSpace(v)
	if v == "" {
		return ""
	}
	if c.style >= 0 && c.style < len(dateStyles) && dateStyles[c.style] {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			if d, ok := serialToDate(f, date1904); ok {
				return d
			}
		}
	}
	return formatNumber(v)
}

// serialToDate converte o número serial do Excel em "dd/mm/aaaa".
func serialToDate(serial float64, date1904 bool) (string, bool) {
	if serial < 0 || serial > 2958465 { // 31/12/9999
		return "", false
	}
	days := int(serial)
	var base time.Time
	switch {
	case date1904:
		base = time.Date(1904, 1, 1, 0, 0, 0, 0, time.UTC)
	case days < 60:
		// antes do falso 29/02/1900 do Excel
		base = time.Date(1899, 12, 31, 0, 0, 0, 0, time.UTC)
	default:
		base = time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)
	}
	if days == 0 && !date1904 {
		return "", false // só hora, sem data
	}
	return base.AddDate(0, 0, days).Format("02/01/2006"), true
}

// formatNumber devolve o número como texto simples: expande notação
// científica (7.891000315507E12 → 7891000315507, para EANs), arredonda
// ruído de ponto flutuante a 15 dígitos (como o Excel exibe) e remove
// zeros finais (12.0 → 12).
func formatNumber(v string) string {
	if isPlainInteger(v) {
		return v
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return v
	}
	return trimZeros(expandExponent(strconv.FormatFloat(f, 'g', 15, 64)))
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
