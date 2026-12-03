package server

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

type fakeBackend struct {
	mu      sync.Mutex
	items   []Item
	printed []PrintRequest
	raw     map[string][]byte
}

func newFake() *fakeBackend {
	return &fakeBackend{
		raw: map[string][]byte{},
		items: []Item{
			{ID: "1", Name: "Caixa Pequena", Tags: []string{"Expedição"}, Vars: []string{"LOTE"}, WidthMM: 50, HeightMM: 30},
			{ID: "2", Name: "Etiqueta de Preço", Tags: []string{"loja"}, UsesSeq: true, LastSeq: 41},
			{ID: "3", Name: `<script>alert("x")</script>`, Tags: []string{"<b>tag</b>"}},
		},
	}
}

func (f *fakeBackend) Items() []Item { return f.items }
func (f *fakeBackend) Thumb(id string, w int) ([]byte, error) {
	if id == "1" {
		return []byte("\x89PNG fake"), nil
	}
	return nil, errors.New("not found")
}
func (f *fakeBackend) Print(req PrintRequest) (string, error) {
	for _, it := range f.items {
		if it.ID == req.ID {
			f.mu.Lock()
			f.printed = append(f.printed, req)
			f.mu.Unlock()
			return "ok impresso", nil
		}
	}
	return "", errors.New("etiqueta não encontrada")
}
func (f *fakeBackend) PrintRaw(name string, data []byte) (string, error) {
	f.mu.Lock()
	f.raw[name] = data
	f.mu.Unlock()
	return "arquivo enviado", nil
}
func (f *fakeBackend) PrinterName() string { return "Zebra GK420t" }

func do(t *testing.T, h http.Handler, req *http.Request) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func get(t *testing.T, h http.Handler, target string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest("GET", target, nil)
	for _, c := range cookies {
		req.AddCookie(c)
	}
	return do(t, h, req)
}

