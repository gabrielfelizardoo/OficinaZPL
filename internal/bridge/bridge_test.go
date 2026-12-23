package bridge

import (
	"context"
	"encoding/json"
	"io"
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
	listed   int           // quantas vezes a lista de impressoras foi pedida
	wait     time.Duration // quanto a pessoa demora para responder
	cooling  map[string]bool
	// recusa: a pessoa recusa o site (ele fica de castigo, como no app)
	recusa bool
}

func (f *fake) Version() string        { return "9.9.9" }
func (f *fake) CurrentPrinter() string { return "Elgin" }
func (f *fake) Printers() []string     { f.listed++; return f.printers }
func (f *fake) PrintZPL(origin, title string, zpl []byte, printer string, copies int) (string, error) {
	f.printed = append(f.printed, origin+"|"+printer+"|"+string(zpl))
	return "ok", nil
}
func (f *fake) PrintLibrary(origin, code string, q int, printer string, vars map[string]string) (string, error) {
	if code == "NAO" {
		return "", ErrNotFound
	}
	f.printed = append(f.printed, "lib:"+code)
	return "ok", nil
}
func (f *fake) Allowed(o string) bool { return f.allowed[o] }
func (f *fake) Approve(ctx context.Context, o string) bool {
	f.asked = append(f.asked, o)
	time.Sleep(f.wait)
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

func do(t *testing.T, h http.Handler, method, path, origin, host, body string) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Host = host
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec, out
}

const host = "127.0.0.1:9180"

// Qualquer site descobre se o app está aberto e se ele já foi liberado; versão e
// impressora só para sites autorizados (e programas do computador).
func TestStatusIsOpenAndSaysIfAuthorized(t *testing.T) {
	f := &fake{allowed: map[string]bool{"https://pgdash.app": true}}
	h := New(f).Handler(9180)
	rec, out := do(t, h, "GET", "/v1/status", "https://outro.site", host, "")
	if rec.Code != 200 || out["ok"] != true || out["app"] != "OficinaZPL" || out["authorized"] != false {
		t.Fatalf("status: %d %v", rec.Code, out)
	}
	if _, has := out["version"]; has {
		t.Fatalf("site não autorizado não deveria ver a versão: %v", out)
	}
	if _, has := out["printer"]; has {
		t.Fatalf("site não autorizado não deveria ver a impressora: %v", out)
	}
	if rec.Header().Get("Access-Control-Allow-Origin") != "https://outro.site" {
		t.Fatal("o site precisa conseguir ler a resposta (CORS)")
	}
	_, out = do(t, h, "GET", "/v1/status", "https://pgdash.app", host, "")
	if out["authorized"] != true || out["version"] != "9.9.9" || out["printer"] != "Elgin" {
		t.Fatalf("site liberado deveria aparecer autorizado: %v", out)
	}
	_, out = do(t, h, "GET", "/v1/status", "", host, "")
	if out["authorized"] != true || out["version"] != "9.9.9" {
		t.Fatalf("programa do computador deveria ver tudo: %v", out)
	}
	// origem estranha: nem CORS nem dados
	rec, out = do(t, h, "GET", "/v1/status", "null", host, "")
	if out["authorized"] != false || out["version"] != nil || rec.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("origem null: %v %v", out, rec.Header())
	}
}

func TestPreflightAllowsPrivateNetwork(t *testing.T) {
	h := New(&fake{allowed: map[string]bool{}}).Handler(9180)
	rec, _ := do(t, h, "OPTIONS", "/v1/print", "https://pgdash.app", host, "")
	if rec.Code != 204 || rec.Header().Get("Access-Control-Allow-Private-Network") != "true" {
		t.Fatalf("pré-checagem: %d %v", rec.Code, rec.Header())
	}
}

func TestRejectsOtherHosts(t *testing.T) {
	h := New(&fake{allowed: map[string]bool{}}).Handler(9180)
	rec, out := do(t, h, "GET", "/v1/status", "", "evil.example:9180", "")
	if rec.Code != 403 || out["error"] != "host_invalido" {
		t.Fatalf("deveria recusar outro Host (DNS rebinding): %d %v", rec.Code, out)
	}
}

