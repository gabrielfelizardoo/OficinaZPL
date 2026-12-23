package main

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/gabrielfelizardoo/oficinazpl/internal/bridge"
	"github.com/gabrielfelizardoo/oficinazpl/internal/designer"
	"github.com/gabrielfelizardoo/oficinazpl/internal/printer"
	"github.com/gabrielfelizardoo/oficinazpl/internal/zpl"
)

// ---------- integração com sites (ponte em 127.0.0.1) ----------

// printersTTL é quanto tempo a lista de impressoras do sistema vale para os sites: pedidos
// repetidos não rodam o lpstat (ou o PowerShell) a cada vez.
const printersTTL = 10 * time.Second

// listPrinters lista as impressoras do sistema (trocada nos testes).
var listPrinters = printer.List

type bridgeState struct {
	mu   sync.Mutex
	srv  *bridge.Server
	err  string
	asks *bridge.Approvals // sites esperando a resposta de quem está no computador

	listMu sync.Mutex
	list   []string
	listAt time.Time
}

type bridgeBackend struct{ a *App }

func (b bridgeBackend) Version() string        { return Version }
func (b bridgeBackend) CurrentPrinter() string { return b.a.currentPrinter() }

// Printers lista as impressoras para os sites (ponte e Browser Print). Diferente de
// App.Printers, não escolhe nem grava impressora: pedido de site não muda as preferências.
func (b bridgeBackend) Printers() []string {
	st := &b.a.bridge
	st.listMu.Lock()
	if st.list == nil || time.Since(st.listAt) > printersTTL {
		list, err := listPrinters()
		if err != nil || list == nil {
			list = []string{}
		}
		st.list, st.listAt = list, time.Now()
	}
	out := append([]string{}, st.list...)
	st.listMu.Unlock()
	b.a.mu.Lock()
	for _, np := range b.a.settings.NetPrinters {
		out = append(out, printer.NetPrefix+np.Name)
	}
	b.a.mu.Unlock()
	return out
}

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
	// antes de ler o ZPL: o trabalho montado na memória é o ZPL repetido a cada cópia
	if copies < 1 {
		copies = 1
	}
	if copies > bridge.MaxCopies {
		return "", fmt.Errorf("no máximo %d cópias por pedido", bridge.MaxCopies)
	}
	if int64(len(data))*int64(copies) > bridge.MaxJobBytes {
		return "", fmt.Errorf("o ZPL vezes as cópias passa de %d MB: mande menos cópias por pedido", bridge.MaxJobBytes>>20)
	}
	// ZPL vindo de um site: sem comandos que mudam a impressora para sempre.
	g := zpl.Guard(data)
	doc := zpl.Parse(string(g.Data))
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
	// etiquetas que saem de verdade: o ^PQ de cada formato vezes as cópias
	n := rawLabelCount(items)
	if n > bridge.MaxLabels || n*copies > bridge.MaxLabels {
		return "", fmt.Errorf("o pedido faria sair mais de %d etiquetas (contando o ^PQ do ZPL e as cópias): mande em partes menores", bridge.MaxLabels)
	}
	n *= copies
	job := zpl.Join(items, adj, copies)
	if err := a.sendJobTo(printerName, siteName(origin, title), []byte(job), labelsPerCopy(items), copies, zpl.SeparatorNone); err != nil {
		return "", err
	}
	if printerName == "" {
		printerName = a.currentPrinter()
	}
	msg := fmt.Sprintf("%s enviada%s para %s.", countText(n, "etiqueta"), pluralS(n), printerName)
	if len(g.Removed) > 0 {
		msg += " Comandos de configuração da impressora ignorados: " + strings.Join(g.Removed, ", ") + "."
	}
	return msg, nil
}