func postJSON(t *testing.T, h http.Handler, target string, v any, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	b, _ := json.Marshal(v)
	req := httptest.NewRequest("POST", target, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	for _, c := range cookies {
		req.AddCookie(c)
	}
	return do(t, h, req)
}

func login(t *testing.T, h http.Handler, ip, pin string) *httptest.ResponseRecorder {
	form := url.Values{"pin": {pin}}
	req := httptest.NewRequest("POST", "/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.RemoteAddr = ip + ":5555"
	return do(t, h, req)
}

func decodeResult(t *testing.T, rec *httptest.ResponseRecorder) result {
	t.Helper()
	var r result
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil {
		t.Fatalf("resposta não é JSON: %q", rec.Body.String())
	}
	return r
}

func TestItemsListAndSearch(t *testing.T) {
	h := New(newFake()).Handler()

	var all []Item
	rec := get(t, h, "/api/items")
	if rec.Code != 200 {
		t.Fatalf("status %d", rec.Code)
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &all)
	if len(all) != 3 {
		t.Fatalf("esperava 3 itens, veio %d", len(all))
	}

	cases := map[string][]string{
		"preco":        {"2"}, // sem acento encontra "Preço"
		"PREÇO":        {"2"},
		"expedicao":    {"1"}, // busca em tags, sem acento
		"caixa peq":    {"1"}, // vários termos
		"inexistente":  {},
		"  ":           {"1", "2", "3"},
		"etiqueta loj": {"2"}, // um termo no nome, outro na tag
	}
	for q, want := range cases {
		var got []Item
		rec := get(t, h, "/api/items?q="+url.QueryEscape(q))
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("q=%q: %v", q, err)
		}
		if len(got) != len(want) {
			t.Errorf("q=%q: esperava %v, veio %d itens", q, want, len(got))
			continue
		}
		for i := range want {
			if got[i].ID != want[i] {
				t.Errorf("q=%q: item %d = %s, esperava %s", q, i, got[i].ID, want[i])
			}
		}
	}
	// Resultado vazio deve ser [] e não null.
	if body := strings.TrimSpace(get(t, h, "/api/items?q=zzz").Body.String()); body != "[]" {
		t.Errorf("vazio deveria ser [], veio %s", body)
	}
}

func TestPrint(t *testing.T) {
	fb := newFake()
	h := New(fb).Handler()

	rec := postJSON(t, h, "/api/print", PrintRequest{ID: "1", Quantity: 5, Vars: map[string]string{"LOTE": "A1"}})
	if rec.Code != 200 || !decodeResult(t, rec).OK {
		t.Fatalf("impressão válida falhou: %d %s", rec.Code, rec.Body)
	}
	if len(fb.printed) != 1 || fb.printed[0].Quantity != 5 || fb.printed[0].Vars["LOTE"] != "A1" {
		t.Fatalf("backend recebeu %+v", fb.printed)
	}

	for _, bad := range []PrintRequest{
		{ID: "1", Quantity: 0},
		{ID: "1", Quantity: 10000},
		{ID: "1", Quantity: -3},
		{ID: "", Quantity: 1},
		{ID: "2", Quantity: 1, SeqDigits: 99},
	} {
		rec := postJSON(t, h, "/api/print", bad)
		if rec.Code != 400 || decodeResult(t, rec).OK {
			t.Errorf("%+v: esperava 400, veio %d", bad, rec.Code)
		}
	}
	if len(fb.printed) != 1 {
		t.Fatalf("pedidos inválidos chegaram ao backend")
	}

	rec = postJSON(t, h, "/api/print", PrintRequest{ID: "nao-existe", Quantity: 1})
	r := decodeResult(t, rec)
	if rec.Code != http.StatusUnprocessableEntity || r.OK || !strings.Contains(r.Message, "não encontrada") {
		t.Fatalf("id desconhecido: %d %+v", rec.Code, r)
	}

	// JSON malformado e content-type errado.
	req := httptest.NewRequest("POST", "/api/print", strings.NewReader("{"))
	req.Header.Set("Content-Type", "application/json")
	if rec := do(t, h, req); rec.Code != 400 {
		t.Errorf("JSON inválido: %d", rec.Code)
	}
	req = httptest.NewRequest("POST", "/api/print", strings.NewReader(`{"id":"1","quantity":1}`))
	req.Header.Set("Content-Type", "text/plain")
	if rec := do(t, h, req); rec.Code != http.StatusUnsupportedMediaType {
		t.Errorf("text/plain: %d", rec.Code)
	}
}

func TestCrossOriginPostRejected(t *testing.T) {
	h := New(newFake()).Handler()
	b, _ := json.Marshal(PrintRequest{ID: "1", Quantity: 1})
	req := httptest.NewRequest("POST", "http://192.168.0.10:8080/api/print", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "http://evil.example")
	if rec := do(t, h, req); rec.Code != http.StatusForbidden {
		t.Fatalf("origem externa: esperava 403, veio %d", rec.Code)
	}
	req = httptest.NewRequest("POST", "http://192.168.0.10:8080/api/print", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "http://192.168.0.10:8080")
	if rec := do(t, h, req); rec.Code != 200 {
		t.Fatalf("mesma origem: esperava 200, veio %d %s", rec.Code, rec.Body)
	}
}

func TestPINFlow(t *testing.T) {
	s := New(newFake())
	if err := s.SetPIN("12ab"); err == nil {
		t.Fatal("PIN não numérico deveria falhar")
	}
	if err := s.SetPIN("123"); err == nil {
		t.Fatal("PIN curto deveria falhar")
	}
	if err := s.SetPIN("4321"); err != nil {
		t.Fatal(err)
	}
	clock := time.Date(2026, 1, 1, 8, 0, 0, 0, time.UTC)
	s.now = func() time.Time { return clock }
	h := s.Handler()

	// Sem sessão: API bloqueada, página mostra o formulário de PIN.
	for _, p := range []string{"/api/items", "/api/info", "/api/thumb?id=1"} {
		if rec := get(t, h, p); rec.Code != 401 {
			t.Errorf("%s sem sessão: %d", p, rec.Code)
		}
	}
	if rec := postJSON(t, h, "/api/print", PrintRequest{ID: "1", Quantity: 1}); rec.Code != 401 {
		t.Errorf("print sem sessão: %d", rec.Code)
	}
	page := get(t, h, "/").Body.String()
	if !strings.Contains(page, `action="/login"`) || strings.Contains(page, "app.js") {
		t.Fatalf("página sem sessão deveria ser o formulário de PIN")
	}

	// PIN errado.
	rec := login(t, h, "10.0.0.5", "0000")
	if rec.Code != 401 || !strings.Contains(rec.Body.String(), "PIN incorreto") {
		t.Fatalf("PIN errado: %d", rec.Code)
	}
	if len(rec.Result().Cookies()) != 0 {
		t.Fatal("PIN errado não pode gerar cookie")
	}

	// PIN certo.
	rec = login(t, h, "10.0.0.5", "4321")
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("PIN certo: %d", rec.Code)
	}
	var sess *http.Cookie
	for _, c := range rec.Result().Cookies() {
		if c.Name == sessionCookie {
			sess = c
		}
	}
	if sess == nil || !sess.HttpOnly || sess.SameSite != http.SameSiteStrictMode || len(sess.Value) < 40 {
		t.Fatalf("cookie de sessão inadequado: %+v", sess)
	}
	if rec := get(t, h, "/api/items", sess); rec.Code != 200 {
		t.Fatalf("com sessão: %d", rec.Code)
	}
	if rec := get(t, h, "/", sess); !strings.Contains(rec.Body.String(), "app.js") {
		t.Fatal("com sessão deveria mostrar a página principal")
	}
	if rec := get(t, h, "/api/items", &http.Cookie{Name: sessionCookie, Value: "forjado"}); rec.Code != 401 {
		t.Fatalf("cookie forjado aceito: %d", rec.Code)
	}

	// Expira após 12 h.
	clock = clock.Add(12*time.Hour + time.Minute)
	if rec := get(t, h, "/api/items", sess); rec.Code != 401 {
		t.Fatalf("sessão deveria expirar: %d", rec.Code)
	}
}

