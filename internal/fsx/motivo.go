package fsx

import (
	"errors"
	"io/fs"
)

// Reason diz em português por que um arquivo ou pasta não abriu. O que não reconhece sai como veio.
func Reason(err error) string {
	switch {
	case err == nil:
		return ""
	case errors.Is(err, fs.ErrPermission):
		return "sem permissão para acessar este arquivo ou pasta"
	case errors.Is(err, fs.ErrNotExist):
		return "arquivo ou pasta não encontrado; talvez tenha sido movido ou apagado"
	}
	return err.Error()
}
