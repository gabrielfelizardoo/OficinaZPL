package main

import (
	"errors"
	"fmt"
	"sync"

	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/gabrielfelizardoo/oficinazpl/internal/browserprint"
)

// ---------- modo Browser Print ----------
//
// Responde nas portas do Zebra Browser Print para que sites feitos para ele imprimam
// pelo OficinaZPL. Usa a mesma autorização de sites da integração (bridge.go): um site
// liberado lá também imprime por aqui, e vice-versa.

// browserPrintSetupURL é a página que a pessoa abre uma vez para o navegador aceitar o https.
var browserPrintSetupURL = fmt.Sprintf("https://localhost:%d/ssl_support", browserprint.HTTPSPort)

const browserPrintLogSize = 30

type browserPrintState struct {
	mu  sync.Mutex
	srv *browserprint.Server
	err string
	log []browserprint.Event
}

// BrowserPrintStatus é o que a tela de Configurações mostra.
type BrowserPrintStatus struct {
	Enabled  bool                 `json:"enabled"`
	Running  bool                 `json:"running"`
	Error    string               `json:"error"`
	SetupURL string               `json:"setupUrl"`
	Log      []browserprint.Event `json:"log"`
}

func (a *App) GetBrowserPrintStatus() BrowserPrintStatus {
	a.mu.Lock()
	st := BrowserPrintStatus{Enabled: a.settings.BrowserPrintEnabled, SetupURL: browserPrintSetupURL}
	a.mu.Unlock()
	a.bprint.mu.Lock()
	st.Running = a.bprint.srv != nil && a.bprint.srv.Running()
	st.Error = a.bprint.err
	st.Log = append([]browserprint.Event{}, a.bprint.log...)
	a.bprint.mu.Unlock()
	return st
}

// SetBrowserPrint liga ou desliga o modo Browser Print.
func (a *App) SetBrowserPrint(enabled bool) Result {
	a.stopBrowserPrint()
	a.mu.Lock()
	a.settings.BrowserPrintEnabled = enabled
	st := a.settings
	a.mu.Unlock()
	_ = a.store.SaveSettings(st)
	if !enabled {
		return ok("Modo Browser Print desligado.")
	}
	if err := a.startBrowserPrint(); err != nil {
		return fail("%v", err)
	}
	return ok("Modo Browser Print ligado. Agora clique em Liberar no navegador.")
}

// OpenBrowserPrintSetup abre no navegador a página que faz ele aceitar o https do OficinaZPL.
func (a *App) OpenBrowserPrintSetup() {
	a.mu.Lock()
	ctx := a.ctx
	a.mu.Unlock()
	if ctx != nil {
		wruntime.BrowserOpenURL(ctx, browserPrintSetupURL)
	}
}

func (a *App) startBrowserPrint() error {
	srv := browserprint.New(bridgeBackend{a}, a.browserPrintEvent)
	err := srv.Start(a.store.Dir())
	a.bprint.mu.Lock()
	defer a.bprint.mu.Unlock()
	if err != nil {
		var pe browserprint.PortError
		if errors.As(err, &pe) {
			a.bprint.err = fmt.Sprintf("A porta %d já está em uso por outro programa, talvez o Zebra Browser Print. Feche esse programa e ligue de novo.", pe.Port)
		} else {
			a.bprint.err = "Não foi possível ligar: " + err.Error()
		}
		return errors.New(a.bprint.err)
	}
	a.bprint.err = ""
	a.bprint.srv = srv
	return nil
}

func (a *App) stopBrowserPrint() {
	a.bprint.mu.Lock()
	srv := a.bprint.srv
	a.bprint.srv = nil
	a.bprint.mu.Unlock()
	if srv != nil {
		srv.Refuse()
	}
	// quem espera resposta recebe recusa (e a pergunta sai da tela) antes de o servidor fechar
	a.approvals().CancelAll()
	if srv != nil {
		srv.Stop()
	}
}

// browserPrintEvent guarda uma linha do registro e avisa a tela.
func (a *App) browserPrintEvent(ev browserprint.Event) {
	a.bprint.mu.Lock()
	a.bprint.log = append([]browserprint.Event{ev}, a.bprint.log...)
	if len(a.bprint.log) > browserPrintLogSize {
		a.bprint.log = a.bprint.log[:browserPrintLogSize]
	}
	a.bprint.mu.Unlock()
	a.mu.Lock()
	ctx := a.ctx
	a.mu.Unlock()
	if ctx != nil {
		wruntime.EventsEmit(ctx, "browserprint", ev)
	}
}
