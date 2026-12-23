package browserprint

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type fake struct {
	allowed  map[string]bool
	approve  bool
	asked    []string
	printed  []string
	printers []string
	current  string
	listed   int // quantas vezes a lista de impressoras foi pedida
	cooling  map[string]bool
	recusa   bool // a pessoa recusa o site: ele fica de castigo
}

func (f *fake) Version() string        { return "9.9.9" }
func (f *fake) CurrentPrinter() string { return f.current }
func (f *fake) Printers() []string     { f.listed++; return f.printers }
func (f *fake) PrintZPL(origin, title string, zpl []byte, printer string, copies int) (string, error) {
	f.printed = append(f.printed, origin+"|"+printer+"|"+string(zpl))
	return "1 etiqueta enviada para Elgin_L42DT.", nil
}
func (f *fake) Allowed(o string) bool { return f.allowed[o] }
func (f *fake) Approve(ctx context.Context, o string) bool {
	f.asked = append(f.asked, o)
	if f.approve {
		f.allowed[o] = true
	}
	if !f.approve && f.recusa {
		if f.cooling == nil {
			f.cooling = map[string]bool{}
		}
		f.cooling[o] = true
	}
	return f.approve
}
func (f *fake) Cooling(o string) bool { return f.cooling[o] }

const site = "https://www.loja-exemplo.com.br"

func newFake() *fake {
	return &fake{allowed: map[string]bool{site: true}, printers: []string{"Elgin_L42DT", "rede:Expedição"}, current: "Elgin_L42DT"}
}

