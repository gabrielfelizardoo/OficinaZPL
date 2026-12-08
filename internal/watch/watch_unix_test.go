//go:build !windows

package watch

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// Atalhos (links) e filas com nome de etiqueta não são impressos nem movidos; o aviso sai uma vez.
func TestOnlyRegularFilesArePrinted(t *testing.T) {
	dir := t.TempDir()
	outside := filepath.Join(t.TempDir(), "segredo.zpl")
	os.WriteFile(outside, []byte("^XA^XZ"), 0o644)
	if err := os.Symlink(outside, filepath.Join(dir, "link.zpl")); err != nil {
		t.Skip("sem links:", err)
	}
	if err := syscall.Mkfifo(filepath.Join(dir, "fila.zpl"), 0o644); err != nil {
		t.Skip("sem filas:", err)
	}
	r := &recorder{}
	w := newTest(t, dir, r, okHandler)
	for i := 0; i < 4; i++ {
		w.scan()
	}
	if len(r.calls) != 0 {
		t.Fatalf("não deveria imprimir: %v", r.calls)
	}
	if len(r.events) != 2 {
		t.Fatalf("deveria avisar uma vez por arquivo: %+v", r.events)
	}
	for _, n := range []string{"link.zpl", "fila.zpl"} {
		if _, err := os.Lstat(filepath.Join(dir, n)); err != nil {
			t.Fatalf("%s deveria continuar onde estava", n)
		}
	}
	if b, _ := os.ReadFile(outside); string(b) != "^XA^XZ" {
		t.Fatal("o arquivo apontado pelo link foi mexido")
	}
	if got := Pending(dir); len(got) != 0 {
		t.Fatalf("Pending não deveria listar links e filas: %v", got)
	}
}

// Subpastas trocadas por atalhos não são usadas: nada é movido para fora da pasta.
func TestSymlinkedSubfolderIsRefused(t *testing.T) {
	dir := t.TempDir()
	elsewhere := t.TempDir()
	if err := os.Symlink(elsewhere, filepath.Join(dir, DoneDir)); err != nil {
		t.Skip("sem links:", err)
	}
	if _, err := Start(dir, time.Hour, okHandler, nil); err == nil || !strings.Contains(err.Error(), DoneDir) {
		t.Fatalf("deveria recusar a subpasta com atalho: %v", err)
	}
	// Trocada depois de ligar: o arquivo impresso fica em processando, não vai para fora.
	os.Remove(filepath.Join(dir, DoneDir))
	r := &recorder{}
	w := newTest(t, dir, r, okHandler)
	os.Remove(filepath.Join(dir, DoneDir))
	os.Symlink(elsewhere, filepath.Join(dir, DoneDir))
	os.WriteFile(filepath.Join(dir, "a.zpl"), []byte("^XA^XZ"), 0o644)
	w.scan()
	w.scan()
	if r.calls["a.zpl"] != 1 || count(elsewhere) != 0 {
		t.Fatalf("não deveria mover para fora: %v, %d", r.calls, count(elsewhere))
	}
	os.Symlink(elsewhere, filepath.Join(dir, IgnoredDir))
	os.WriteFile(filepath.Join(dir, "b.zpl"), []byte("^XA^XZ"), 0o644)
	if _, err := SetAside(dir); err == nil || count(elsewhere) != 0 {
		t.Fatal("SetAside não deveria usar a subpasta com atalho")
	}
}
