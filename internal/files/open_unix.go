//go:build !windows

package files

import (
	"os"
	"syscall"
)

// openNoWait abre sem esperar: numa fila (FIFO) sem ninguém escrevendo, a abertura comum
// ficaria parada para sempre. Em arquivos comuns a opção não muda nada.
func openNoWait(path string) (*os.File, error) {
	return os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
}
