package designer

import "testing"

func TestCleanIDs(t *testing.T) {
	d := Design{Elements: []Element{
		{ID: "e1abc"},
		{ID: `x"><img src=x onerror=alert(1)>`},
		{ID: "e1abc"},
		{ID: ""},
		{ID: "ok_2-b"},
	}}
	if !d.CleanIDs() {
		t.Fatal("deveria ter trocado IDs")
	}
	seen := map[string]bool{}
	for _, e := range d.Elements {
		if !ValidID(e.ID) {
			t.Fatalf("ID inválido ficou: %q", e.ID)
		}
		if seen[e.ID] {
			t.Fatalf("ID repetido: %q", e.ID)
		}
		seen[e.ID] = true
	}
	if d.Elements[0].ID != "e1abc" || d.Elements[4].ID != "ok_2-b" {
		t.Fatalf("IDs válidos não deveriam mudar: %+v", d.Elements)
	}
	if d.CleanIDs() {
		t.Fatal("segunda limpeza não deveria mudar nada")
	}
}
