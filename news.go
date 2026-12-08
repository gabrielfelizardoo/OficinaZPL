package main

import "github.com/gabrielfelizardoo/oficinazpl/internal/update"

// ---------- novidades ----------
//
// Depois de uma atualização, a primeira abertura mostra o que mudou. Os textos ficam na
// interface (frontend/src/novidades.js); aqui só se decide se a janela abre e a partir
// de qual versão.

// NewsInfo diz à tela se mostra as novidades ao abrir.
type NewsInfo struct {
	Show bool `json:"show"`
	// Since é a última versão vista: a tela mostra as mais novas que ela. "" = todas as da lista.
	Since   string `json:"since"`
	Current string `json:"current"`
}

// newsDecision decide se as novidades aparecem ao abrir.
//   - versão de teste ("dev"): nunca aparece sozinha;
//   - já viu esta versão (ou uma mais nova): não aparece;
//   - nunca viu nenhuma: aparece só para quem já usava o app (veio de uma versão de antes
//     da tela de novidades); quem acabou de instalar não precisa saber o que mudou.
func newsDecision(version, seen string, usedBefore bool) NewsInfo {
	info := NewsInfo{Current: version}
	if version == "dev" {
		return info
	}
	if seen == "" {
		info.Show = usedBefore
		return info
	}
	if update.Newer(version, seen) {
		info.Show, info.Since = true, seen
	}
	return info
}

// WhatsNew diz se a janela de novidades abre agora e já marca esta versão como vista:
// as novidades aparecem uma vez só. Para ver de novo: Configurações → Atualizações.
func (a *App) WhatsNew() NewsInfo {
	a.mu.Lock()
	info := newsDecision(Version, a.settings.NewsSeen, a.usedBefore)
	mark := Version != "dev" && a.settings.NewsSeen != Version && !update.Newer(a.settings.NewsSeen, Version)
	if mark {
		a.settings.NewsSeen = Version
	}
	st := a.settings
	a.mu.Unlock()
	if mark {
		_ = a.store.SaveSettings(st)
	}
	return info
}