func do(t *testing.T, h http.Handler, method, path, origin, host, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Host = host
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	// a biblioteca do Browser Print manda JSON como texto simples
	req.Header.Set("Content-Type", "text/plain;charset=UTF-8")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestAvailableListsAppPrintersWithTheirRealNames(t *testing.T) {
	f := newFake()
	var events []Event
	h := New(f, func(e Event) { events = append(events, e) }).Handler(HTTPSPort)
	rec := do(t, h, "GET", "/available", site, "localhost:9101", "")
	if rec.Code != 200 {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	var out struct{ Printer []Device }
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if len(out.Printer) != 2 || out.Printer[0].Name != "Elgin_L42DT" || out.Printer[0].Connection != "driver" ||
		out.Printer[1].Connection != "network" || out.Printer[0].DeviceType != "printer" {
		t.Fatalf("lista errada: %+v", out.Printer)
	}
	if out.Printer[0].Manufacturer == "Zebra Technologies" {
		t.Fatal("não pode dizer que a impressora é Zebra")
	}
	if rec.Header().Get("Access-Control-Allow-Origin") != site {
		t.Fatal("faltou o CORS para o site")
	}
	if len(events) != 1 || !events[0].OK || events[0].Site != "www.loja-exemplo.com.br" {
		t.Fatalf("registro errado: %+v", events)
	}
}

// Sites que imprimem na primeira impressora da lista precisam receber a escolhida no app,
// mesmo quando ela não vem primeiro em ordem alfabética.
func TestAvailableListsTheAppPrinterFirst(t *testing.T) {
	f := newFake()
	f.printers = []string{"EPSON_L805", "L42DT_Elgin_ZPL", "rede:Expedição"}
	f.current = "L42DT_Elgin_ZPL"
	h := New(f, nil).Handler(HTTPSPort)
	var out struct{ Printer, DeviceList []Device }
	rec := do(t, h, "GET", "/available", site, "localhost:9101", "")
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, d := range out.Printer {
		names = append(names, d.Name)
	}
	if strings.Join(names, ",") != "L42DT_Elgin_ZPL,EPSON_L805,rede:Expedição" {
		t.Fatalf("a escolhida no app deveria vir primeiro: %v", names)
	}
	if len(out.DeviceList) != 3 || out.DeviceList[0].Name != "L42DT_Elgin_ZPL" {
		t.Fatalf("deviceList fora de ordem: %+v", out.DeviceList)
	}
	// sem impressora escolhida (ou escolhida que sumiu), a ordem do sistema fica igual
	f.current = "Zebra antiga"
	rec = do(t, h, "GET", "/available", site, "localhost:9101", "")
	out.Printer = nil
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	if len(out.Printer) != 3 || out.Printer[0].Name != "EPSON_L805" {
		t.Fatalf("ordem mudou sem motivo: %+v", out.Printer)
	}
}

func TestDefaultIsTheAppPrinterOrEmpty(t *testing.T) {
	f := newFake()
	h := New(f, nil).Handler(HTTPPort)
	rec := do(t, h, "GET", "/default?type=printer", site, "localhost:9100", "")
	var d Device
	if err := json.Unmarshal(rec.Body.Bytes(), &d); err != nil || d.UID != "Elgin_L42DT" {
		t.Fatalf("padrão errado: %v %+v", err, d)
	}
	f.current = ""
	rec = do(t, h, "GET", "/default?type=printer", site, "localhost:9100", "")
	if rec.Code != 200 || rec.Body.Len() != 0 {
		t.Fatalf("sem impressora deveria vir vazio: %d %q", rec.Code, rec.Body)
	}
}

func TestWritePrintsZPLOnTheChosenDevice(t *testing.T) {
	f := newFake()
	h := New(f, nil).Handler(HTTPSPort)
	body := `{"device":{"name":"rede:Expedição","uid":"rede:Expedição","connection":"network","deviceType":"printer"},"data":"^XA^FDTeste^FS^XZ"}`
	rec := do(t, h, "POST", "/write", site, "localhost:9101", body)
	if rec.Code != 200 {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	if len(f.printed) != 1 || f.printed[0] != site+"|rede:Expedição|^XA^FDTeste^FS^XZ" {
		t.Fatalf("impressão errada: %v", f.printed)
	}
	// impressora que não existe mais: vai para a escolhida no app ("")
	body = `{"device":{"uid":"Zebra antiga"},"data":"^XA^XZ"}`
	do(t, h, "POST", "/write", site, "localhost:9101", body)
	if f.printed[1] != site+"||^XA^XZ" {
		t.Fatalf("deveria usar a impressora do app: %v", f.printed)
	}
}

func TestStatusQuestionIsAnsweredAndNotPrinted(t *testing.T) {
	f := newFake()
	h := New(f, nil).Handler(HTTPSPort)
	dev := `{"name":"Elgin_L42DT","uid":"Elgin_L42DT"}`
	if rec := do(t, h, "POST", "/write", site, "localhost:9101", `{"device":`+dev+`,"data":"~HQES"}`); rec.Code != 200 {
		t.Fatalf("status %d", rec.Code)
	}
	if len(f.printed) != 0 {
		t.Fatal("pergunta de estado não pode ir para a impressora")
	}
	rec := do(t, h, "POST", "/read", site, "localhost:9101", `{"device":`+dev+`}`)
	text := rec.Body.String()
	if !strings.HasPrefix(text, "\x02") || !strings.HasSuffix(text, "\x03") {
		t.Fatalf("resposta sem STX/ETX: %q", text)
	}
	// posições que as bibliotecas leem: 70 = há erro; 84 = pausada; 87 = cabeça; 88 = papel
	for _, i := range []int{70, 84, 87, 88} {
		if text[i] != '0' {
			t.Fatalf("posição %d deveria ser '0', veio %q em %q", i, text[i], text)
		}
	}
	if rec := do(t, h, "POST", "/read", site, "localhost:9101", `{"device":`+dev+`}`); rec.Body.Len() != 0 {
		t.Fatal("a resposta só deve ser lida uma vez")
	}
}

func TestConfigQuestions(t *testing.T) {
	answers, _ := Answer(`! U1 getvar "device.languages"` + "\r\n")
	if len(answers) != 1 || answers[0] != `"zpl"` {
		t.Fatalf("getvar errado: %q", answers)
	}
	answers, _ = Answer(`! U1 getvar "appl.name"`)
	if answers[0] != `"?"` {
		t.Fatalf("variável desconhecida deveria ser \"?\": %q", answers)
	}
	answers, _ = Answer(`{}{"device.languages":null}`)
	if answers[0] != `{"device.languages":"zpl"}` {
		t.Fatalf("JSON errado: %q", answers)
	}
	if answers, what := Answer("~JC"); answers != nil || !strings.Contains(what, "~JC") {
		t.Fatalf("comando solto não deveria ter resposta: %q %q", answers, what)
	}
	if answers, _ := Answer("~HS"); len(answers) != 1 || strings.Count(answers[0], "\x02") != 3 {
		t.Fatalf("~HS errado: %q", answers)
	}
}

func TestUnknownSiteIsAskedAndRefused(t *testing.T) {
	f := newFake()
	h := New(f, nil).Handler(HTTPSPort)
	rec := do(t, h, "POST", "/write", "https://outro.site", "localhost:9101", `{"data":"^XA^XZ"}`)
	if rec.Code != http.StatusForbidden || len(f.asked) != 1 || len(f.printed) != 0 {
		t.Fatalf("site desconhecido: %d %v %v", rec.Code, f.asked, f.printed)
	}
	f.approve = true
	rec = do(t, h, "POST", "/write", "https://outro.site", "localhost:9101", `{"data":"^XA^XZ"}`)
	if rec.Code != 200 || len(f.printed) != 1 {
		t.Fatalf("depois de liberar deveria imprimir: %d %v", rec.Code, f.printed)
	}
	// origem estranha (página local "null") não é aceita nem perguntada
	rec = do(t, h, "GET", "/available", "null", "localhost:9101", "")
	if rec.Code != http.StatusForbidden || len(f.asked) != 2 {
		t.Fatalf("origem null: %d %v", rec.Code, f.asked)
	}
}

func TestPreflightAndHostCheck(t *testing.T) {
	f := newFake()
	h := New(f, nil).Handler(HTTPSPort)
	req := httptest.NewRequest("OPTIONS", "/write", nil)
	req.Host = "localhost:9101"
	req.Header.Set("Origin", "https://outro.site")
	req.Header.Set("Access-Control-Request-Headers", "content-type")
	req.Header.Set("Access-Control-Request-Private-Network", "true")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent || rec.Header().Get("Access-Control-Allow-Private-Network") != "true" ||
		rec.Header().Get("Access-Control-Allow-Headers") != "content-type" || len(f.asked) != 0 {
		t.Fatalf("pré-checagem errada: %d %v %v", rec.Code, rec.Header(), f.asked)
	}
	if rec := do(t, h, "GET", "/available", site, "evil.example:9101", ""); rec.Code != http.StatusForbidden {
		t.Fatalf("Host estranho deveria ser recusado: %d", rec.Code)
	}
	if rec := do(t, h, "GET", "/available", site, "localhost:9100", ""); rec.Code != http.StatusForbidden {
		t.Fatalf("porta trocada deveria ser recusada: %d", rec.Code)
	}
}

func TestURLPrintingIsRefusedClearly(t *testing.T) {
	f := newFake()
	var events []Event
	h := New(f, func(e Event) { events = append(events, e) }).Handler(HTTPSPort)
	rec := do(t, h, "POST", "/write", site, "localhost:9101", `{"device":{"uid":"Elgin_L42DT"},"url":"https://exemplo/etiqueta.zpl"}`)
	if rec.Code != http.StatusNotImplemented || len(f.printed) != 0 || len(events) != 1 || events[0].OK {
		t.Fatalf("url: %d %v %+v", rec.Code, f.printed, events)
	}
}

func TestWelcomePageNeedsNoPermission(t *testing.T) {
	f := newFake()
	h := New(f, nil).Handler(HTTPSPort)
	rec := do(t, h, "GET", "/ssl_support", "", "localhost:9101", "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Tudo certo") || len(f.asked) != 0 {
		t.Fatalf("página de boas-vindas: %d %v", rec.Code, f.asked)
	}
}

func TestRepeatedEventsAreLoggedOnce(t *testing.T) {
	f := newFake()
	var events []Event
	h := New(f, func(e Event) { events = append(events, e) }).Handler(HTTPSPort)
	for i := 0; i < 5; i++ {
		do(t, h, "GET", "/available", site, "localhost:9101", "")
	}
	if len(events) != 1 {
		t.Fatalf("pedidos repetidos deveriam aparecer uma vez: %d", len(events))
	}
}

func TestCertIsCreatedOnceAndCoversLocalhost(t *testing.T) {
	dir := t.TempDir()
	now := time.Now()
	c1, err := EnsureCert(dir, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := c1.Leaf.VerifyHostname("localhost"); err != nil {
		t.Fatal(err)
	}
	if err := c1.Leaf.VerifyHostname("127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	if c1.Leaf.IsCA {
		t.Fatal("o certificado não pode ser de autoridade certificadora")
	}
	c2, _ := EnsureCert(dir, now.Add(24*time.Hour))
	if !c1.Leaf.Equal(c2.Leaf) {
		t.Fatal("deveria reaproveitar o certificado guardado")
	}
	c3, _ := EnsureCert(dir, c1.Leaf.NotAfter.Add(-time.Hour))
	if c1.Leaf.Equal(c3.Leaf) {
		t.Fatal("perto de vencer, deveria criar outro")
	}
}

func doH(t *testing.T, h http.Handler, method, path, body string, hdr map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Host = "localhost:9101"
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// Pedidos sem Origin que só leem (um <img> numa página) não deixam rastro: nada no
// registro, nenhuma impressora listada quando o navegador diz que veio de uma página.
func TestRequestsWithoutOriginLeaveNoTrace(t *testing.T) {
	f := newFake()
	var events []Event
	h := New(f, func(e Event) { events = append(events, e) }).Handler(HTTPSPort)
	for _, p := range []string{"/available", "/default", "/config", "/default?type=Imprimiu%2050%20etiquetas", "/", "/" + strings.Repeat("X", 5000)} {
		do(t, h, "GET", p, "", "localhost:9101", "")
	}
	if len(events) != 0 {
		t.Fatalf("pedidos sem Origin foram para o registro: %+v", events)
	}
	f.listed = 0
	page := map[string]string{"Sec-Fetch-Site": "cross-site", "Sec-Fetch-Mode": "no-cors", "Sec-Fetch-Dest": "image"}
	for _, p := range []string{"/available", "/default", "/config", "/nada"} {
		if rec := doH(t, h, "GET", p, "", page); rec.Code != http.StatusForbidden && rec.Code != http.StatusNotFound {
			t.Fatalf("%s de página sem Origin: %d", p, rec.Code)
		}
	}
	if rec := doH(t, h, "POST", "/write", `{"data":"^XA^XZ"}`, page); rec.Code != http.StatusForbidden {
		t.Fatalf("impressão de página sem Origin: %d", rec.Code)
	}
	if f.listed != 0 || len(f.printed) != 0 || len(f.asked) != 0 || len(events) != 0 {
		t.Fatalf("página sem Origin teve efeito: %d %v %v %+v", f.listed, f.printed, f.asked, events)
	}
	// programa do computador imprimindo continua funcionando e aparece no registro
	if rec := do(t, h, "POST", "/write", "", "localhost:9101", `{"data":"^XA^XZ"}`); rec.Code != 200 || len(f.printed) != 1 || len(events) != 1 {
		t.Fatalf("programa local: %d %v %+v", rec.Code, f.printed, events)
	}
}

// O registro tem linhas curtas, e nenhum site (nem trocando de subdomínio) enche a tela.
func TestLogIsShortAndCannotBeFlooded(t *testing.T) {
	f := newFake()
	var events []Event
	h := New(f, func(e Event) { events = append(events, e) }).Handler(HTTPSPort)
	huge := "/" + strings.Repeat("X", 1_000_000)
	do(t, h, "GET", huge, "https://intruso.exemplo", "localhost:9101", "")
	if len(events) != 0 {
		t.Fatalf("rota desconhecida de site sem permissão foi para o registro: %+v", events)
	}
	do(t, h, "GET", huge, site, "localhost:9101", "")
	if len(events) != 1 || len(events[0].What) > maxLogText || len(events[0].Site) > maxLogSite {
		t.Fatalf("linha comprida demais: %d eventos, %d bytes", len(events), len(events[0].What))
	}
	// cem subdomínios diferentes pedindo: contam como um site só
	events = nil
	for i := 0; i < 100; i++ {
		do(t, h, "POST", "/write", fmt.Sprintf("https://s%d.intruso.exemplo", i), "localhost:9101", `{"data":"^XA^XZ"}`)
	}
	if len(events) > logBurst || len(f.printed) != 0 {
		t.Fatalf("sites sem permissão puseram %d linhas no registro", len(events))
	}
	// um site autorizado mandando frases sempre diferentes também tem cota
	events = nil
	for i := 0; i < 100; i++ {
		do(t, h, "GET", fmt.Sprintf("/default?type=t%d", i), site, "localhost:9101", "")
	}
	if len(events) > logBurst {
		t.Fatalf("um site pôs %d linhas no registro", len(events))
	}
	// e a cota de um não tira o lugar de outro site autorizado
	f.allowed["https://outra-loja.exemplo"] = true
	events = nil
	do(t, h, "GET", "/available", "https://outra-loja.exemplo", "localhost:9101", "")
	if len(events) != 1 || events[0].Site != "outra-loja.exemplo" {
		t.Fatalf("o outro site deveria aparecer no registro: %+v", events)
	}
	// nome de site comprido também é cortado
	long := "https://" + strings.Repeat("a", 60) + "." + strings.Repeat("b", 60) + ".exemplo"
	f.allowed[long] = true
	events = nil
	do(t, h, "GET", "/available", long, "localhost:9101", "")
	if len(events) != 1 || len(events[0].Site) > maxLogSite {
		t.Fatalf("nome do site sem corte: %+v", events)
	}
}

// Só sites autorizados leem as respostas; a pré-checagem vale para qualquer site de
// verdade, senão o pedido de autorização nem chegaria ao app.
func TestCORSOnlyForAllowedSites(t *testing.T) {
	f := newFake()
	h := New(f, nil).Handler(HTTPSPort)
	acao := func(rec *httptest.ResponseRecorder) string { return rec.Header().Get("Access-Control-Allow-Origin") }
	if rec := do(t, h, "GET", "/ssl_support", "https://intruso.exemplo", "localhost:9101", ""); acao(rec) != "" {
		t.Fatalf("página de boas-vindas legível por site sem permissão: %v", rec.Header())
	}
	rec := do(t, h, "GET", "/config", "https://intruso.exemplo", "localhost:9101", "")
	if rec.Code != http.StatusForbidden || acao(rec) != "" || strings.Contains(rec.Body.String(), "9.9.9") {
		t.Fatalf("site sem permissão viu a configuração: %d %v %q", rec.Code, rec.Header(), rec.Body)
	}
	if rec := do(t, h, "OPTIONS", "/write", "https://intruso.exemplo", "localhost:9101", ""); rec.Code != 204 || acao(rec) != "https://intruso.exemplo" {
		t.Fatalf("pré-checagem de site novo: %d %v", rec.Code, rec.Header())
	}
	if rec := do(t, h, "OPTIONS", "/write", "null", "localhost:9101", ""); acao(rec) != "" {
		t.Fatalf("pré-checagem de origem null: %v", rec.Header())
	}
	rec = doH(t, h, "OPTIONS", "/write", "", map[string]string{"Origin": site, "Access-Control-Request-Headers": "x\r\ny: z" + strings.Repeat(",a", 50)})
	if rec.Header().Get("Access-Control-Allow-Headers") != "Content-Type" {
		t.Fatalf("cabeçalhos estranhos não deveriam ser devolvidos: %v", rec.Header())
	}
	// recém-autorizado: lê a resposta do pedido que fez a pergunta
	f.approve = true
	if rec := do(t, h, "GET", "/available", "https://nova-loja.exemplo", "localhost:9101", ""); rec.Code != 200 || acao(rec) != "https://nova-loja.exemplo" {
		t.Fatalf("site recém-autorizado: %d %v", rec.Code, rec.Header())
	}
	if rec := do(t, h, "GET", "/available", site, "localhost:9101", ""); rec.Header().Get("Vary") != "Origin" {
		t.Fatalf("faltou Vary: Origin: %v", rec.Header())
	}
}

// As respostas guardadas para /read são de cada site: um não lê a do outro.
func TestRepliesAreKeptPerSite(t *testing.T) {
	f := newFake()
	f.allowed["https://outra-loja.exemplo"] = true
	h := New(f, nil).Handler(HTTPSPort)
	dev := `{"device":{"uid":"Elgin_L42DT"}`
	do(t, h, "POST", "/write", site, "localhost:9101", dev+`,"data":"~HQES"}`)
	if rec := do(t, h, "POST", "/read", "https://outra-loja.exemplo", "localhost:9101", dev+`}`); rec.Body.Len() != 0 {
		t.Fatalf("outro site leu a resposta: %q", rec.Body)
	}
	if rec := do(t, h, "POST", "/read", site, "localhost:9101", dev+`}`); rec.Body.Len() == 0 {
		t.Fatal("o site deveria ler a própria resposta")
	}
}

// portasLivres acha duas portas livres em 127.0.0.1 (e em ::1, se existir).
func portasLivres(t *testing.T) (int, int) {
	t.Helper()
	var ports []int
	for len(ports) < 2 {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		p := ln.Addr().(*net.TCPAddr).Port
		ln.Close()
		if ipv6Loopback() {
			ln6, err := net.Listen("tcp", fmt.Sprintf("[::1]:%d", p))
			if err != nil {
				continue
			}
			ln6.Close()
		}
		ports = append(ports, p)
	}
	return ports[0], ports[1]
}

// Os servidores têm tempos-limite e ligam nas duas portas.
func TestStartHasTimeouts(t *testing.T) {
	httpPort, httpsPort := portasLivres(t)
	s := New(newFake(), nil)
	if err := s.start(t.TempDir(), httpPort, httpsPort); err != nil {
		t.Fatal(err)
	}
	defer s.Stop()
	s.mu.Lock()
	servers := s.servers
	s.mu.Unlock()
	if len(servers) < 2 {
		t.Fatalf("deveria ligar as duas portas: %d servidores", len(servers))
	}
	for _, srv := range servers {
		if srv.ReadHeaderTimeout <= 0 || srv.ReadTimeout <= 0 || srv.WriteTimeout <= 0 || srv.IdleTimeout <= 0 {
			t.Fatalf("faltam tempos-limite: %+v", srv)
		}
	}
	resp, err := http.Get(fmt.Sprintf("http://127.0.0.1:%d/ssl_support", httpPort))
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("a porta http deveria responder: %v", err)
	}
	resp.Body.Close()
}

// Outro programa na porta do ::1 recebe o que as páginas mandam para "localhost":
// isso é erro, e nenhuma porta fica ligada pela metade.
func TestIPv6PortTakenIsAnError(t *testing.T) {
	if !ipv6Loopback() {
		t.Skip("este computador não tem IPv6")
	}
	httpPort, httpsPort := portasLivres(t)
	squat, err := net.Listen("tcp", fmt.Sprintf("[::1]:%d", httpPort))
	if err != nil {
		t.Fatal(err)
	}
	defer squat.Close()
	s := New(newFake(), nil)
	err = s.start(t.TempDir(), httpPort, httpsPort)
	var pe PortError
	if !errors.As(err, &pe) || pe.Port != httpPort {
		t.Fatalf("deveria avisar que a porta %d está ocupada: %v", httpPort, err)
	}
	if s.Running() {
		t.Fatal("não pode ficar ligado pela metade")
	}
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", httpPort))
	if err != nil {
		t.Fatalf("a porta em 127.0.0.1 deveria ter sido fechada: %v", err)
	}
	ln.Close()
}
