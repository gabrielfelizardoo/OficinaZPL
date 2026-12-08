package files

import "os"

// openNoWait abre o arquivo. No Windows a abertura não fica parada esperando, então basta a comum.
func openNoWait(path string) (*os.File, error) {
	return os.Open(path)
}
