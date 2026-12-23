package sheet

import (
	"fmt"
	"strings"
	"testing"
)

// abaTeste é uma aba de um .xlsx de teste: o estado (vazio = visível) e as linhas em XML.
type abaTeste struct{ estado, linhas string }

func sheetsBook(t *testing.T, abas ...abaTeste) []byte {
	t.Helper()
	var sh, rels strings.Builder
	parts := map[string]string{}
	for i, a := range abas {
		n := fmt.Sprint(i + 1)
		state := ""
		if a.estado != "" {
			state = fmt.Sprintf(` state="%s"`, a.estado)
		}
		fmt.Fprintf(&sh, `<sheet name="A%s" sheetId="%s"%s r:id="rId%s"/>`, n, n, state, n)
		fmt.Fprintf(&rels, `<Relationship Id="rId%s" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet%s.xml"/>`, n, n)
		parts["xl/worksheets/sheet"+n+".xml"] = xmlHead + `<worksheet><sheetData>` + a.linhas + `</sheetData></worksheet>`
	}
	parts["xl/workbook.xml"] = xmlHead + `<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets>` + sh.String() + `</sheets></workbook>`
	parts["xl/_rels/workbook.xml.rels"] = xmlHead + `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` + rels.String() + `</Relationships>`
	return buildXLSX(t, parts)
}

// M27: linhas escondidas ficam de fora (e contam em Hidden) e a numeração é a da planilha.
func TestXLSXHiddenRowsAndLines(t *testing.T) {
	rows := `<row r="1" hidden="1">` + inline("A1", "Oculto") + `</row>` +
		`<row r="2">` + inline("A2", "SKU") + inline("B2", "Nome") + `</row>` +
		`<row r="3" hidden="1">` + inline("A3", "x") + `</row>` +
		`<row r="5">` + inline("A5", "1") + inline("B5", "A") + `</row>` +
		`<row r="7">` + inline("A7", "2") + inline("B7", "B") + `</row>`
	tb := mustParse(t, sheetsBook(t, abaTeste{linhas: rows}), "x.xlsx")
	eq(t, "headers", tb.Headers, []string{"SKU", "Nome"})
	eq(t, "rows", tb.Rows, [][]string{{"1", "A"}, {"2", "B"}})
	eq(t, "lines", tb.Lines, []int{5, 7})
	if tb.Hidden != 2 {
		t.Errorf("Hidden = %d, want 2", tb.Hidden)
	}
	if tb.Line(1) != 7 || tb.Line(9) != 11 {
		t.Errorf("Line(1) = %d, Line(9) = %d", tb.Line(1), tb.Line(9))
	}
}

// M27: a primeira aba visível é a que vale; abas escondidas são puladas.
func TestXLSXPrimeiraAbaVisivel(t *testing.T) {
	escondida := `<row>` + inline("A1", "Errado") + `</row>`
	visivel := `<row>` + inline("A1", "SKU") + `</row><row>` + inline("A2", "certo") + `</row>`
	tb := mustParse(t, sheetsBook(t, abaTeste{"hidden", escondida}, abaTeste{"", visivel}, abaTeste{"", escondida}), "x.xlsx")
	eq(t, "headers", tb.Headers, []string{"SKU"})
	eq(t, "rows", tb.Rows, [][]string{{"certo"}})
}

func TestXLSXTodasAsAbasEscondidas(t *testing.T) {
	linhas := `<row>` + inline("A1", "SKU") + `</row>`
	_, err := Parse(sheetsBook(t, abaTeste{"hidden", linhas}, abaTeste{"veryHidden", linhas}), "x.xlsx")
	if err == nil || !strings.Contains(err.Error(), "escondidas") {
		t.Fatalf("esperava erro de abas escondidas, veio %v", err)
	}
}

// M27: se o cabeçalho está numa linha escondida, vale a primeira linha visível.
func TestXLSXCabecalhoEscondido(t *testing.T) {
	rows := `<row r="1" hidden="1">` + inline("A1", "Velho") + `</row>` +
		`<row r="2">` + inline("A2", "SKU") + `</row>` +
		`<row r="3">` + inline("A3", "1") + `</row>`
	tb := mustParse(t, sheetsBook(t, abaTeste{linhas: rows}), "x.xlsx")
	eq(t, "headers", tb.Headers, []string{"SKU"})
	eq(t, "lines", tb.Lines, []int{3})
}