func TestUnknownSiteMustBeApproved(t *testing.T) {
	f := &fake{allowed: map[string]bool{}, approve: false}
	h := New(f).Handler(9180)
	rec, out := do(t, h, "POST", "/v1/print", "https://pgdash.app", host, `{"zpl":"^XA^FDoi^FS^XZ"}`)
	if rec.Code != 403 || out["error"] != "nao_autorizado" || len(f.printed) != 0 || len(f.asked) != 1 {
		t.Fatalf("site recusado não pode imprimir: %d %v %v", rec.Code, out, f.printed)
	}
	f.approve = true
	rec, out = do(t, h, "POST", "/v1/print", "https://pgdash.app/", host, `{"zpl":"^XA^FDoi^FS^XZ"}`)
	if rec.Code != 200 || out["ok"] != true || len(f.printed) != 1 || !strings.HasPrefix(f.printed[0], "https://pgdash.app|") {
		t.Fatalf("site aprovado deveria imprimir: %d %v %v", rec.Code, out, f.printed)
	}
	// já liberado: não pergunta de novo
	do(t, h, "POST", "/v1/print", "https://pgdash.app", host, `{"zpl":"^XA^FDoi^FS^XZ"}`)
	if len(f.asked) != 2 {
		t.Fatalf("perguntou de novo para um site já liberado: %v", f.asked)
	}
}

func TestLocalProgramWithoutOriginPrints(t *testing.T) {
	f := &fake{allowed: map[string]bool{}}
	h := New(f).Handler(9180)
	rec, _ := do(t, h, "POST", "/v1/print", "", host, `{"zpl":"^XA^FDoi^FS^XZ"}`)
	if rec.Code != 200 || len(f.asked) != 0 {
		t.Fatalf("programa local sem Origin deveria imprimir sem perguntar: %d %v", rec.Code, f.asked)
	}
}

func TestValidation(t *testing.T) {
	f := &fake{allowed: map[string]bool{"https://pgdash.app": true}, printers: []string{"Elgin", "Zebra"}}
	h := New(f).Handler(9180)
	cases := []struct{ path, body, code string }{
		{"/v1/print", `{"zpl":""}`, "zpl_vazio"},
		{"/v1/print", `nao é json`, "json_invalido"},
		{"/v1/print", `{"zpl":"^XA^XZ","printer":"Nenhuma"}`, "impressora_inexistente"},
		{"/v1/print", `{"zpl":"^XA^XZ","copies":5000}`, "copias_demais"},
		{"/v1/print/library", `{"code":""}`, "codigo_vazio"},
		{"/v1/print/library", `{"code":"NAO"}`, "etiqueta_inexistente"},
	}
	for _, c := range cases {
		_, out := do(t, h, "POST", c.path, "https://pgdash.app", host, c.body)
		if out["error"] != c.code {
			t.Errorf("%s %s: esperava %s, veio %v", c.path, c.body, c.code, out)
		}
	}
	_, out := do(t, h, "POST", "/v1/print/library", "https://pgdash.app", host, `{"code":"PG-9P","quantity":3,"printer":"Zebra"}`)
	if out["ok"] != true || f.printed[len(f.printed)-1] != "lib:PG-9P" {
		t.Fatalf("biblioteca: %v %v", out, f.printed)
	}
	_, out = do(t, h, "GET", "/v1/printers", "https://pgdash.app", host, "")
	if out["default"] != "Elgin" || len(out["printers"].([]any)) != 2 {
		t.Fatalf("impressoras: %v", out)
	}
}

// doH é o do com cabeçalhos a mais.
func doH(t *testing.T, h http.Handler, method, path, body string, hdr map[string]string) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Host = host
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec, out
}

