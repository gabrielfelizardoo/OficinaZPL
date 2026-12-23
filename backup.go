package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"strings"

	"github.com/gabrielfelizardoo/oficinazpl/internal/backup"
	"github.com/gabrielfelizardoo/oficinazpl/internal/fsx"
	"github.com/gabrielfelizardoo/oficinazpl/internal/printer"
	"github.com/gabrielfelizardoo/oficinazpl/internal/store"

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
	backup.Status
	Recovered string `json:"recovered"`
}

func (a *App) GetBackupStatus() BackupStatus {
	return BackupStatus{Status: a.bkp.Status(), Recovered: a.lib.Recovered}
}

// ListBackups lista as cópias (deste computador e do segundo destino), da mais nova para a mais antiga.
func (a *App) ListBackups() []backup.Entry {
	list := a.bkp.List()
	if list == nil {
		list = []backup.Entry{}
	}
	return list
}

// BackupNow faz uma cópia agora.
func (a *App) BackupNow() Result {
	e, err := a.bkp.Snapshot(backup.Manual)
	if errors.Is(err, backup.ErrEmpty) {
		return ok("Ainda não há nada para copiar.")
	}
	if err != nil {
		return fail("não consegui fazer a cópia: %v", err)
	}
	msg := fmt.Sprintf("Cópia feita: %d etiqueta%s e as preferências.", e.Labels, pluralS(e.Labels))
	if st := a.bkp.Status(); st.ExtraDir != "" {
		if st.ExtraError != "" {
			msg += " Não foi para a segunda pasta: " + st.ExtraError + "."
		} else {
			msg += " Também foi para a segunda pasta."
		}
	}
	return ok("%s", msg)
}

// safetyCopy guarda o estado atual antes de uma ação arriscada. Se não conseguir, a ação não acontece.
func (a *App) safetyCopy(reason string) Result {
	if _, err := a.bkp.Snapshot(reason); err != nil && !errors.Is(err, backup.ErrEmpty) {
		return fail("não fiz nada: antes, eu precisava guardar uma cópia do estado atual e não consegui (%v)", err)
	}
	return ok("")
}

// OpenBackupFolder abre a pasta das cópias no gerenciador de arquivos do sistema.
func (a *App) OpenBackupFolder() Result {
	dir := a.bkp.Dir()
	_ = fsx.PrivateDir(dir)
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
		return fail("não consegui abrir a pasta: %s", errText(err))
	}
	return ok("")
}

// ChooseBackupExtraDir escolhe o segundo destino das cópias e já grava uma lá.
func (a *App) ChooseBackupExtraDir() Result {
	dir, err := wruntime.OpenDirectoryDialog(a.ctx, wruntime.OpenDialogOptions{
		Title:                "Escolha uma segunda pasta para as cópias (Google Drive, OneDrive, Dropbox, pen drive)",
		CanCreateDirectories: true,
	})
	if err != nil || dir == "" {
		return ok("")
	}
	if inside(dir, a.store.Dir()) {
		return fail("escolha uma pasta fora da pasta do app; a ideia é ter a cópia em outro lugar")
	}
	return a.setBackupExtra(dir)
}

// ClearBackupExtraDir para de copiar para a segunda pasta (as cópias que já estão lá ficam).
func (a *App) ClearBackupExtraDir() Result {
	r := a.setBackupExtra("")
	if r.OK {
		r.Message = "Pronto: as cópias não vão mais para a segunda pasta. As que já estão lá não foram apagadas."
	}
	return r
}

func (a *App) setBackupExtra(dir string) Result {
	a.mu.Lock()
	a.settings.BackupExtraDir = dir
	st := a.settings
	a.mu.Unlock()
	a.bkp.SetExtra(dir)
	if err := a.store.SaveSettings(st); err != nil {
		return fail("não consegui salvar a escolha: %v", err)
	}
	if dir == "" {
		return ok("")
	}
	if _, err := a.bkp.Snapshot(backup.Manual); err != nil && !errors.Is(err, backup.ErrEmpty) {
		return fail("não consegui fazer a cópia: %v", err)
	}
	if e := a.bkp.Status().ExtraError; e != "" {
		return fail("a pasta foi escolhida, mas %s", e)
	}
	return ok("Pronto: a cópia do dia também vai para %s.", filepath.Join(filepath.Base(dir), backup.ExtraSubdir))
}

