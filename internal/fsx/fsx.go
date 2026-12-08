// Package fsx grava arquivos do app de forma segura.
package fsx

import (
	"os"
	"path/filepath"
)

// WriteAtomic grava data em path sem nunca deixar o arquivo pela metade: escreve num
// temporário com nome aleatório na mesma pasta (criado do zero, então não segue um link
// que alguém tenha deixado ali), força a gravação no disco e só então troca de nome.
// perm vale para o arquivo final (0o600 para os dados do app).
func WriteAtomic(path string, data []byte, perm os.FileMode) error {
	f, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	tmp := f.Name()
	ok := false
	defer func() {
		if !ok {
			_ = f.Close()
			_ = os.Remove(tmp)
		}
	}()
	if _, err := f.Write(data); err != nil {
		return err
	}
	if err := f.Sync(); err != nil {
		return err
	}
	if err := f.Chmod(perm); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		ok = true
		return err
	}
	ok = true
	return nil
}

// PrivateDir cria a pasta (e as de cima, se faltarem) só para o usuário atual e acerta a
// permissão de uma pasta que já existia com outra. No Windows a permissão não muda nada.
func PrivateDir(dir string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	return os.Chmod(dir, 0o700)
}
