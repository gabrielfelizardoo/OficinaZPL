package library

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBackupAndRecovery(t *testing.T) {
	dir := t.TempDir()
	l := Open(dir)
	if !l.Fresh {
		t.Fatal("primeira abertura deveria ser Fresh")
	}
	if _, err := l.Add("Aviso", []string{"a"}, "^XA^FO10,10^FDOi^FS^XZ", 40, 25, 1, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Add("Outro", nil, "^XA^FO10,10^FDTchau^FS^XZ", 40, 25, 1, 0); err != nil {
		t.Fatal(err)
	}
	if l.Backups().Count != 1 {
		t.Fatalf("esperava 1 cópia do dia, veio %d", l.Backups().Count)
	}
	// Estraga o arquivo: o app não pode abrir vazio e sobrescrever.
	if err := os.WriteFile(filepath.Join(dir, "biblioteca.json"), []byte("{lixo"), 0o644); err != nil {
		t.Fatal(err)
	}
	l2 := Open(dir)
	if l2.Recovered == "" || len(l2.Items()) == 0 {
		t.Fatalf("não recuperou: %q, %d itens", l2.Recovered, len(l2.Items()))
	}
	bad, _ := filepath.Glob(filepath.Join(dir, "biblioteca-estragada-*.json"))
	if len(bad) != 1 {
		t.Fatal("o arquivo estragado deveria ter sido guardado à parte")
	}
	// Restaurar a própria cópia não duplica.
	res, err := l2.Import(filepath.Join(l2.BackupDir(), "biblioteca-"+filepath.Base(l2.Backups().Last)+".json"))
	if err != nil || res.Added != 0 {
		t.Fatalf("restaurar duplicou: %+v %v", res, err)
	}
}
