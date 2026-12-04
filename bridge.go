package main

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"time"

	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/gabrielfelizardoo/oficinazpl/internal/bridge"
	"github.com/gabrielfelizardoo/oficinazpl/internal/zpl"
)

// ---------- integração com sites (ponte em 127.0.0.1) ----------

// Quanto tempo um site espera a pessoa responder "Permitir" antes de receber recusa.
const approveTimeout = 2 * time.Minute

// pendingApproval é uma pergunta aberta para um site; várias requisições dele esperam a mesma resposta.
type pendingApproval struct {
	done  chan struct{}
	allow bool
}

type bridgeState struct {
	mu      sync.Mutex
	srv     *bridge.Server
	err     string
	pending map[string]*pendingApproval
	denied  map[string]bool // recusados nesta sessão: não pergunta de novo até reabrir o app
}

type bridgeBackend struct{ a *App }

func (b bridgeBackend) Version() string        { return Version }
func (b bridgeBackend) CurrentPrinter() string { return b.a.currentPrinter() }
func (b bridgeBackend) Printers() []string     { return b.a.Printers() }

// siteName mostra o site no histórico: "Site pgdash.app".
func siteName(origin, title string) string {
	name := "Programa local"
	if u, err := url.Parse(origin); err == nil && u.Host != "" {
		name = "Site " + u.Host
	}
	if title != "" {
		name += ": " + title
	}
	return name
}

func (b bridgeBackend) PrintZPL(origin, title string, data []byte, printerName string, copies int) (string, error) {
	a := b.a
	doc := zpl.Parse(string(data))
	if len(doc.Labels) == 0 {
		return "", errors.New("o ZPL não tem etiquetas (^XA ... ^XZ)")
	}
	a.mu.Lock()
	adj := a.settings.Adjust()
	if printerName != "" { // calibração da impressora pedida pelo site, não da escolhida na tela
		adj = a.settings.AdjustFor(printerName)
	}
	a.mu.Unlock()
	items := zpl.BuildJob(doc.Labels, zpl.JobOptions{Adjust: adj})
	job := zpl.Join(doc.Preamble, items, adj, copies)
	if err := a.sendJobTo(printerName, siteName(origin, title), []byte(job), len(items), copies, zpl.SeparatorNone); err != nil {
		return "", err
	}
	if printerName == "" {
		printerName = a.currentPrinter()
	}
	n := len(items) * copies
	return fmt.Sprintf("%s enviada%s para %s.", countText(n, "etiqueta"), pluralS(n), printerName), nil
}

func (b bridgeBackend) PrintLibrary(origin, code string, quantity int, printerName string, vars map[string]string) (string, error) {
	li, err := b.a.StationFind(code)
	if err != nil {
		return "", fmt.Errorf("%w: %v", bridge.ErrNotFound, err)
	}
	r := b.a.stationPrintTo(QueueItem{ID: li.ID, Quantity: quantity, Vars: vars}, printerName)
	if !r.OK {
		return "", errors.New(r.Message)
	}
	return r.Message, nil
}

func (b bridgeBackend) Allowed(origin string) bool {
	b.a.mu.Lock()
	defer b.a.mu.Unlock()
	for _, o := range b.a.settings.BridgeOrigins {
		if o == origin {
			return true
		}
	}
	return false
}

// Approve mostra a pergunta no app e espera a resposta (ou o tempo acabar).
func (b bridgeBackend) Approve(origin string) bool {
	a := b.a
	st := &a.bridge
	st.mu.Lock()
	if st.denied[origin] {
		st.mu.Unlock()
		return false
	}
	p, asking := st.pending[origin]
	if !asking {
		p = &pendingApproval{done: make(chan struct{})}
		if st.pending == nil {
			st.pending = map[string]*pendingApproval{}
		}
		st.pending[origin] = p
	}
	st.mu.Unlock()
	if !asking {
		a.mu.Lock()
		ctx := a.ctx
		a.mu.Unlock()
		if ctx == nil {
			return false
		}
		wruntime.WindowUnminimise(ctx)
		wruntime.WindowShow(ctx)
		wruntime.EventsEmit(ctx, "ponte-pedido", origin)
	}
	select {
	case <-p.done:
		return p.allow
	case <-time.After(approveTimeout):
		return false
	}
}

