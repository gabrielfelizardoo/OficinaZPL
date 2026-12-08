package sheet

import (
	"strings"
	"testing"
)

// sheetXML monta uma aba com as linhas dadas (já em XML).
func sheetXML(rows string) map[string]string {
	return map[string]string{
		"xl/workbook.xml":          xmlHead + `<workbook xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="A" sheetId="1" r:id="rId1"/></sheets></workbook>`,
		"xl/worksheets/sheet1.xml": xmlHead + `<worksheet><sheetData>` + rows + `</sheetData></worksheet>`,
	}
}

func inline(ref, v string) string {
	return `<c r="` + ref + `" t="inlineStr"><is><t>` + v + `</t></is></c>`
}

// Célula perdida lá na coluna XFD não faz cada linha ocupar 16 mil colunas.
func TestXLSXFarRightCellIsIgnored(t *testing.T) {
	var rows strings.Builder
	rows.WriteString(`<row r="1">` + inline("A1", "Nome") + inline("XFD1", "lixo") + `</row>`)
	for i := 0; i < 1000; i++ {
		rows.WriteString(`<row>` + inline("", "a") + inline("XFD2", "lixo") + `</row>`)
	}
	tb := mustParse(t, buildXLSX(t, sheetXML(rows.String())), "x.xlsx")
	if len(tb.Headers) != 1 || len(tb.Rows) != 1000 || len(tb.Rows[0]) != 1 {
		t.Fatalf("colunas: %d, linhas: %d", len(tb.Headers), len(tb.Rows))
	}
}

// Planilhas que pediriam memória demais são recusadas com uma mensagem clara.
func TestSheetLimits(t *testing.T) {
	old := maxCells
	maxCells = 2000
	defer func() { maxCells = old }()

	long := strings.Repeat("x", maxCellLen+1)
	var many strings.Builder
	for i := 0; i < 100; i++ {
		many.WriteString("a;" + strings.Repeat(";", 40) + "b\n") // 42 colunas
	}
	var manyX strings.Builder
	for i := 0; i < 1100; i++ {
		manyX.WriteString(`<row>` + inline("", "a") + inline("", "b") + `</row>`)
	}
	cases := []struct {
		name, file, want string
		data             []byte
	}{
		{"CSV com colunas demais", "a.csv", "colunas", []byte("a" + strings.Repeat(";", maxCols) + "\n1\n")},
		{"CSV com aspa no meio do campo", "a.csv", "colunas", []byte("Nome;Obs\nx;a\"b" + strings.Repeat(";", maxCols) + "\n")},
		{"CSV com célula enorme", "a.csv", "caracteres", []byte("Nome\n" + long + "\n")},
		{"CSV com células demais", "a.csv", "células demais", []byte(many.String())},
		{"XLSX com células demais", "a.xlsx", "células demais", buildXLSX(t, sheetXML(manyX.String()))},
		{"XLSX com célula enorme", "a.xlsx", "caracteres", buildXLSX(t, sheetXML(`<row>`+inline("A1", long)+`</row>`))},
		{"XLSX com texto compartilhado enorme", "a.xlsx", "caracteres", buildXLSX(t, func() map[string]string {
			p := sheetXML(`<row><c r="A1" t="s"><v>0</v></c></row>`)
			p["xl/sharedStrings.xml"] = xmlHead + `<sst><si><t>` + long + `</t></si></sst>`
			return p
		}())},
		{"XLSX com textos compartilhados demais", "a.xlsx", "células demais", buildXLSX(t, func() map[string]string {
			p := sheetXML(`<row><c r="A1" t="s"><v>0</v></c></row>`)
			p["xl/sharedStrings.xml"] = xmlHead + `<sst>` + strings.Repeat("<si><t>a</t></si>", 2001) + `</sst>`
			return p
		}())},
	}
	for _, c := range cases {
		_, err := Parse(c.data, c.file)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: esperava erro com %q, veio %v", c.name, c.want, err)
		}
	}
	// Separadores entre aspas não são colunas (nem depois de "" ou de uma aspa solta).
	for _, quoted := range []string{`"` + strings.Repeat(";", maxCols) + `"`, `"a""b"x` + strings.Repeat(";", maxCols)} {
		tb, err := Parse([]byte("Nome;Obs\nx;"+quoted+"\n"), "a.csv")
		if err != nil || len(tb.Headers) != 2 {
			t.Errorf("separadores entre aspas não são colunas: %v", err)
		}
	}
}

func TestQuantities(t *testing.T) {
	tb := &Table{Headers: []string{"Nome", "Qtd"}, Rows: [][]string{{"a", "3"}, {"b", " 2,0 "}, {"c", ""}, {"d", "-4"}, {"e", "1 un"}}}
	q, err := tb.Quantities("Qtd")
	eq(t, "quantidades", q, []int{3, 2, 0, 0, 1})
	if err != nil {
		t.Fatal(err)
	}
	if q, _ := tb.Quantities(""); len(q) != 5 || q[0] != 1 {
		t.Fatalf("sem coluna: 1 por linha, veio %v", q)
	}
	tb.Rows[0][1] = "99999999999999999999"
	if _, err := tb.Quantities("Qtd"); err == nil || !strings.Contains(err.Error(), "linha 2") {
		t.Fatalf("quantidade enorme deveria ser recusada: %v", err)
	}
	tb.Rows = nil
	for i := 0; i < MaxLabels/MaxQuantity+1; i++ {
		tb.Rows = append(tb.Rows, []string{"x", "10000"})
	}
	if _, err := tb.Quantities("Qtd"); err == nil {
		t.Fatal("total acima do máximo deveria ser recusado")
	}
}
