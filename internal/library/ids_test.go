package library

import (
	"strings"
	"testing"

	"github.com/gabrielfelizardoo/oficinazpl/internal/designer"
)

const evil = `x"><img src=x onerror=alert(1)>`

func pacote(id, elemID string) []byte {
	return []byte(`{"app":"OficinaZPL","items":[{"id":"` + strings.ReplaceAll(id, `"`, `\"`) + `","name":"Caixa","tags":[],"design":{"widthMM":50,"heightMM":30,"elements":[{"id":"` + strings.ReplaceAll(elemID, `"`, `\"`) + `","type":"texto","x":2,"y":2,"text":"Oi","fontMM":3}]}},{"id":"` + strings.ReplaceAll(id, `"`, `\"`) + `","name":"Outra","tags":[],"zpl":"^XA^FO10,10^FDOi^FS^XZ"}]}`)
}

func conferir(t *testing.T, l *Library) {
	t.Helper()
	seen := map[string]bool{}
	for _, it := range l.Items() {
		if !designer.ValidID(it.ID) || seen[it.ID] {
			t.Fatalf("ID de etiqueta inválido ou repetido: %q", it.ID)
		}
		seen[it.ID] = true
		if it.Design != nil {
			for _, e := range it.Design.Elements {
				if !designer.ValidID(e.ID) {
					t.Fatalf("ID de elemento inválido: %q", e.ID)
				}
			}
		}
	}
}

func TestImportCleansIDs(t *testing.T) {
	l := Open(t.TempDir())
	res, err := l.ImportData(pacote(evil, evil))
	if err != nil || res.Added != 2 {
		t.Fatalf("importar: %v %+v", err, res)
	}
	conferir(t, l)
}

func TestReplaceAndOpenCleanIDs(t *testing.T) {
	dir := t.TempDir()
	l := Open(dir)
	if _, err := l.Replace(pacote(evil, evil)); err != nil {
		t.Fatal(err)
	}
	conferir(t, l)
	conferir(t, Open(dir)) // o que ficou gravado também abre limpo
}