// BridgeDecide é a resposta de quem está no computador: liberar ou não o site.
func (a *App) BridgeDecide(origin string, allow bool) {
	if allow {
		a.mu.Lock()
		found := false
		for _, o := range a.settings.BridgeOrigins {
			found = found || o == origin
		}
		if !found {
			a.settings.BridgeOrigins = append(a.settings.BridgeOrigins, origin)
		}
		st := a.settings
		a.mu.Unlock()
		_ = a.store.SaveSettings(st)
	}
	s := &a.bridge
	s.mu.Lock()
	if !allow {
		if s.denied == nil {
			s.denied = map[string]bool{}
		}
		s.denied[origin] = true
	}
	if p, ok := s.pending[origin]; ok {
		p.allow = allow
		close(p.done)
		delete(s.pending, origin)
	}
	s.mu.Unlock()
}

// BridgeStatus é o que a tela de Configurações mostra.
type BridgeStatus struct {
	Enabled bool     `json:"enabled"`
	Running bool     `json:"running"`
	URL     string   `json:"url"`
	Origins []string `json:"origins"`
	Error   string   `json:"error"`
}

func (a *App) GetBridgeStatus() BridgeStatus {
	a.mu.Lock()
	st := BridgeStatus{Enabled: a.settings.BridgeEnabled, Origins: append([]string{}, a.settings.BridgeOrigins...)}
	a.mu.Unlock()
	a.bridge.mu.Lock()
	if a.bridge.srv != nil && a.bridge.srv.Running() {
		st.Running = true
		st.URL = fmt.Sprintf("http://127.0.0.1:%d", a.bridge.srv.Port())
	}
	st.Error = a.bridge.err
	a.bridge.mu.Unlock()
	return st
}

// SetBridge liga ou desliga a integração com sites.
func (a *App) SetBridge(enabled bool) Result {
	a.stopBridge()
	a.mu.Lock()
	a.settings.BridgeEnabled = enabled
	st := a.settings
	a.mu.Unlock()
	_ = a.store.SaveSettings(st)
	if !enabled {
		return ok("Integração com sites desligada.")
	}
	if err := a.startBridge(); err != nil {
		return fail("%v", err)
	}
	return ok("Integração com sites ligada em http://127.0.0.1:%d.", bridge.DefaultPort)
}

// RemoveBridgeOrigin tira a autorização de um site.
func (a *App) RemoveBridgeOrigin(origin string) Result {
	a.mu.Lock()
	var keep []string
	for _, o := range a.settings.BridgeOrigins {
		if o != origin {
			keep = append(keep, o)
		}
	}
	a.settings.BridgeOrigins = keep
	st := a.settings
	a.mu.Unlock()
	_ = a.store.SaveSettings(st)
	return ok("%s não pode mais imprimir por aqui.", strings.TrimPrefix(strings.TrimPrefix(origin, "https://"), "http://"))
}

func (a *App) startBridge() error {
	srv := bridge.New(bridgeBackend{a})
	err := srv.Start(bridge.DefaultPort)
	a.bridge.mu.Lock()
	defer a.bridge.mu.Unlock()
	if err != nil {
		a.bridge.err = fmt.Sprintf("A porta %d já está em uso por outro programa.", bridge.DefaultPort)
		return errors.New(a.bridge.err)
	}
	a.bridge.err = ""
	a.bridge.srv = srv
	return nil
}

func (a *App) stopBridge() {
	a.bridge.mu.Lock()
	srv := a.bridge.srv
	a.bridge.srv = nil
	// quem estava esperando resposta recebe recusa
	for o, p := range a.bridge.pending {
		close(p.done)
		delete(a.bridge.pending, o)
	}
	a.bridge.mu.Unlock()
	if srv != nil {
		_ = srv.Stop()
	}
}
