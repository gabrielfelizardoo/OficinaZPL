package library

import (
	"reflect"
	"testing"
)

func TestFoldersCreateRenameDeleteKeepLabels(t *testing.T) {
	dir := t.TempDir()
	l := Open(dir)
	a, err := l.Add("A", nil, "^XA^FO10,10^A0N,30,30^FDA^FS^XZ", 40, 25, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := l.Add("B", nil, "^XA^FO10,10^A0N,30,30^FDB^FS^XZ", 40, 25, 1, 0)
	if _, err := l.CreateFolder("", "Produtos"); err != nil {
		t.Fatal(err)
	}
	if p, err := l.CreateFolder("Produtos", "Motos"); err != nil || p != "Produtos/Motos" {
		t.Fatalf("subpasta: %q %v", p, err)
	}
	if _, err := l.CreateFolder("Produtos", "motos"); err == nil {
		t.Fatal("deveria recusar pasta repetida")
	}
	if err := l.MoveItems([]string{a.ID}, "Produtos/Motos"); err != nil {
		t.Fatal(err)
	}
	if err := l.MoveItems([]string{b.ID}, "Produtos"); err != nil {
		t.Fatal(err)
	}
	if _, err := l.RenameFolder("Produtos", "Peças"); err != nil {
		t.Fatal(err)
	}
	if got, _ := l.Get(a.ID); got.Folder != "Peças/Motos" {
		t.Fatalf("etiqueta não acompanhou a pasta renomeada: %q", got.Folder)
	}
	// Reabrir: pastas e lugares continuam salvos.
	l = Open(dir)
	if got := l.Folders(); !reflect.DeepEqual(got, []string{"Peças", "Peças/Motos"}) {
		t.Fatalf("pastas depois de reabrir: %v", got)
	}
	n, err := l.DeleteFolder("Peças/Motos")
	if err != nil || n != 1 {
		t.Fatalf("apagar subpasta: %d %v", n, err)
	}
	if got, _ := l.Get(a.ID); got.Folder != "Peças" {
		t.Fatalf("etiqueta deveria subir para a pasta de cima: %q", got.Folder)
	}
	l.DeleteFolder("Peças")
	if len(l.Items()) != 2 || len(l.Folders()) != 0 {
		t.Fatalf("apagar pasta não pode apagar etiquetas: %d itens, pastas %v", len(l.Items()), l.Folders())
	}
}

func TestCleanFolder(t *testing.T) {
	if got := CleanFolder(" /Produtos// Motos / "); got != "Produtos/Motos" {
		t.Fatalf("%q", got)
	}
}