// B18: uma célula perdida lá na coluna ZZ, sozinha, não faz a planilha passar do limite.
func TestXLSXLoneCellFarRightIsDropped(t *testing.T) {
	old := maxCells
	maxCells = 2000
	defer func() { maxCells = old }()

	var rows strings.Builder
	rows.WriteString(`<row r="1">` + inline("A1", "SKU") + inline("B1", "Nome") + `</row>`)
	for i := 2; i <= 501; i++ {
		fmt.Fprintf(&rows, `<row r="%d">`+inline(fmt.Sprintf("A%d", i), "x")+inline(fmt.Sprintf("B%d", i), "y"), i)
		if i == 3 {
			rows.WriteString(inline("ZZ3", "lixo"))
		}
		rows.WriteString(`</row>`)
	}
	tb := mustParse(t, buildXLSX(t, sheetXML(rows.String())), "x.xlsx")
	if len(tb.Headers) != 2 || len(tb.Rows) != 500 || len(tb.Rows[0]) != 2 {
		t.Fatalf("colunas %d, linhas %d", len(tb.Headers), len(tb.Rows))
	}

	// duas células na ZZ: aí a coluna é de verdade e a planilha passa do limite
	rows.Reset()
	rows.WriteString(`<row r="1">` + inline("A1", "SKU") + inline("B1", "Nome") + `</row>`)
	for i := 2; i <= 501; i++ {
		fmt.Fprintf(&rows, `<row r="%d">`+inline(fmt.Sprintf("A%d", i), "x")+inline(fmt.Sprintf("B%d", i), "y")+`</row>`, i)
	}
	rows.WriteString(`<row r="502">` + inline("ZZ502", "a") + `</row>`)
	rows.WriteString(`<row r="503">` + inline("ZZ503", "b") + `</row>`)
	if _, err := Parse(buildXLSX(t, sheetXML(rows.String())), "x.xlsx"); err == nil || !strings.Contains(err.Error(), "células demais") {
		t.Fatalf("duas células na ZZ deveriam contar como coluna: %v", err)
	}
}

// B15: a linha "sep=X" define o separador e não vira dado, mas conta nas linhas.
func TestCSVSepLine(t *testing.T) {
	tb := mustParse(t, []byte("sep=|\r\nSKU|Nome, completo\r\n1|A;B\r\n"), "x.csv")
	eq(t, "headers", tb.Headers, []string{"SKU", "Nome, completo"})
	eq(t, "rows", tb.Rows, [][]string{{"1", "A;B"}})
	eq(t, "lines", tb.Lines, []int{3})
}

// B15: ="0789" vira 0789 (o zero da frente do EAN não se perde).
func TestCSVZerosForcados(t *testing.T) {
	tb := mustParse(t, []byte("SKU;EAN\n1;=\"0789\"\n2;\"=\"\"0790\"\"\"\n"), "x.csv")
	eq(t, "rows", tb.Rows, [][]string{{"1", "0789"}, {"2", "0790"}})
}

// M27: num CSV, a linha é a do arquivo: um campo com quebra de linha conta as linhas dele.
func TestCSVLinhasDoArquivo(t *testing.T) {
	tb := mustParse(t, []byte("SKU;Obs\n1;\"linha 1\nlinha 2\"\n\n2;x\n"), "x.csv")
	eq(t, "lines", tb.Lines, []int{2, 5})
}

// M27: erros de fórmula do Excel são reconhecidos, com ou sem espaço e em maiúsculas.
func TestIsErrorValue(t *testing.T) {
	for _, s := range []string{"#N/A", "#N/D", "#REF!", "#VALUE!", "#VALOR!", "#DIV/0!", "#NAME?", "#NOME?", "#NULL!", "#NUM!", "#NÚM!", " #n/a "} {
		if !IsErrorValue(s) {
			t.Errorf("IsErrorValue(%q) = false", s)
		}
	}
	for _, s := range []string{"", "N/A", "#", "39,90", "#ABC!"} {
		if IsErrorValue(s) {
			t.Errorf("IsErrorValue(%q) = true", s)
		}
	}
}
