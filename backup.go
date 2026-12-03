package main

import (
	_ "embed"
	"os/exec"
	goruntime "runtime"

	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed exemplos/aviso-fragil-100x150.zpl
var fragil100x150 string

// seedLibrary coloca as etiquetas prontas na biblioteca uma única vez (também para quem já usava o app).
// Se a pessoa apagar depois, elas não voltam.
func (a *App) seedLibrary() {
	const seedVersion = 1
	if a.settings.Seeded >= seedVersion {
		return
	}
	_, _ = a.lib.Add("FRÁGIL – 10 x 15", []string{"aviso", "frágil", "envio"}, fragil100x150, 100, 150, 1, 0)
	a.settings.Seeded = seedVersion
	_ = a.store.SaveSettings(a.settings)
}

// BackupStatus informa onde estão as cópias de segurança e se algo foi recuperado ao abrir.
type BackupStatus struct {
	Dir       string `json:"dir"`
	Count     int    `json:"count"`
	Last      string `json:"last"`
	Recovered string `json:"recovered"`
}

func (a *App) GetBackupStatus() BackupStatus {
	b := a.lib.Backups()
	return BackupStatus{Dir: b.Dir, Count: b.Count, Last: b.Last, Recovered: a.lib.Recovered}
}

// OpenBackupFolder abre a pasta das cópias no gerenciador de arquivos do sistema.
func (a *App) OpenBackupFolder() Result {
	dir := a.lib.Backups().Dir
	var cmd *exec.Cmd
	switch goruntime.GOOS {
	case "darwin":
		cmd = exec.Command("open", dir)
	case "windows":
		cmd = exec.Command("explorer", dir)
	default:
		cmd = exec.Command("xdg-open", dir)
	}
	if err := cmd.Start(); err != nil {
		return fail("não consegui abrir a pasta: %v", err)
	}
	return ok("")
}

// RestoreBackup traz de volta as etiquetas de uma cópia (as que já existem não se repetem).
func (a *App) RestoreBackup() Result {
	path, err := wruntime.OpenFileDialog(a.ctx, wruntime.OpenDialogOptions{
		Title:            "Restaurar cópia de segurança",
		DefaultDirectory: a.lib.Backups().Dir,
		Filters:          []wruntime.FileFilter{{DisplayName: "Biblioteca OficinaZPL (*.json)", Pattern: "*.json"}},
	})
	if err != nil || path == "" {
		return ok("")
	}
	res, err := a.lib.Import(path)
	if err != nil {
		return fail("%v", err)
	}
	if res.Added == 0 {
		return ok("Nada a restaurar: todas as etiquetas dessa cópia já estão na biblioteca.")
	}
	return ok("%d etiqueta(s) restaurada(s).", res.Added)
}
