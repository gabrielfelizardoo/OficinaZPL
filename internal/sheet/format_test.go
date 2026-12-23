package sheet

import (
	"strings"
	"testing"
	"time"
)

// Formatos de célula como o Excel mostra no Brasil (A15).
func TestFormatCell(t *testing.T) {
	cases := []struct {
		v, code, want string
		date1904      bool
	}{
		{"39.9", "0.00", "39,90", false},
		{"1234.5", "#,##0.00", "1.234,50", false},
		{"1234567.891", "#,##0", "1.234.568", false},
		{"0.1", "0%", "10%", false},
		{"0.125", "0.0%", "12,5%", false},
		{"0.004", "0.00%", "0,40%", false},
		{"789", "0000000000000", "0000000000789", false},
		{"1.005", "0.00", "1,01", false},  // arredonda a metade para longe do zero, sem erro de float
		{"12.5", `0 "kg"`, "13", false},   // texto entre aspas não sai
		{"-0.001", "0.00", "0,00", false}, // zero não tem sinal
		{"0.5", "#.##", "0,5", false},     // casa opcional: sem zeros à direita
		{"2", "0.##", "2", false},         //
		{"2.5", "0.##", "2,5", false},     //
		{"39.9", `"R$" #,##0.00`, "39,90", false},
		{"12.3", `[$R$-416]\ #,##0.00`, "12,30", false},
		{"-39.9", `"R$" #,##0.00;"R$" -#,##0.00`, "-39,90", false},
		{"-39.9", "#,##0.00;(#,##0.00)", "-39,90", false},
		{"0.5", "h:mm", "12:00", false},
		{"0.5003472222222222", "h:mm:ss", "12:00:30", false},
		{"0.75", "h:mm AM/PM", "6:00 PM", false},
		{"1.1041666666666667", "[h]:mm", "26:30", false},
		{"45839.5", "dd/mm/yyyy hh:mm", "01/07/2025 12:00", false},
		{"45839.75", "dd/mm/yyyy hh:mm", "01/07/2025 18:00", false},
		{"45839.75", "dd/mm/yyyy;@", "01/07/2025", false}, // data sem hora: só dd/mm/aaaa
		{"45658", "d-mmm-yy", "1-jan-25", false},
		{"45658", "mmmm", "janeiro", false},
		{"0", "dd/mm/yyyy", "01/01/1904", true},
		{"39.9", "General", "39,9", false},
		{"5.0", "General", "5", false},
		{"7.891000315507E12", "General", "7891000315507", false},
		{"-39.9", "General", "-39,9", false},
		{"39.9", "@", "39,9", false},
		{"0.5", "# ?/?", "0,5", false},
		{"abc", "0.00", "abc", false}, // não é número: sai como está
	}
	for _, c := range cases {
		if got := formatCell(c.v, c.code, c.date1904); got != c.want {
			t.Errorf("formatCell(%q, %q) = %q, want %q", c.v, c.code, got, c.want)
		}
	}
}

// Números e formatos absurdos de um arquivo malicioso não podem travar o app.
func TestFormatCellHugeValues(t *testing.T) {
	done := make(chan bool)
	go func() {
		formatCell("1e999999999", "0.00", false)
		formatCell("1e-999999999", "0.00", false)
		formatCell("1e300", "dd/mm/yyyy", false)
		formatCell("1.5", "0."+strings.Repeat("0", 1<<20), false)
		done <- true
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("formatar demorou demais")
	}
}
