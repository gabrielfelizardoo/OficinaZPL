package main

import (
	"os/exec"

	"github.com/gabrielfelizardoo/oficinazpl/internal/fsx"
)

// errText troca erros crus do Go (exit status, permission denied, no such file) por frase
// em português. O que não der para reconhecer sai como veio.
func errText(err error) string {
	if err == nil {
		return ""
	}
	if _, ok := err.(*exec.ExitError); ok {
		return "o programa do sistema falhou e não disse o motivo"
	}
	return fsx.Reason(err)
}
