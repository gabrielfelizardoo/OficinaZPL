package main

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/gabrielfelizardoo/oficinazpl/internal/store"
)

func bridgeTestApp(t *testing.T) *App {
	t.Helper()
	t.Setenv("OFICINAZPL_DADOS", t.TempDir())
	return &App{store: store.Open(), settings: store.Settings{}}
}

// A resposta "Permitir" só vale para o site que está esperando: chamar BridgeDecide para
// outro endereço não autoriza ninguém.
func TestBridgeDecideOnlyAnswersThePendingSite(t *testing.T) {
	a := bridgeTestApp(t)
	b := bridgeBackend{a}
	a.BridgeDecide("https://intruso.exemplo", true)
	if b.Allowed("https://intruso.exemplo") {
		t.Fatal("liberou um site que não pediu nada")
	}

	got := make(chan bool, 1)
	go func() { got <- a.approvals().Ask("https://loja.exemplo") }()
	deadline := time.Now().Add(2 * time.Second)
	for !a.approvals().Pending("https://loja.exemplo") {
		if time.Now().After(deadline) {
			t.Fatal("o pedido não chegou")
		}
		time.Sleep(time.Millisecond)
	}
	a.BridgeDecide("https://intruso.exemplo", true)
	if b.Allowed("https://intruso.exemplo") || !a.approvals().Pending("https://loja.exemplo") {
		t.Fatal("a resposta para outro site mexeu no pedido aberto")
	}
	a.BridgeDecide("https://loja.exemplo", true)
	select {
	case ok := <-got:
		if !ok {
			t.Fatal("o site deveria ser liberado")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("o site ficou esperando")
	}
	if !b.Allowed("https://loja.exemplo") {
		t.Fatal("o site liberado deveria estar na lista")
	}
	saved := a.store.LoadSettings().BridgeOrigins
	if len(saved) != 1 || saved[0] != "https://loja.exemplo" {
		t.Fatalf("lista gravada errada: %v", saved)
	}
	// sem janela não há a quem perguntar
	if b.Approve(context.Background(), "https://outra.exemplo") {
		t.Fatal("sem janela o pedido deveria ser recusado")
	}
}

// A lista de impressoras para os sites vem de uma cópia recente (sem rodar o lpstat a
// cada pedido) e nunca escolhe nem grava a impressora do app.
func TestBridgePrintersAreCachedAndChooseNothing(t *testing.T) {
	a := bridgeTestApp(t)
	a.settings.NetPrinters = []store.NetPrinter{{Name: "Expedição", Host: "192.168.0.50", Port: 9100}}
	calls := 0
	old := listPrinters
	listPrinters = func() ([]string, error) { calls++; return []string{"Elgin_L42DT"}, nil }
	defer func() { listPrinters = old }()
	b := bridgeBackend{a}
	for i := 0; i < 20; i++ {
		list := b.Printers()
		if strings.Join(list, ",") != "Elgin_L42DT,rede:Expedição" {
			t.Fatalf("lista errada: %v", list)
		}
	}
	if calls != 1 {
		t.Fatalf("listou as impressoras do sistema %d vezes", calls)
	}
	if a.settings.Printer != "" || a.store.HasSettings() {
		t.Fatalf("pedido de site escolheu impressora: %q", a.settings.Printer)
	}
	a.bridge.listAt = time.Now().Add(-printersTTL - time.Second)
	b.Printers()
	if calls != 2 {
		t.Fatal("depois do prazo a lista deveria ser lida de novo")
	}
	listPrinters = func() ([]string, error) { return nil, errors.New("sem CUPS") }
	a.bridge.listAt = time.Time{}
	if list := b.Printers(); len(list) != 1 {
		t.Fatalf("sem impressoras do sistema, ficam as de rede: %v", list)
	}
}

// ZPL × cópias grande demais é recusado antes de montar o trabalho na memória.
func TestBridgePrintZPLLimitsJobSize(t *testing.T) {
	a := bridgeTestApp(t)
	b := bridgeBackend{a}
	big := []byte("^XA^FD" + strings.Repeat("A", 1<<20) + "^FS^XZ")
	if _, err := b.PrintZPL("https://loja.exemplo", "", big, "", 999); err == nil || !strings.Contains(err.Error(), "MB") {
		t.Fatalf("1 MB × 999 cópias deveria ser recusado: %v", err)
	}
	if _, err := b.PrintZPL("https://loja.exemplo", "", []byte("^XA^XZ"), "", 5000); err == nil || !strings.Contains(err.Error(), "cópias") {
		t.Fatalf("cópias demais deveriam ser recusadas: %v", err)
	}
	// dentro do limite segue para a impressão (aqui sem impressora escolhida)
	if _, err := b.PrintZPL("https://loja.exemplo", "", []byte("^XA^XZ"), "", 3); err == nil || strings.Contains(err.Error(), "MB") {
		t.Fatalf("pedido pequeno não deveria esbarrar no limite: %v", err)
	}
}

// ZPL de site passa pelo filtro: comandos que mudam a impressora para sempre não chegam
// nela, e o ^PQ do próprio ZPL conta no limite de etiquetas.
func TestBridgePrintZPLGuardsCommands(t *testing.T) {
	a, p := newServerApp(t)
	b := bridgeBackend{a}
	data := []byte("^XA^NC1^NPP^FO10,10^FDcaixa^FS^JUS^XZ\n! U1 setvar \"ip.addr\" \"10.0.0.9\"\n")
	msg, err := b.PrintZPL("https://loja.exemplo", "pedido", data, "", 1)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(msg, "ignorados") {
		t.Fatalf("a mensagem deveria contar o que saiu: %q", msg)
	}
	jobs := waitJobs(p, 1)
	if len(jobs) != 1 {
		t.Fatalf("esperava 1 trabalho, veio %d", len(jobs))
	}
	got := string(jobs[0])
	for _, bad := range []string{"^JUS", "^NC", "^NP", "setvar", "ip.addr"} {
		if strings.Contains(got, bad) {
			t.Fatalf("%q chegou na impressora: %q", bad, got)
		}
	}
	if !strings.Contains(got, "^FDcaixa^FS") {
		t.Fatalf("a etiqueta deveria sair: %q", got)
	}

	if _, err := b.PrintZPL("https://loja.exemplo", "", []byte("^XA^FDx^FS^PQ20000^XZ"), "", 1); err == nil || !strings.Contains(err.Error(), "etiquetas") {
		t.Fatalf("^PQ acima do limite deveria ser recusado: %v", err)
	}
	if _, err := b.PrintZPL("https://loja.exemplo", "", []byte("^XA^FDx^FS^PQ100^XZ"), "", 200); err == nil || !strings.Contains(err.Error(), "etiquetas") {
		t.Fatalf("^PQ × cópias acima do limite deveria ser recusado: %v", err)
	}
	if n := len(waitJobs(p, 2)); n != 1 {
		t.Fatalf("pedido recusado não pode imprimir: %d trabalhos", n)
	}
}

// Recusado há pouco: a tela vê o castigo, e "Perguntar de novo" tira ele na hora.
func TestBridgeForgiveClearsTheDenyCooldown(t *testing.T) {
	a := bridgeTestApp(t)
	if st := a.GetBridgeStatus(); st.Denied == nil || len(st.Denied) != 0 {
		t.Fatalf("sem recusas a lista deveria ser vazia e não nil: %#v", st.Denied)
	}
	got := make(chan bool, 1)
	go func() { got <- a.approvals().Ask("https://loja.exemplo") }()
	deadline := time.Now().Add(2 * time.Second)
	for !a.approvals().Pending("https://loja.exemplo") {
		if time.Now().After(deadline) {
			t.Fatal("o pedido não chegou")
		}
		time.Sleep(time.Millisecond)
	}
	a.BridgeDecide("https://loja.exemplo", false)
	<-got
	st := a.GetBridgeStatus()
	if len(st.Denied) != 1 || st.Denied[0] != "https://loja.exemplo" {
		t.Fatalf("o site recusado deveria aparecer no status: %v", st.Denied)
	}
	raw, _ := json.Marshal(st)
	if !strings.Contains(string(raw), `"denied":["https://loja.exemplo"]`) {
		t.Fatalf("o campo denied vai para a tela em JSON: %s", raw)
	}
	if r := a.ForgiveBridgeOrigin("https://loja.exemplo"); !r.OK {
		t.Fatalf("deveria tirar o castigo: %+v", r)
	}
	if r := a.ForgiveBridgeOrigin("https://loja.exemplo"); r.OK {
		t.Fatal("sem castigo não há o que tirar")
	}
	if st := a.GetBridgeStatus(); len(st.Denied) != 0 {
		t.Fatalf("depois de perdoar a lista deveria esvaziar: %v", st.Denied)
	}
}

// Desligar a integração ou o Browser Print recusa quem espera antes de fechar o servidor.
func TestStopCancelsPendingQuestionsFirst(t *testing.T) {
	for name, stop := range map[string]func(*App){
		"ponte":         func(a *App) { a.stopBridge() },
		"browser print": func(a *App) { a.stopBrowserPrint() },
	} {
		a := bridgeTestApp(t)
		got := make(chan bool, 1)
		go func() { got <- a.approvals().Ask("https://loja.exemplo") }()
		deadline := time.Now().Add(2 * time.Second)
		for !a.approvals().Pending("https://loja.exemplo") {
			if time.Now().After(deadline) {
				t.Fatalf("%s: o pedido não chegou", name)
			}
			time.Sleep(time.Millisecond)
		}
		stop(a)
		select {
		case allowed := <-got:
			if allowed {
				t.Fatalf("%s: quem espera não pode ser liberado ao desligar", name)
			}
		case <-time.After(time.Second):
			t.Fatalf("%s: a pergunta ficou aberta depois de desligar", name)
		}
		if a.approvals().Pending("https://loja.exemplo") {
			t.Fatalf("%s: a pergunta deveria sair da tela", name)
		}
	}
}
