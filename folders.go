package main

import "github.com/gabrielfelizardoo/oficinazpl/internal/backup"

// ---------- biblioteca: pastas ----------

// LibraryFolders lista as pastas da biblioteca ("Produtos", "Produtos/Motos"…).
func (a *App) LibraryFolders() []string { return a.lib.Folders() }

// CreateFolder cria uma pasta dentro de parent ("" = no começo da biblioteca).
func (a *App) CreateFolder(parent, name string) Result {
	p, err := a.lib.CreateFolder(parent, name)
	if err != nil {
		return fail("%v", err)
	}
	return Result{OK: true, Message: "Pasta criada.", ID: p}
}

// RenameFolder troca o nome de uma pasta; subpastas e etiquetas vão junto.
func (a *App) RenameFolder(path, name string) Result {
	p, err := a.lib.RenameFolder(path, name)
	if err != nil {
		return fail("%v", err)
	}
	return Result{OK: true, Message: "Pasta renomeada.", ID: p}
}

// DeleteFolder apaga a pasta; as etiquetas dela vão para a pasta de cima.
func (a *App) DeleteFolder(path string) Result {
	if r := a.safetyCopy(backup.BeforeFolder); !r.OK {
		return r
	}
	n, err := a.lib.DeleteFolder(path)
	if err != nil {
		return fail("%v", err)
	}
	if n == 0 {
		return ok("Pasta apagada.")
	}
	return ok("Pasta apagada. As etiquetas dela (%d) foram para a pasta de cima; nenhuma foi apagada.", n)
}

// MoveItems põe etiquetas numa pasta ("" = sem pasta).
func (a *App) MoveItems(ids []string, folder string) Result {
	if err := a.lib.MoveItems(ids, folder); err != nil {
		return fail("%v", err)
	}
	return ok("")
}
