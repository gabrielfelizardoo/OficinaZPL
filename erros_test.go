package main

import (
	"errors"
	"io/fs"
	"os/exec"
	"strings"
	"testing"
)

func TestErrTextTraduzErrosComuns(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want string
	}{
		{"sem permissão", &fs.PathError{Op: "open", Path: "x", Err: fs.ErrPermission}, "sem permissão para acessar este arquivo ou pasta"},
		{"não existe", &fs.PathError{Op: "open", Path: "x", Err: fs.ErrNotExist}, "arquivo ou pasta não encontrado; talvez tenha sido movido ou apagado"},
		{"exit status", exec.Command("sh", "-c", "exit 1").Run(), "o programa do sistema falhou e não disse o motivo"},
	}
	for _, c := range cases {
		if got := errText(c.err); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
	if errText(nil) != "" {
		t.Error("nil deveria dar texto vazio")
	}
	other := errors.New("algo estranho")
	if errText(other) != "algo estranho" {
		t.Error("erro desconhecido deveria sair como veio")
	}
	if strings.Contains(errText(&fs.PathError{Op: "open", Path: "x", Err: fs.ErrPermission}), "permission denied") {
		t.Error("texto em inglês na tela")
	}
}