func TestPINLockout(t *testing.T) {
	s := New(newFake())
	_ = s.SetPIN("987654")
	clock := time.Date(2026, 1, 1, 8, 0, 0, 0, time.UTC)
	s.now = func() time.Time { return clock }
	h := s.Handler()

	for i := 1; i <= 4; i++ {
		if rec := login(t, h, "10.0.0.9", "111111"); rec.Code != 401 {
			t.Fatalf("tentativa %d: %d", i, rec.Code)
		}
	}
	if rec := login(t, h, "10.0.0.9", "111111"); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("5ª tentativa errada deveria bloquear: %d", rec.Code)
	}
	// Bloqueado mesmo com o PIN certo.
	rec := login(t, h, "10.0.0.9", "987654")
	if rec.Code != http.StatusTooManyRequests || rec.Header().Get("Retry-After") == "" {
		t.Fatalf("IP bloqueado aceitou login: %d", rec.Code)
	}
	// Outro IP não é afetado.
	if rec := login(t, h, "10.0.0.10", "987654"); rec.Code != http.StatusSeeOther {
		t.Fatalf("outro IP: %d", rec.Code)
	}
	// Após 60 s o bloqueio acaba.
	clock = clock.Add(61 * time.Second)
	if rec := login(t, h, "10.0.0.9", "987654"); rec.Code != http.StatusSeeOther {
		t.Fatalf("após o bloqueio: %d", rec.Code)
	}
}

func uploadReq(t *testing.T, name string, content []byte) *http.Request {
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, _ := mw.CreateFormFile("file", name)
	_, _ = fw.Write(content)
	_ = mw.Close()
	req := httptest.NewRequest("POST", "/api/upload", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	return req
}

func TestUpload(t *testing.T) {
	fb := newFake()
	h := New(fb).Handler()

	rec := do(t, h, uploadReq(t, "pedido.ZPL", []byte("^XA^FO10,10^FDOi^FS^XZ")))
	if rec.Code != 200 || !decodeResult(t, rec).OK {
		t.Fatalf("upload válido: %d %s", rec.Code, rec.Body)
	}
	if _, ok := fb.raw["pedido.ZPL"]; !ok {
		t.Fatalf("PrintRaw não recebeu o arquivo: %v", fb.raw)
	}

	for name, content := range map[string]string{
		"foto.png":  "^XA^XZ",
		"texto.txt": "apenas um texto qualquer",
		"script.sh": "#!/bin/sh\n^XA",
		"semext":    "^XA^XZ",
	} {
		rec := do(t, h, uploadReq(t, name, []byte(content)))
		if rec.Code != 400 || decodeResult(t, rec).OK {
			t.Errorf("%s deveria ser rejeitado: %d", name, rec.Code)
		}
	}
	if len(fb.raw) != 1 {
		t.Fatalf("arquivos inválidos chegaram ao backend: %v", fb.raw)
	}

	// Caminho no nome do arquivo é descartado.
	rec = do(t, h, uploadReq(t, `..\..\x.prn`, []byte("^xa^xz")))
	if rec.Code != 200 {
		t.Fatalf("prn: %d %s", rec.Code, rec.Body)
	}
	if _, ok := fb.raw["x.prn"]; !ok {
		t.Fatalf("nome não foi limpo: %v", fb.raw)
	}
}

func TestBodyLimit(t *testing.T) {
	h := New(newFake()).Handler()
	big := bytes.Repeat([]byte("^XA"), (maxBodyBytes/3)+10)
	rec := do(t, h, uploadReq(t, "grande.zpl", big))
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("corpo > 20MB: %d", rec.Code)
	}
}

