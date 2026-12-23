//go:build !windows

package printer

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestFalhaLPSemMotivo(t *testing.T) {
	err := exec.Command("sh", "-c", "exit 1").Run()
	got := falhaLP("Zebra_Mesa", err, "")
	if !strings.Contains(got.Error(), "o sistema recusou a impressão em “Zebra_Mesa” e não disse o motivo") {
		t.Fatalf("frase errada: %q", got.Error())
	}
	if strings.Contains(got.Error(), "exit status") {
		t.Fatalf("erro cru do Go na tela: %q", got.Error())
	}
	if u := errors.Unwrap(got); u == nil || !strings.Contains(u.Error(), "exit status 1") {
		t.Fatalf("o detalhe técnico deveria estar em errors.Unwrap: %v", u)
	}
}

func TestFalhaLPSemProgramaCUPS(t *testing.T) {
	err := exec.Command("lp-que-nao-existe-xyz").Run()
	got := falhaLP("Zebra_Mesa", err, "")
	if !strings.Contains(got.Error(), "não encontrei o serviço de impressão do sistema (CUPS)") {
		t.Fatalf("frase errada: %q", got.Error())
	}
}

func TestFalhaLPComTextoDoLP(t *testing.T) {
	err := exec.Command("sh", "-c", "exit 1").Run()
	got := falhaLP("Zebra_Mesa", err, "lp: Error - add '\"Zebra_Mesa\"' to cups-files.conf\n")
	want := "não consegui imprimir em “Zebra_Mesa”: lp: Error - add '\"Zebra_Mesa\"' to cups-files.conf"
	if got.Error() != want {
		t.Fatalf("got %q\nwant %q", got.Error(), want)
	}
}

// Um lp que sai com erro sem escrever nada: a tela recebe a frase em português.
func TestSendRawLPMudoNaoMostraExitStatus(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "lp"), []byte("#!/bin/sh\nexit 1\n"), 0o755)
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	err := SendRaw("Zebra_Mesa", "Teste", []byte("^XA^XZ"))
	if err == nil {
		t.Fatal("deveria falhar")
	}
	if strings.Contains(err.Error(), "exit status") || !strings.Contains(err.Error(), "não disse o motivo") {
		t.Fatalf("mensagem ruim: %q", err.Error())
	}
}
