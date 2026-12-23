package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/gabrielfelizardoo/oficinazpl/internal/update"
)

// updatePublicKey confere a assinatura das versões. A chave privada fica só no GitHub.
// Compilações de teste trocam esta chave por uma de teste (-X main.updatePublicKey=...).
var updatePublicKey = productionUpdateKey

// productionUpdateKey é a chave pública das versões publicadas.
const productionUpdateKey = "jZzy2KU9CN19/4fIrRWVx1U/IoX4IX1JmYZBNbFDBV8="

// testBuild diz se é uma compilação de teste (com chave de teste). Só nela valem os modos
// de autoteste e o endereço de atualização trocado pela variável de ambiente.
func testBuild() bool { return updatePublicKey != productionUpdateKey }

func updateURL() string {
	if u := os.Getenv("OZPL_ATUALIZACAO_URL"); u != "" && testBuild() {
		return u // só para testes; a assinatura continua obrigatória
	}
	return update.DefaultURL
}

func updateCacheDir() string {
	base, err := os.UserCacheDir()
	if err != nil {
		// sem pasta de cache: uma pasta temporária só deste usuário, nunca uma fixa em /tmp
		if d, err := os.MkdirTemp("", "OficinaZPL-atualizacao-"); err == nil {
			return d
		}
		base = os.TempDir()
	}
	return filepath.Join(base, "OficinaZPL", "atualizacao")
}

// UpdateInfo é o que a tela mostra sobre atualizações.
type UpdateInfo struct {
	Current    string `json:"current"`
	Available  bool   `json:"available"`
	Version    string `json:"version"`
	CanInstall bool   `json:"canInstall"`
	Reason     string `json:"reason"`
	Error      string `json:"error"`
	Off        bool   `json:"off"`
}

// CheckUpdate procura versão nova. Ao abrir o app (manual = false) respeita a opção de desligar.
func (a *App) CheckUpdate(manual bool) UpdateInfo {
	a.mu.Lock()
	off := a.settings.UpdatesOff
	a.mu.Unlock()
	info := UpdateInfo{Current: Version, Off: off}
	if off && !manual {
		return info
	}
	if Version == "dev" && updateURL() == update.DefaultURL {
		if manual {
			info.Error = "Esta é uma versão de desenvolvimento; ela não se atualiza sozinha."
		}
		return info
	}
	rel, err := update.Check(context.Background(), updateURL(), Version, updatePublicKey)
	if err != nil {
		if manual {
			info.Error = err.Error()
		}
		return info
	}
	if rel == nil {
		return info
	}
	a.mu.Lock()
	a.release = rel
	a.mu.Unlock()
	info.Available, info.Version = true, rel.Version
	info.CanInstall, info.Reason = update.CanInstall()
	return info
}

// SetUpdatesOff liga ou desliga a procura de atualizações ao abrir.
func (a *App) SetUpdatesOff(off bool) Result {
	a.mu.Lock()
	a.settings.UpdatesOff = off
	st := a.settings
	a.mu.Unlock()
	if err := a.store.SaveSettings(st); err != nil {
		return fail("não consegui salvar: %v", err)
	}
	return ok("")
}

// InstallUpdate baixa a versão nova, confere a assinatura, troca o app e abre a versão nova.
func (a *App) InstallUpdate() Result {
	a.mu.Lock()
	rel := a.release
	a.mu.Unlock()
	if rel == nil {
		return fail("nenhuma atualização encontrada; clique em Procurar agora")
	}
	if okInstall, reason := update.CanInstall(); !okInstall {
		return fail("%s", reason)
	}
	// não troca o app no meio de uma impressão
	for i := 0; a.printing.Load() > 0; i++ {
		if i > 300 {
			return fail("há uma impressão em andamento; tente de novo quando ela terminar")
		}
		time.Sleep(100 * time.Millisecond)
	}
	last := -1
	path, err := update.Download(context.Background(), rel, updateCacheDir(), func(done, total int64) {
		if pct := int(done * 100 / max(total, 1)); pct != last {
			last = pct
			wruntime.EventsEmit(a.ctx, "atualizacao", pct)
		}
	})
	if err != nil {
		return fail("%v", err)
	}
	// A partir daqui nenhum trabalho novo entra; quem já entrou termina antes da troca.
	a.updating.Store(true)
	for i := 0; a.printing.Load() > 0; i++ {
		if i > 300 {
			a.updating.Store(false)
			return fail("há uma impressão em andamento; tente de novo quando ela terminar")
		}
		time.Sleep(100 * time.Millisecond)
	}
	a.mu.Lock()
	wasWatch, wasServer := a.watcher != nil, a.srv != nil
	a.mu.Unlock()
	a.stopWatch()
	a.stopServer()
	if err := update.Apply(path, rel.Files[rel.Asset].SHA256, nil); err != nil {
		// a versão atual continua; a pasta e o servidor voltam a funcionar como estavam
		a.updating.Store(false)
		a.restartAfterUpdate(wasWatch, wasServer)
		return fail("não consegui instalar a atualização: %v", err)
	}
	go func() {
		time.Sleep(400 * time.Millisecond)
		wruntime.Quit(a.ctx)
	}()
	return ok("Atualizando para a versão %s…", rel.Version)
}

// restartAfterUpdate religa a pasta monitorada e o servidor que estavam ligados antes de uma
// troca de versão que falhou.
func (a *App) restartAfterUpdate(watchOn, serverOn bool) {
	if watchOn {
		if err := a.startWatch(); err != nil {
			a.addNotice(false, err.Error())
		}
	}
	if serverOn {
		if err := a.startServer(); err != nil {
			a.addNotice(false, err.Error())
		}
	}
}

// selfTestUpdate é usado pela compilação do GitHub para testar a troca de verdade, sem janela:
// procura a versão nova em manifestURL, baixa, troca o app e abre a versão nova, que grava a
// versão dela em marker.
func selfTestUpdate(manifestURL, marker string) int {
	rel, err := update.Check(context.Background(), manifestURL, Version, updatePublicKey)
	if err != nil || rel == nil {
		fmt.Fprintln(os.Stderr, "autoteste: nenhuma versão nova:", err)
		return 1
	}
	if okInstall, reason := update.CanInstall(); !okInstall {
		fmt.Fprintln(os.Stderr, "autoteste:", reason)
		return 1
	}
	path, err := update.Download(context.Background(), rel, updateCacheDir(), nil)
	if err != nil {
		fmt.Fprintln(os.Stderr, "autoteste:", err)
		return 1
	}
	if err := update.Apply(path, rel.Files[rel.Asset].SHA256, []string{"--autoteste-confirmar", marker}); err != nil {
		fmt.Fprintln(os.Stderr, "autoteste:", err)
		return 1
	}
	fmt.Println("autoteste: trocado de", Version, "para", rel.Version, "(", strings.TrimSpace(rel.Asset), ")")
	return 0
}
