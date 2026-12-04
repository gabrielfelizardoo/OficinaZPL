package bridge

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type fake struct {
	allowed  map[string]bool
	approve  bool
	asked    []string
	printed  []string
	printers []string
}

func (f *fake) Version() string        { return "9.9.9" }
func (f *fake) CurrentPrinter() string { return "Elgin" }
func (f *fake) Printers() []string     { return f.printers }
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
func (f *fake) Approve(o string) bool {
	f.asked = append(f.asked, o)
	if f.approve {
		f.allowed[o] = true
	}
	return f.approve
}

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

func TestStatusIsOpenAndSaysIfAuthorized(t *testing.T) {
	f := &fake{allowed: map[string]bool{"https://pgdash.app": true}}
	h := New(f).Handler(9180)
	rec, out := do(t, h, "GET", "/v1/status", "https://outro.site", host, "")
	if rec.Code != 200 || out["authorized"] != false || out["version"] != "9.9.9" {
		t.Fatalf("status: %d %v", rec.Code, out)
	}
	if rec.Header().Get("Access-Control-Allow-Origin") != "https://outro.site" {
		t.Fatal("o site precisa conseguir ler a resposta (CORS)")
	}
	_, out = do(t, h, "GET", "/v1/status", "https://pgdash.app", host, "")
	if out["authorized"] != true {
		t.Fatalf("site liberado deveria aparecer autorizado: %v", out)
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
