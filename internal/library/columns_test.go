package library

import (
	"testing"

	"github.com/gabrielfelizardoo/oficinazpl/internal/zpl"
)

func TestFindByKeyMatchesColumnOfSavedRow(t *testing.T) {
	l := Open(t.TempDir())
	row := "^XA^CI28^FO16,115^A0N,18,18^FDCaneca Azul^FS^FO16,172^A0N,18,18^FDSKU: CAN-AZ^FS" +
		"^FO336,115^A0N,18,18^FDCaneca Azul^FS^FO336,172^A0N,18,18^FDSKU: CAN-AZ^FS^XZ"
	saved, err := l.Add("Caneca – 2 colunas", nil, row, 40, 25, 2, 40)
	if err != nil {
		t.Fatal(err)
	}
	units := zpl.Split(row, zpl.Columns{Count: 2, Boundary: 320, Pitch: 320})
	if len(units) != 2 || !units[0].Splittable {
		t.Fatalf("a linha deveria separar em 2 colunas: %+v", units)
	}
	got, found := l.FindByKey(units[0].Key)
	if !found || got.ID != saved.ID {
		t.Fatal("a coluna separada deveria ser reconhecida como a etiqueta já salva")
	}
}
