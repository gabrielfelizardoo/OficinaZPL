package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Arquivo que cai na pasta monitorada passa pelo filtro: comandos de configuração não
// chegam na impressora e um ^PQ enorme faz o arquivo inteiro ficar de fora.
func TestWatchFolderGuardsFiles(t *testing.T) {
	a, p := newServerApp(t)
	dir := t.TempDir()

	ok := filepath.Join(dir, "pedido.zpl")
	os.WriteFile(ok, []byte("~JR\n^XA^FO10,10^FDpedido 1^FS^JUS^XZ\n^XA^FDpedido 2^FS^PQ3^XZ\n"), 0o600)
	msg, err := a.printFromWatch(ok)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(msg, "4 etiqueta(s)") || !strings.Contains(msg, "^JU") || !strings.Contains(msg, "~JR") {
		t.Fatalf("mensagem errada: %q", msg)
	}
	jobs := waitJobs(p, 1)
	if len(jobs) != 1 {
		t.Fatalf("esperava 1 trabalho, vieram %d", len(jobs))
	}
	got := string(jobs[0])
	if strings.Contains(got, "^JU") || strings.Contains(got, "~JR") || !strings.Contains(got, "pedido 2") {
		t.Fatalf("trabalho errado: %q", got)
	}

	big := filepath.Join(dir, "rolo.zpl")
	os.WriteFile(big, []byte("^XA^FDum^FS^XZ\n^XA^FDdois^FS^PQ99999^XZ\n"), 0o600)
	if _, err := a.printFromWatch(big); err == nil || !strings.Contains(err.Error(), "nada foi impresso") {
		t.Fatalf("^PQ enorme deveria ser recusado: %v", err)
	}
	if n := len(waitJobs(p, 2)); n != 1 {
		t.Fatalf("arquivo recusado não pode imprimir nada: %d trabalhos", n)
	}
}
