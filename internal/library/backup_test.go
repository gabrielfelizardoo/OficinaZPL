package library

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gabrielfelizardoo/oficinazpl/internal/backup"
)

func TestRecoveryFromPackage(t *testing.T) {
	dir := t.TempDir()
	l := Open(dir)
	if !l.Fresh {
		t.Fatal("primeira abertura deveria ser Fresh")
	}
	saves := 0
	l.SetOnSave(func() { saves++ })
	if _, err := l.Add("Aviso", []string{"a"}, "^XA^FO10,10^FDOi^FS^XZ", 40, 25, 1, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := l.CreateFolder("", "Produtos"); err != nil {
		t.Fatal(err)
	}
	if saves != 2 {
		t.Fatalf("esperava 2 avisos de gravação, veio %d", saves)
	}
	m := backup.New(dir, "teste")
	if _, err := m.Snapshot(backup.Manual); err != nil {
		t.Fatal(err)
	}
	// Estraga o arquivo: o app não pode abrir vazio e sobrescrever.
	if err := os.WriteFile(filepath.Join(dir, "biblioteca.json"), []byte("{lixo"), 0o644); err != nil {
		t.Fatal(err)
	}
	l2 := Open(dir)
	if l2.Recovered == "" || len(l2.Items()) != 1 || len(l2.Folders()) != 1 {
		t.Fatalf("não recuperou: %q, %d itens, pastas %v", l2.Recovered, len(l2.Items()), l2.Folders())
	}
	bad, _ := filepath.Glob(filepath.Join(dir, "biblioteca-estragada-*.json"))
	if len(bad) != 1 {
		t.Fatal("o arquivo estragado deveria ter sido guardado à parte")
	}
}

func TestReplaceAndImportData(t *testing.T) {
	l := Open(t.TempDir())
	_, _ = l.Add("A", nil, "^XA^FDa^FS^XZ", 40, 25, 1, 0)
	_, _ = l.CreateFolder("", "Velha")
	snap, _ := os.ReadFile(l.path)
	_, _ = l.Add("B", nil, "^XA^FDb^FS^XZ", 40, 25, 1, 0)
	_, _ = l.DeleteFolder("Velha")

	// Trazer só o que falta: A já existe, nada entra; a pasta volta.
	res, err := l.ImportData(snap)
	if err != nil || res.Added != 0 || len(l.Items()) != 2 {
		t.Fatalf("importar: %+v %v, %d itens", res, err, len(l.Items()))
	}
	if len(l.Folders()) != 1 {
		t.Fatalf("a pasta da cópia deveria voltar: %v", l.Folders())
	}
	// Voltar tudo: B some.
	n, err := l.Replace(snap)
	if err != nil || n != 1 || len(l.Items()) != 1 || l.Items()[0].Name != "A" {
		t.Fatalf("substituir: %d %v %+v", n, err, l.Items())
	}
	if _, err := l.Replace([]byte("{lixo")); err == nil {
		t.Fatal("conteúdo estragado não pode substituir a biblioteca")
	}
	if len(l.Items()) != 1 {
		t.Fatal("falha ao substituir não pode apagar nada")
	}
}