func (b bridgeBackend) PrintLibrary(origin, code string, quantity int, printerName string, vars map[string]string) (string, error) {
	li, err := b.a.StationFind(code)
	if err != nil {
		return "", fmt.Errorf("%w: %v", bridge.ErrNotFound, err)
	}
	// o trabalho na memória é a etiqueta repetida a cada unidade: confere antes de montar
	if it, ok := b.a.lib.Get(li.ID); ok && quantity > 0 {
		per := len(it.Raw)
		if it.Design != nil {
			if raws, _ := designer.Batch(*it.Design, designer.Values{Vars: vars, SeqStart: 1, SeqDigits: 3}, 1); len(raws) == 1 {
				per = len(raws[0])
			}
		}
		if int64(per)*int64(quantity) > bridge.MaxJobBytes {
			return "", fmt.Errorf("essa etiqueta vezes a quantidade passa de %d MB: mande menos etiquetas por pedido", bridge.MaxJobBytes>>20)
		}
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

// uiContext é o contexto da janela (nil antes de ela abrir).
func (a *App) uiContext() context.Context {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.ctx
}

// approvals é a fila de sites esperando resposta (a mesma para a ponte e o Browser Print).
// A tela recebe "ponte-pedido" com o site da vez, ou "" quando não há mais pedido aberto.
func (a *App) approvals() *bridge.Approvals {
	a.bridge.mu.Lock()
	defer a.bridge.mu.Unlock()
	if a.bridge.asks == nil {
		show := func(origin string) {
			if ctx := a.uiContext(); ctx != nil {
				wruntime.EventsEmit(ctx, "ponte-pedido", origin)
			}
		}
		raise := func() {
			if ctx := a.uiContext(); ctx != nil {
				wruntime.WindowUnminimise(ctx)
				wruntime.WindowShow(ctx)
			}
		}
		a.bridge.asks = bridge.NewApprovals(show, raise)
	}
	return a.bridge.asks
}

// Approve mostra a pergunta no app e espera a resposta (ou o tempo acabar, ou o site
// desistir: ctx). Pedidos de outros sites esperam a vez numa fila; um site recusado fica um
// tempo sem poder perguntar.
func (b bridgeBackend) Approve(ctx context.Context, origin string) bool {
	if b.a.uiContext() == nil {
		return false // sem janela, não há a quem perguntar
	}
	return b.a.approvals().AskContext(ctx, origin)
}

// Cooling diz se o site foi recusado há pouco (de castigo, sem poder perguntar de novo).
func (b bridgeBackend) Cooling(origin string) bool {
	return b.a.approvals().Cooling(origin)
}

// BridgeDecide é a resposta de quem está no computador: liberar ou não o site.
// Só vale para o site que está esperando resposta agora; qualquer outro é ignorado.
func (a *App) BridgeDecide(origin string, allow bool) {
	a.approvals().Decide(origin, allow, func() {
		a.mu.Lock()
		found := false
		for _, o := range a.settings.BridgeOrigins {
			found = found || o == origin
		}
		if !found {
			origins := slices.Clone(a.settings.BridgeOrigins) // lista nova (ver AddNetPrinter)
			a.settings.BridgeOrigins = append(origins, origin)
		}
		st := a.settings
		a.mu.Unlock()
		_ = a.store.SaveSettings(st)
	})
}

// ForgiveBridgeOrigin tira o castigo de um site recusado: ele pode perguntar de novo já
// (é o botão "Perguntar de novo" das Configurações). Vale para a ponte e o Browser Print.
func (a *App) ForgiveBridgeOrigin(origin string) Result {
	name := strings.TrimPrefix(strings.TrimPrefix(origin, "https://"), "http://")
	if !a.approvals().Forgive(origin) {
		return fail("%s não estava de castigo.", name)
	}
	return ok("%s pode perguntar de novo.", name)
}

// BridgeStatus é o que a tela de Configurações mostra.
type BridgeStatus struct {
	Enabled bool     `json:"enabled"`
	Running bool     `json:"running"`
	URL     string   `json:"url"`
	Origins []string `json:"origins"`
	Denied  []string `json:"denied"` // sites recusados há pouco (de castigo); nunca nil
	Error   string   `json:"error"`
}

func (a *App) GetBridgeStatus() BridgeStatus {
	a.mu.Lock()
	st := BridgeStatus{Enabled: a.settings.BridgeEnabled, Origins: append([]string{}, a.settings.BridgeOrigins...)}
	a.mu.Unlock()
	st.Denied = a.approvals().Denied()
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
	a.bridge.mu.Unlock()
	if srv != nil {
		srv.Refuse()
	}
	// quem estava esperando resposta recebe recusa, e a pergunta sai da tela
	a.approvals().CancelAll()
	if srv != nil {
		_ = srv.Stop()
	}
}
