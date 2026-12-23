package sheet

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func mustParse(t *testing.T, data []byte, name string) *Table {
	t.Helper()
	tb, err := Parse(data, name)
	if err != nil {
		t.Fatalf("Parse(%s): %v", name, err)
	}
	return tb
}

func eq(t *testing.T, what string, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s:\n got  %q\n want %q", what, got, want)
	}
}

func TestCSVSemicolonQuotesAccents(t *testing.T) {
	data := "SKU;Descrição;Código EAN;Preço\n" +
		"A1;\"Caneca; azul \"\"grande\"\"\";7891000315507;12,50\n" +
		"\n" +
		"B2;Pão de açúcar;7891000100103\n"
	tb := mustParse(t, []byte(data), "produtos.csv")
	eq(t, "headers", tb.Headers, []string{"SKU", "Descrição", "Código EAN", "Preço"})
	eq(t, "rows", tb.Rows, [][]string{
		{"A1", `Caneca; azul "grande"`, "7891000315507", "12,50"},
		{"B2", "Pão de açúcar", "7891000100103", ""},
	})
	if got := tb.Column("{{codigo_ean}}"); got != 2 {
		t.Errorf("Column(codigo_ean) = %d, want 2", got)
	}
	if got := tb.Column("Preço"); got != 3 {
		t.Errorf("Column(Preço) = %d, want 3", got)
	}
	if got := tb.Column("lote"); got != -1 {
		t.Errorf("Column(lote) = %d, want -1", got)
	}
}

func TestCSVWindows1252(t *testing.T) {
	// "Ação" em Windows-1252: A=0x41 ç=0xE7 ã=0xE3 o=0x6F; "–"=0x96, "€"=0x80
	data := []byte("Nome;Obs\nA\xe7\xe3o;10\x80 \x96 ok\n")
	tb := mustParse(t, data, "x.csv")
	eq(t, "rows", tb.Rows, [][]string{{"Ação", "10€ – ok"}})
}

func TestCSVBOMAndCRLF(t *testing.T) {
	data := []byte("\xEF\xBB\xBFSKU,Nome\r\n1,Ação\r\n")
	tb := mustParse(t, data, "x.csv")
	eq(t, "headers", tb.Headers, []string{"SKU", "Nome"})
	eq(t, "rows", tb.Rows, [][]string{{"1", "Ação"}})
}

func TestCSVTab(t *testing.T) {
	data := "SKU\tNome, completo\tQtd\nX\tCaixa, pequena\t3\n"
	tb := mustParse(t, []byte(data), "x.tsv")
	eq(t, "headers", tb.Headers, []string{"SKU", "Nome, completo", "Qtd"})
	eq(t, "rows", tb.Rows, [][]string{{"X", "Caixa, pequena", "3"}})
}

func TestCSVUTF16(t *testing.T) {
	// "Texto Unicode" do Excel: UTF-16LE com BOM, separado por tab
	s := "A\tB\nç\t1\n"
	b := []byte{0xFF, 0xFE}
	for _, r := range s {
		b = append(b, byte(r), byte(r>>8))
	}
	tb := mustParse(t, b, "x.txt")
	eq(t, "rows", tb.Rows, [][]string{{"ç", "1"}})
}

func TestHeaderDedupAndEmpty(t *testing.T) {
	data := "\n;;\nSKU; ;SKU;Nome;SKU\n1;2;3;4;5;6\n"
	tb := mustParse(t, []byte(data), "x.csv")
	eq(t, "headers", tb.Headers, []string{"SKU", "Coluna 2", "SKU (2)", "Nome", "SKU (3)", "Coluna 6"})
	eq(t, "rows", tb.Rows, [][]string{{"1", "2", "3", "4", "5", "6"}})
}

