//go:build !windows

package files

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// Filas (FIFO) e dispositivos não são lidos: a leitura ficaria parada ou nunca terminaria.
func TestOnlyRegularFilesAreRead(t *testing.T) {
	dir := t.TempDir()
	paths := []string{filepath.Join(dir, "fila.zpl"), filepath.Join(dir, "fila.zip")}
	for _, p := range paths {
		if err := syscall.Mkfifo(p, 0o644); err != nil {
			t.Skip("sem filas:", err)
		}
	}
	if _, err := os.Stat("/dev/null"); err == nil {
		paths = append(paths, "/dev/null")
	}
	for _, p := range paths {
		done := make(chan []string, 1)
		go func() { _, sk := Load(p); done <- sk }()
		select {
		case sk := <-done:
			if len(sk) != 1 || !strings.Contains(sk[0], "não é um arquivo comum") {
				t.Fatalf("%s: %v", p, sk)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("%s: a leitura ficou parada", p)
		}
	}
	if _, _, err := ZipPDFs(paths[1]); err == nil {
		t.Fatal("ZipPDFs não deveria ler a fila")
	}
}
