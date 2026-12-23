package zpl

import (
	"strings"
	"testing"
)

// Rolo de 2 colunas de 49 mm (largura total 98 mm, passo 49 mm): a etiqueta de teste tem de dizer 49 mm.
func TestTestLabelUsesColumnWidth(t *testing.T) {
	out := TestLabel(Size{WidthMM: 98, HeightMM: 25, Columns: 2, PitchMM: 49})
	if !strings.Contains(out, "49 x 25 mm") {
		t.Fatalf("a etiqueta de teste deveria mostrar 49 x 25 mm: %s", out)
	}
}

func TestSeparatorNameLengths(t *testing.T) {
	name28 := strings.Repeat("A", 28)
	short := SeparatorLabel(SeparatorText, Label{Title: name28}, 3, nil)
	if strings.Contains(short, "^FB") || !strings.Contains(short, "^FD"+name28+"^FS") || !strings.Contains(short, "^FO16,86^A0N,22,22^FD3 etiquetas^FS") {
		t.Fatalf("até 28 letras o separador fica igual: %s", short)
	}

	name34 := strings.Repeat("ABCDEFGHIJKLMNOPQRSTUVWXYZ", 1)[:26] + "ABCDEFGH"
	mid := SeparatorLabel(SeparatorText, Label{Title: name34}, 3, nil)
	if !strings.Contains(mid, "^FB") || !strings.Contains(mid, "^FD"+name34+"^FS") {
		t.Fatalf("acima de 28 letras o nome vai em ^FB de 2 linhas: %s", mid)
	}
	if !strings.Contains(mid, "^FO16,110^A0N,22,22^FD3 etiquetas^FS") {
		t.Fatalf("a linha da quantidade deveria descer: %s", mid)
	}

	long := strings.Repeat("ABCDEFGHIJ", 7) // 70 letras
	out := SeparatorLabel(SeparatorText, Label{Title: long}, 1, nil)
	if strings.Contains(out, long) || !strings.Contains(out, "^FD"+long[:60]+"^FS") {
		t.Fatalf("até 60 letras no separador, o resto sai: %s", out)
	}
}
