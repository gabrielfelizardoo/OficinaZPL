package zpl

import "testing"

func TestColumnFieldsLinksTwins(t *testing.T) {
	raw := "^XA^CI28^FO16,115^A0N,18,18^FDCaneca Azul^FS^FO16,172^A0N,18,18^FDSKU: CAN-AZ^FS" +
		"^FO336,115^A0N,18,18^FDCaneca Azul^FS^FO336,172^A0N,18,18^FDSKU: OUTRO^FS^XZ"
	fs := ColumnFields(raw, 2, 320)
	if len(fs) != 4 {
		t.Fatalf("esperava 4 campos, veio %d", len(fs))
	}
	if fs[0].Column != 0 || fs[2].Column != 1 {
		t.Fatalf("colunas erradas: %+v", fs)
	}
	if fs[2].Twin != fs[0].Index {
		t.Fatalf("o título da coluna 2 deveria ser cópia do da coluna 1: %+v", fs[2])
	}
	if fs[3].Twin != -1 {
		t.Fatalf("SKU diferente não é cópia: %+v", fs[3])
	}
	if one := ColumnFields(raw, 1, 0); one[2].Twin != -1 || one[2].Column != 0 {
		t.Fatalf("rolo de 1 coluna não liga campos: %+v", one[2])
	}
}
