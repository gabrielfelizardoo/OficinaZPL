package fsx

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestWriteAtomic(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "preferencias.json")
	// um link plantado no nome antigo do temporário não pode ser seguido
	alvo := filepath.Join(dir, "alvo.txt")
	if err := os.WriteFile(alvo, []byte("intacto"), 0o644); err != nil {
		t.Fatal(err)
	}
	_ = os.Symlink(alvo, path+".tmp")
	if err := WriteAtomic(path, []byte("novo"), 0o600); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(path); string(b) != "novo" {
		t.Fatalf("conteúdo: %q", b)
	}
	if b, _ := os.ReadFile(alvo); string(b) != "intacto" {
		t.Fatalf("seguiu o link: %q", b)
	}
	if runtime.GOOS != "windows" {
		st, _ := os.Stat(path)
		if st.Mode().Perm() != 0o600 {
			t.Fatalf("permissão %v", st.Mode().Perm())
		}
	}
	left, _ := filepath.Glob(filepath.Join(dir, ".preferencias.json.*.tmp"))
	if len(left) != 0 {
		t.Fatalf("sobrou temporário: %v", left)
	}
}

func TestPrivateDir(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("sem permissões Unix")
	}
	dir := filepath.Join(t.TempDir(), "dados")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := PrivateDir(dir); err != nil {
		t.Fatal(err)
	}
	st, _ := os.Stat(dir)
	if st.Mode().Perm() != 0o700 {
		t.Fatalf("permissão %v", st.Mode().Perm())
	}
}
