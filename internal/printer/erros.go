package printer

import (
	"errors"
	"fmt"
	"io/fs"
	"os/exec"
	"strings"
)

// falha é o erro que chega à tela: a frase em português e, por baixo, o erro técnico
// (errors.Unwrap e errors.Is continuam funcionando).
type falha struct {
	frase string
	causa error
}

func (f *falha) Error() string { return f.frase }
func (f *falha) Unwrap() error { return f.causa }

// semMotivo: o sistema recusou e não escreveu nada (só o código de saída).
func semMotivo(fila string, causa error) error {
	return &falha{
		frase: fmt.Sprintf("o sistema recusou a impressão em “%s” e não disse o motivo; confira se a impressora está ligada e sem trabalhos parados na fila", fila),
		causa: causa,
	}
}

// falhaLP traduz a falha do lp: sem o programa, sem motivo, ou com o texto que o lp escreveu.
func falhaLP(fila string, err error, stderr string) error {
	if errors.Is(err, exec.ErrNotFound) {
		return &falha{frase: "não encontrei o serviço de impressão do sistema (CUPS)", causa: err}
	}
	detalhe := strings.TrimSpace(stderr)
	if detalhe == "" {
		return semMotivo(fila, err)
	}
	// a mensagem do lp vem em inglês: a frase em português fica na frente
	return &falha{frase: fmt.Sprintf("não consegui imprimir em “%s”: %s", fila, detalhe), causa: err}
}

// motivo traduz o erro de uma chamada do sistema (Windows) para frase em português.
func motivo(err error) string {
	switch {
	case errors.Is(err, fs.ErrPermission):
		return "sem permissão para usar esta impressora"
	case errors.Is(err, fs.ErrNotExist):
		return "a impressora não foi encontrada"
	}
	return err.Error()
}