// Um <img> numa página da internet chega sem Origin, mas o navegador diz de onde veio
// (Sec-Fetch-Site): não é programa do computador e não mexe em nada.
func TestWebPageWithoutOriginHasNoEffect(t *testing.T) {
	f := &fake{allowed: map[string]bool{}, printers: []string{"Elgin"}}
	h := New(f).Handler(9180)
	page := map[string]string{"Sec-Fetch-Site": "cross-site", "Sec-Fetch-Mode": "no-cors", "Sec-Fetch-Dest": "image"}
	for _, path := range []string{"/v1/printers", "/v1/print", "/v1/print/library"} {
		method := "GET"
		if path != "/v1/printers" {
			method = "POST"
		}
		rec, out := doH(t, h, method, path, `{"zpl":"^XA^XZ","code":"X"}`, page)
		if rec.Code != http.StatusForbidden || out["error"] != "origem_invalida" {
			t.Fatalf("%s de página sem Origin: %d %v", path, rec.Code, out)
		}
	}
	_, out := doH(t, h, "GET", "/v1/status", "", page)
	if out["authorized"] != false || out["version"] != nil || out["printer"] != nil {
		t.Fatalf("status para página sem Origin: %v", out)
	}
	if f.listed != 0 || len(f.printed) != 0 || len(f.asked) != 0 {
		t.Fatalf("página sem Origin teve efeito: listou %d, imprimiu %v, perguntou %v", f.listed, f.printed, f.asked)
	}
	// programa do computador (sem Sec-Fetch) e a pessoa digitando o endereço continuam funcionando
	for _, hdr := range []map[string]string{nil, {"Sec-Fetch-Site": "none"}} {
		if rec, out := doH(t, h, "GET", "/v1/printers", "", hdr); rec.Code != 200 || out["ok"] != true {
			t.Fatalf("programa local: %d %v", rec.Code, out)
		}
	}
}

// CORS: só sites autorizados leem as respostas. A pré-checagem e a recusa documentada
// (nao_autorizado) valem para qualquer site, senão o pedido de autorização nem chegaria.
func TestCORSOnlyForAllowedSites(t *testing.T) {
	f := &fake{allowed: map[string]bool{"https://pgdash.app": true}, printers: []string{"Elgin"}}
	h := New(f).Handler(9180)
	acao := func(rec *httptest.ResponseRecorder) string { return rec.Header().Get("Access-Control-Allow-Origin") }

	rec, _ := do(t, h, "OPTIONS", "/v1/print", "https://novo.site", host, "")
	if rec.Code != 204 || acao(rec) != "https://novo.site" || rec.Header().Get("Access-Control-Allow-Private-Network") != "true" {
		t.Fatalf("pré-checagem de site novo: %d %v", rec.Code, rec.Header())
	}
	if rec, _ := do(t, h, "OPTIONS", "/v1/print", "null", host, ""); acao(rec) != "" {
		t.Fatalf("pré-checagem com origem null não deveria liberar: %v", rec.Header())
	}
	if rec, _ := do(t, h, "GET", "/v1/printers", "https://pgdash.app", host, ""); acao(rec) != "https://pgdash.app" {
		t.Fatalf("site autorizado deveria ler a resposta: %v", rec.Header())
	}
	rec, out := do(t, h, "POST", "/v1/print", "https://novo.site", host, `{"zpl":"^XA^XZ"}`)
	if out["error"] != "nao_autorizado" || acao(rec) != "https://novo.site" {
		t.Fatalf("o site recusado deveria ler o motivo: %v %v", out, rec.Header())
	}
	if rec, _ := do(t, h, "GET", "/v1/nada", "https://novo.site", host, ""); acao(rec) != "" {
		t.Fatalf("rota desconhecida não deveria liberar site não autorizado: %v", rec.Header())
	}
	if rec, _ := do(t, h, "GET", "/v1/nada", "https://pgdash.app", host, ""); acao(rec) != "https://pgdash.app" {
		t.Fatalf("rota desconhecida para site autorizado: %v", rec.Header())
	}
	if rec, _ := do(t, h, "GET", "/v1/printers", "https://novo.site", host, ""); rec.Header().Get("Vary") != "Origin" {
		t.Fatalf("faltou Vary: Origin: %v", rec.Header())
	}
}