func TestNormalizeKey(t *testing.T) {
	cases := map[string]string{
		"Código EAN":       "codigo_ean",
		"  Preço (R$)  ":   "preco_r",
		"Nº do Lote":       "no_do_lote",
		"AÇÃO":             "acao",
		"{{codigo_ean}}":   "codigo_ean",
		"data-de-validade": "data_de_validade",
		"Qtd.":             "qtd",
		"___":              "",
		"SKU 123":          "sku_123",
	}
	for in, want := range cases {
		if got := NormalizeKey(in); got != want {
			t.Errorf("NormalizeKey(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestRowLimit(t *testing.T) {
	var b strings.Builder
	b.WriteString("SKU\n")
	for i := 0; i < MaxRows+1; i++ {
		b.WriteString("x\n")
	}
	_, err := Parse([]byte(b.String()), "x.csv")
	if err == nil || !strings.Contains(err.Error(), "50000") {
		t.Fatalf("esperava erro de limite de linhas, veio %v", err)
	}
	// exatamente no limite deve passar
	var ok strings.Builder
	ok.WriteString("SKU\n")
	for i := 0; i < MaxRows; i++ {
		ok.WriteString("x\n")
	}
	tb := mustParse(t, []byte(ok.String()), "x.csv")
	if len(tb.Rows) != MaxRows {
		t.Fatalf("rows = %d", len(tb.Rows))
	}
}

func TestUnsupportedAndRead(t *testing.T) {
	if _, err := Parse([]byte("x"), "a.xls"); err == nil || !strings.Contains(err.Error(), ".xls") {
		t.Errorf("xls: %v", err)
	}
	if _, err := Parse([]byte("x"), "a.pdf"); err == nil || !strings.Contains(err.Error(), "não suportado") {
		t.Errorf("pdf: %v", err)
	}
	if _, err := Parse([]byte("not a zip"), "a.xlsx"); err == nil {
		t.Errorf("xlsx inválido deveria falhar")
	}
	if _, err := Parse([]byte("\n\n"), "a.csv"); err == nil || !strings.Contains(err.Error(), "vazia") {
		t.Errorf("vazia: %v", err)
	}

	dir := t.TempDir()
	p := filepath.Join(dir, "Produtos.CSV")
	if err := os.WriteFile(p, []byte("a;b\n1;2\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	tb, err := Read(p)
	if err != nil {
		t.Fatal(err)
	}
	eq(t, "read rows", tb.Rows, [][]string{{"1", "2"}})
	if _, err := Read(filepath.Join(dir, "nao-existe.csv")); err == nil {
		t.Errorf("arquivo inexistente deveria falhar")
	}
}

// buildXLSX monta um .xlsx mínimo em memória.
func buildXLSX(t *testing.T, parts map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, body := range parts {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

const xmlHead = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n"

func testXLSXParts() map[string]string {
	return map[string]string{
		"[Content_Types].xml": xmlHead + `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"/>`,
		// A primeira aba ("Produtos") aponta para sheet2.xml via rId2,
		// para provar que os rels são respeitados.
		"xl/workbook.xml": xmlHead + `<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">
<workbookPr/>
<sheets><sheet name="Produtos" sheetId="1" r:id="rId2"/><sheet name="Outra" sheetId="2" r:id="rId1"/></sheets>
</workbook>`,
		"xl/_rels/workbook.xml.rels": xmlHead + `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/>
<Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="/xl/worksheets/sheet2.xml"/>
<Relationship Id="rId3" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/sharedStrings" Target="sharedStrings.xml"/>
</Relationships>`,
		"xl/sharedStrings.xml": xmlHead + `<sst xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" count="5" uniqueCount="5">
<si><t>SKU</t></si>
<si><r><rPr><b/></rPr><t xml:space="preserve">Nome do </t></r><r><t>Produto</t></r><rPh sb="0" eb="1"><t>IGNORAR</t></rPh></si>
<si><t>Código EAN</t></si>
<si><t>Caneca &amp; Copo</t></si>
<si><t>ERRADO</t></si>
</sst>`,
		"xl/styles.xml": xmlHead + `<styleSheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">
<numFmts count="2"><numFmt numFmtId="164" formatCode="dd/mm/yyyy;@"/><numFmt numFmtId="165" formatCode="[$R$-416]\ #,##0.00"/></numFmts>
<cellStyleXfs count="1"><xf numFmtId="14"/></cellStyleXfs>
<cellXfs count="4"><xf numFmtId="0"/><xf numFmtId="14" applyNumberFormat="1"/><xf numFmtId="164" applyNumberFormat="1"/><xf numFmtId="165" applyNumberFormat="1"/></cellXfs>
</styleSheet>`,
		"xl/worksheets/sheet1.xml": xmlHead + `<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData><row r="1"><c r="A1" t="s"><v>4</v></c></row></sheetData></worksheet>`,
		"xl/worksheets/sheet2.xml": xmlHead + `<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>
<row r="2">
  <c r="A2" t="s"><v>0</v></c>
  <c r="B2" t="s"><v>1</v></c>
  <c r="C2" t="s"><v>2</v></c>
  <c r="D2" t="inlineStr"><is><t>Validade</t></is></c>
  <c r="E2" t="inlineStr"><is><r><t>Qt</t></r><r><t>d</t></r></is></c>
  <c r="G2" t="inlineStr"><is><t>Ativo</t></is></c>
  <c r="H2" t="inlineStr"><is><t>Preço</t></is></c>
</row>
<row r="4">
  <c r="A4"><v>1001</v></c>
  <c r="C4"><v>7.891000315507E12</v></c>
  <c r="D4" s="1"><v>45658</v></c>
  <c r="E4"><v>5.0</v></c>
  <c r="G4" t="b"><v>1</v></c>
  <c r="H4" s="3"><v>12.300000000000001</v></c>
</row>
<row r="5">
  <c r="B5" t="s"><v>3</v></c>
  <c t="n"><v>7891000100103</v></c>
  <c r="D5" s="2"><v>45839.75</v></c>
  <c r="F5" t="str"><f>A1</f><v>calc</v></c>
  <c r="G5" t="b"><v>0</v></c>
</row>
<row r="6"><c r="A6" s="1"/></row>
</sheetData></worksheet>`,
	}
}

func TestXLSX(t *testing.T) {
	tb := mustParse(t, buildXLSX(t, testXLSXParts()), "planilha.xlsx")
	eq(t, "headers", tb.Headers, []string{"SKU", "Nome do Produto", "Código EAN", "Validade", "Qtd", "Coluna 6", "Ativo", "Preço"})
	eq(t, "rows", tb.Rows, [][]string{
		{"1001", "", "7891000315507", "01/01/2025", "5", "", "VERDADEIRO", "12,30"},
		{"", "Caneca & Copo", "7891000100103", "01/07/2025", "", "calc", "FALSO", ""},
	})
	if got := tb.Column("codigo_ean"); got != 2 {
		t.Errorf("Column(codigo_ean) = %d", got)
	}
}

func TestXLSXWithoutRelsAndSharedStrings(t *testing.T) {
	parts := map[string]string{
		"xl/workbook.xml": xmlHead + `<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><workbookPr date1904="1"/><sheets><sheet name="A" sheetId="1" r:id="rId1"/></sheets></workbook>`,
		"xl/styles.xml":   xmlHead + `<styleSheet><cellXfs><xf numFmtId="0"/><xf numFmtId="14"/></cellXfs></styleSheet>`,
		"xl/worksheets/sheet1.xml": xmlHead + `<worksheet><sheetData>
<row><c t="inlineStr"><is><t>Data</t></is></c><c t="inlineStr"><is><t>N</t></is></c></row>
<row><c s="1"><v>0</v></c><c><v>1.5E-3</v></c></row>
</sheetData></worksheet>`,
	}
	tb := mustParse(t, buildXLSX(t, parts), "x.xlsx")
	eq(t, "rows", tb.Rows, [][]string{{"01/01/1904", "0,0015"}})
}

func TestFormatNumber(t *testing.T) {
	cases := map[string]string{
		"7.891000315507E12":   "7891000315507",
		"7.8910003155070E+12": "7891000315507",
		"12.0":                "12",
		"-3.50":               "-3,5",
		"0":                   "0",
		"1E-2":                "0,01",
		"0.1":                 "0,1",
		"78910003155071":      "78910003155071",
		"2.5":                 "2,5",
	}
	for in, want := range cases {
		if got := formatNumber(in); got != want {
			t.Errorf("formatNumber(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestIsDateFormat(t *testing.T) {
	yes := []string{"dd/mm/yyyy", "d-mmm-yy", "[$-416]dd/mm/yyyy;@", "mmm/yy", "dd/mm/yyyy hh:mm", "h:mm", "[h]:mm:ss"}
	no := []string{"0.00", "#,##0", "[Red]0.00", `"dia" 0`, "@"}
	for _, s := range yes {
		if !isDateFormat(s) {
			t.Errorf("isDateFormat(%q) = false", s)
		}
	}
	for _, s := range no {
		if isDateFormat(s) {
			t.Errorf("isDateFormat(%q) = true", s)
		}
	}
}
