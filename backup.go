package main

import (
	_ "embed"
	"os/exec"
	goruntime "runtime"
	"strings"

	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed exemplos/aviso-fragil-100x150.zpl
var fragil100x150 string

const fragilName = "FRÁGIL – 10 x 15"

// seedLibrary coloca as etiquetas prontas na biblioteca uma única vez (também para quem já usava o app).
// Se a pessoa apagar depois, elas não voltam. Quando o desenho de uma etiqueta pronta melhora, a
// versão antiga é trocada pela nova, desde que a pessoa não tenha editado a etiqueta.
func (a *App) seedLibrary() {
	const seedVersion = 3
	if a.settings.Seeded >= seedVersion {
		return
	}
	found := false
	for _, it := range a.lib.Items() {
		if it.Name != fragilName {
			continue
		}
		found = true
		if isOldFragil(it.Raw) {
			_, _ = a.lib.UpdateContent(it.ID, fragil100x150)
		}
	}
	if !found && a.settings.Seeded < 1 {
		_, _ = a.lib.Add(fragilName, []string{"aviso", "frágil", "envio"}, fragil100x150, 100, 150, 1, 0)
	}
	a.settings.Seeded = seedVersion
	_ = a.store.SaveSettings(a.settings)
}

// isOldFragil reconhece as versões anteriores da etiqueta FRÁGIL: a primeira (setas de linha) e a
// com o título em imagem (^GFA). Etiquetas editadas pela pessoa não batem com nenhuma e ficam como estão.
func isOldFragil(raw string) bool {
	first := strings.Contains(raw, "^FDFRÁGIL^FS") && strings.Contains(raw, "^GD60,60,14,B,R") && !strings.Contains(raw, "^GFA")
	imageTitle := strings.HasPrefix(raw, "^XA^CI28^PW800^LL1200\n^FO20,20^GB760,1160,8^FS\n^FO20,20^GFA") && strings.Contains(raw, "^FDMANUSEIE COM CUIDADO^FS")
	return (first || imageTitle) && raw != fragil100x150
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