func inside(path, dir string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// PickBackupFile escolhe uma cópia fora da lista (de outro computador, pen drive, ou um arquivo exportado).
func (a *App) PickBackupFile() (backup.Entry, error) {
	path, err := wruntime.OpenFileDialog(a.ctx, wruntime.OpenDialogOptions{
		Title:            "Escolha uma cópia de segurança",
		DefaultDirectory: a.bkp.Dir(),
		Filters:          []wruntime.FileFilter{{DisplayName: "Cópias da OficinaZPL (*.zip, *.json)", Pattern: "*.zip;*.json"}},
	})
	if err != nil || path == "" {
		return backup.Entry{}, nil
	}
	e, err := backup.Inspect(path)
	if err == nil {
		a.mu.Lock()
		a.pickedBackup = path
		a.mu.Unlock()
	}
	return e, err
}

// knownBackup diz se o caminho é uma cópia da lista ou a escolhida pela pessoa na janela do
// sistema. Restaurar não aceita um caminho qualquer vindo da tela.
func (a *App) knownBackup(path string) bool {
	a.mu.Lock()
	picked := a.pickedBackup
	a.mu.Unlock()
	if path != "" && path == picked {
		return true
	}
	for _, e := range a.bkp.List() {
		if e.Path == path {
			return true
		}
	}
	return false
}

// RestoreBackup traz de volta uma cópia.
//
//	mode "merge":   só acrescenta as etiquetas e pastas que faltam; nada é apagado.
//	mode "replace": a biblioteca volta a ser exatamente a da cópia (e as preferências, se withSettings).
//
// Antes de qualquer um dos dois, o estado atual é guardado numa cópia "antes de restaurar".
func (a *App) RestoreBackup(path, mode string, withSettings bool) Result {
	if !a.knownBackup(path) {
		return fail("escolha a cópia na lista ou em \"Usar uma cópia de outro lugar\"")
	}
	p, err := backup.Open(path)
	if err != nil {
		return fail("%v", err)
	}
	if r := a.safetyCopy(backup.BeforeRestore); !r.OK {
		return r
	}
	switch mode {
	case "merge":
		if p.Library == nil {
			return fail("esta cópia não tem etiquetas, só preferências; use \"Voltar tudo\" para trazer as preferências")
		}
		res, err := a.lib.RestoreMissing(p.Library) // as que já existem ficam; as que entram mantêm o ID
		if err != nil {
			return fail("%v", err)
		}
		if res.Added == 0 {
			return ok("Nada faltava: todas as etiquetas dessa cópia já estão na biblioteca. As pastas dela foram conferidas.")
		}
		return ok("%d etiqueta%s trazida%s de volta. Nada foi apagado.", res.Added, pluralS(res.Added), pluralS(res.Added))
	case "replace":
		var parts []string
		if p.Library != nil {
			n, err := a.lib.Replace(p.Library)
			if err != nil {
				return fail("%v", err)
			}
			parts = append(parts, fmt.Sprintf("a biblioteca voltou a ter %d etiqueta%s", n, pluralS(n)))
		}
		if withSettings && p.Settings != nil {
			if err := a.restoreSettings(p.Settings); err != nil {
				return fail("a biblioteca foi restaurada, mas as preferências não: %v", err)
			}
			parts = append(parts, "as preferências de impressão (rolos, calibração, velocidade, densidade) voltaram; servidor, sites autorizados, pasta monitorada, impressoras de rede e atualizações continuam como estavam")
		}
		if len(parts) == 0 {
			return fail("esta cópia não tem o que restaurar")
		}
		return ok("Pronto: %s. O estado de antes ficou guardado numa cópia \"antes de restaurar\".", strings.Join(parts, " e "))
	}
	return fail("modo de restauração desconhecido")
}

// netPrinterKnown diz se a impressora de rede (rede:nome) está cadastrada.
func netPrinterKnown(list []store.NetPrinter, queue string) bool {
	name := strings.TrimPrefix(queue, printer.NetPrefix)
	for _, p := range list {
		if p.Name == name {
			return true
		}
	}
	return false
}

// restoreSettings traz da cópia só as preferências de impressão (ver restorableSettings).
func (a *App) restoreSettings(data []byte) error {
	var from store.Settings
	if err := json.Unmarshal(data, &from); err != nil {
		return err
	}
	a.mu.Lock()
	s := restorableSettings(from, a.settings)
	a.mu.Unlock()
	if err := a.store.SaveSettings(s); err != nil {
		return err
	}
	fresh := a.store.LoadSettings() // completa campos novos e migra formatos antigos
	a.mu.Lock()
	a.settings = fresh
	a.mu.Unlock()
	return nil
}

// restorableSettings parte das preferências atuais e copia da cópia de segurança só o que é
// de impressão: rolos, calibração, impressora escolhida, linguagem de cada impressora,
// velocidade, densidade, separador, PDF, idioma e tema. O que abre o computador para fora
// (servidor e PIN, sites autorizados, Browser Print, pasta monitorada, impressoras de rede,
// atualizações) e onde ficam as cópias nunca vem de um arquivo: muda só nas telas do app.
// Um campo novo em store.Settings fica fora daqui até alguém decidir que pode voltar.
func restorableSettings(from, cur store.Settings) store.Settings {
	s := cur
	// impressora de rede da cópia só volta se estiver cadastrada aqui; senão fica a atual
	if !strings.HasPrefix(from.Printer, printer.NetPrefix) || netPrinterKnown(cur.NetPrinters, from.Printer) {
		s.Printer = from.Printer
	}
	s.Preset = from.Preset
	s.Sizes, s.Calibration = from.Sizes, from.Calibration
	s.CustomW, s.CustomH, s.CustomCol = from.CustomW, from.CustomH, from.CustomCol
	s.UpMM, s.RightMM = from.UpMM, from.RightMM
	s.Separator, s.PDF = from.Separator, from.PDF
	s.Speed, s.Darkness = from.Speed, from.Darkness
	s.Languages = from.Languages
	s.Language, s.Theme = from.Language, from.Theme
	s.StationQty = from.StationQty
	return s
}