// ZPL × cópias e variáveis × quantidade têm limite antes de montar o trabalho na memória.
func TestJobSizeIsLimited(t *testing.T) {
	f := &fake{allowed: map[string]bool{"https://pgdash.app": true}}
	h := New(f).Handler(9180)
	big := "^XA^FD" + strings.Repeat("A", 100_000) + "^FS^XZ"
	body, _ := json.Marshal(map[string]any{"zpl": big, "copies": 999})
	_, out := do(t, h, "POST", "/v1/print", "https://pgdash.app", host, string(body))
	if out["error"] != "copias_demais" || len(f.printed) != 0 {
		t.Fatalf("100 KB × 999 cópias deveria ser recusado: %v", out)
	}
	body, _ = json.Marshal(map[string]any{"zpl": big, "copies": 200})
	if _, out = do(t, h, "POST", "/v1/print", "https://pgdash.app", host, string(body)); out["ok"] != true {
		t.Fatalf("100 KB × 200 cópias cabe no limite: %v", out)
	}
	vars := map[string]string{"nome": strings.Repeat("B", 10_000)}
	body, _ = json.Marshal(map[string]any{"code": "PG-9P", "quantity": 9999, "vars": vars})
	_, out = do(t, h, "POST", "/v1/print/library", "https://pgdash.app", host, string(body))
	if out["error"] != "quantidade_demais" || len(f.printed) != 1 {
		t.Fatalf("10 KB de variáveis × 9999 deveria ser recusado: %v %v", out, f.printed)
	}
	body, _ = json.Marshal(map[string]any{"code": "PG-9P", "quantity": 100, "vars": vars})
	if _, out = do(t, h, "POST", "/v1/print/library", "https://pgdash.app", host, string(body)); out["ok"] != true {
		t.Fatalf("10 KB × 100 cabe no limite: %v", out)
	}
}

func TestCleanOrigin(t *testing.T) {
	good := map[string]string{
		"https://pgdash.app":       "https://pgdash.app",
		"http://192.168.0.10:8080": "http://192.168.0.10:8080",
		"https://PGDASH.app/":      "https://pgdash.app",
	}
	for in, want := range good {
		if got, ok := CleanOrigin(in); !ok || got != want {
			t.Errorf("%q: %q %v", in, got, ok)
		}
	}
	for _, in := range []string{"null", "", "file://", "chrome-extension://abc", "https://pgdash.app@evil.com",
		"https://evil.com?x", "https://evil.com#x", "https://evil.com/caminho", "https://" + strings.Repeat("a", 400) + ".com"} {
		if got, ok := CleanOrigin(in); ok {
			t.Errorf("%q deveria ser recusada, virou %q", in, got)
		}
	}
}

// Os servidores têm tempos-limite, e a espera pela resposta da pessoa (que pode passar
// do tempo de leitura) não estraga a leitura do pedido depois.
func TestTimeoutsAndSlowApproval(t *testing.T) {
	srv := NewHTTPServer(http.NotFoundHandler())
	if srv.ReadHeaderTimeout <= 0 || srv.ReadTimeout <= 0 || srv.WriteTimeout <= ApproveTimeout || srv.IdleTimeout <= 0 {
		t.Fatalf("faltam tempos-limite: %+v", srv)
	}
	oldR, oldW := readTimeout, writeTimeout
	readTimeout, writeTimeout = 150*time.Millisecond, 300*time.Millisecond
	defer func() { readTimeout, writeTimeout = oldR, oldW }()

	f := &fake{allowed: map[string]bool{}, approve: true, wait: 500 * time.Millisecond}
	h := New(f).Handler(9180)
	ts := httptest.NewUnstartedServer(h)
	ts.Config = NewHTTPServer(h)
	ts.Start()
	defer ts.Close()

	// corpo grande o bastante para não chegar junto com o cabeçalho
	body, _ := json.Marshal(map[string]any{"zpl": "^XA^FD" + strings.Repeat("A", 200_000) + "^FS^XZ"})
	req, _ := http.NewRequest("POST", ts.URL+"/v1/print", strings.NewReader(string(body)))
	req.Host = host
	req.Header.Set("Origin", "https://pgdash.app")
	req.Header.Set("Content-Type", "application/json")
	resp, err := ts.Client().Do(req)
	if err != nil {
		t.Fatalf("o pedido caiu durante a espera pela resposta: %v", err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 || len(f.printed) != 1 {
		t.Fatalf("depois de liberar deveria imprimir: %d %s", resp.StatusCode, data)
	}
}
