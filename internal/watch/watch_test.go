package watch

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestWatchFolder(t *testing.T) {
	dir := t.TempDir()
	var mu sync.Mutex
	var events []Event
	w, err := Start(dir, 50*time.Millisecond, func(p string) (string, error) {
		if strings.Contains(p, "ruim") {
			return "", errors.New("arquivo sem etiquetas")
		}
		return "impresso", nil
	}, func(e Event) { mu.Lock(); events = append(events, e); mu.Unlock() })
	if err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(dir, "a.zpl"), []byte("^XA^XZ"), 0o644)
	os.WriteFile(filepath.Join(dir, "ruim.txt"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(dir, "foto.jpg"), []byte("x"), 0o644)
	time.Sleep(400 * time.Millisecond)
	w.Stop()
	mu.Lock()
	defer mu.Unlock()
	if len(events) != 2 {
		t.Fatalf("esperava 2 eventos, veio %+v", events)
	}
	done, _ := os.ReadDir(filepath.Join(dir, DoneDir))
	bad, _ := os.ReadDir(filepath.Join(dir, ErrorDir))
	if len(done) != 1 || len(bad) != 2 { // arquivo + .erro.txt
		t.Fatalf("arquivos movidos errado: ok=%d erro=%d", len(done), len(bad))
	}
	if _, err := os.Stat(filepath.Join(dir, "foto.jpg")); err != nil {
		t.Fatal("arquivo de outro tipo não deveria ser mexido")
	}
}

// Arquivos que já estavam na pasta: Pending lista e SetAside move para "ignorados" sem apagar.
func TestPendingAndSetAside(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{"a.zpl", "b.zip", "nota.pdf", ".oculto.zpl"} {
		os.WriteFile(filepath.Join(dir, n), []byte("^XA^XZ"), 0o644)
	}
	if got := Pending(dir); len(got) != 2 {
		t.Fatalf("esperava 2 pendentes (a.zpl, b.zip), veio %v", got)
	}
	n, err := SetAside(dir)
	if err != nil || n != 2 {
		t.Fatalf("SetAside: %d %v", n, err)
	}
	if len(Pending(dir)) != 0 {
		t.Fatal("ainda há pendentes")
	}
	if _, err := os.Stat(filepath.Join(dir, IgnoredDir, "a.zpl")); err != nil {
		t.Fatal("a.zpl devia estar em ignorados")
	}
	if _, err := os.Stat(filepath.Join(dir, "nota.pdf")); err != nil {
		t.Fatal("arquivos que não são de etiqueta ficam onde estão")
	}
}