func TestHTMLEscapingAndHeaders(t *testing.T) {
	s := New(newFake())
	h := s.Handler()

	for _, p := range []string{"/", "/static/app.js", "/static/style.css"} {
		rec := get(t, h, p)
		if rec.Code != 200 {
			t.Fatalf("%s: %d", p, rec.Code)
		}
		if strings.Contains(rec.Body.String(), `<script>alert`) {
			t.Fatalf("%s contém nome de item sem escape", p)
		}
		if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("%s sem nosniff", p)
		}
		csp := rec.Header().Get("Content-Security-Policy")
		if !strings.Contains(csp, "default-src 'none'") || strings.Contains(csp, "unsafe-inline") {
			t.Errorf("%s CSP fraca: %q", p, csp)
		}
	}
	// A página não pode ter scripts ou estilos inline (a CSP os bloquearia).
	page := get(t, h, "/").Body.String()
	if strings.Contains(page, "<script>") || strings.Contains(page, "<style") || strings.Contains(page, " style=") {
		t.Error("página contém script/estilo inline")
	}

	// JSON não devolve < > crus.
	items := get(t, h, "/api/items").Body.String()
	if strings.Contains(items, "<script>") || strings.Contains(items, "<b>") {
		t.Fatalf("JSON contém HTML sem escape: %s", items)
	}

	// Mensagem de erro do login passa pelo html/template.
	_ = s.SetPIN("1234")
	rec := login(t, h, "10.1.1.1", `<script>alert(1)</script>`)
	if strings.Contains(rec.Body.String(), "<script>alert") {
		t.Fatal("login refletiu entrada sem escape")
	}

	// Sem listagem de diretório nem acesso a arquivos arbitrários.
	_ = s.SetPIN("")
	for _, p := range []string{"/static/", "/static/index.html", "/static/login.html", "/static/../server.go", "/server.go", "/static/%2e%2e/server.go"} {
		if rec := get(t, h, p); rec.Code == 200 {
			t.Errorf("%s deveria falhar, veio 200", p)
		}
	}
}

func TestThumbAndInfo(t *testing.T) {
	h := New(newFake()).Handler()
	rec := get(t, h, "/api/thumb?id=1&w=99999")
	if rec.Code != 200 || rec.Header().Get("Content-Type") != "image/png" ||
		!strings.Contains(rec.Header().Get("Cache-Control"), "max-age=60") {
		t.Fatalf("thumb: %d %v", rec.Code, rec.Header())
	}
	if rec := get(t, h, "/api/thumb?id=x"); rec.Code != 404 {
		t.Errorf("thumb inexistente: %d", rec.Code)
	}
	if rec := get(t, h, "/api/thumb?id=1&w=abc"); rec.Code != 400 {
		t.Errorf("largura inválida: %d", rec.Code)
	}
	var info map[string]any
	_ = json.Unmarshal(get(t, h, "/api/info").Body.Bytes(), &info)
	if info["printer"] != "Zebra GK420t" {
		t.Fatalf("info: %v", info)
	}
}

func TestStartStop(t *testing.T) {
	s := New(newFake())
	if err := s.Stop(); err != nil {
		t.Fatalf("Stop parado deveria ser no-op: %v", err)
	}
	if s.Running() || s.URLs() != nil {
		t.Fatal("não deveria estar rodando")
	}
	if err := s.Start(0, "12"); err == nil {
		t.Fatal("PIN inválido deveria falhar")
	}
	if err := s.Start(0, ""); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Stop() })
	if !s.Running() || s.Port() == 0 {
		t.Fatal("deveria estar rodando")
	}
	if err := s.Start(0, ""); err == nil {
		t.Fatal("Start duplo deveria falhar")
	}

	resp, err := http.Get("http://" + net.JoinHostPort("127.0.0.1", strconv.Itoa(s.Port())) + "/api/info")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || !strings.Contains(string(body), "Zebra") {
		t.Fatalf("GET real: %d %s", resp.StatusCode, body)
	}
	for _, u := range s.URLs() {
		if !strings.HasPrefix(u, "http://") || strings.HasPrefix(u, "http://127.") {
			t.Errorf("URL inesperada: %s", u)
		}
	}

	// Porta ocupada.
	other := New(newFake())
	if err := other.Start(s.Port(), ""); err == nil {
		_ = other.Stop()
		t.Fatal("porta ocupada deveria falhar")
	}

	if err := s.Stop(); err != nil {
		t.Fatal(err)
	}
	if s.Running() {
		t.Fatal("deveria ter parado")
	}
	if err := s.Stop(); err != nil {
		t.Fatal(err)
	}
	// Pode reiniciar depois de parar.
	if err := s.Start(0, "1234"); err != nil {
		t.Fatal(err)
	}
	if err := s.Stop(); err != nil {
		t.Fatal(err)
	}
}
