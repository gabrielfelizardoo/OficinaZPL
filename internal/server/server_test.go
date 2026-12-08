package server

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const (
	testHost = "192.168.0.10:8787" // a página é aberta pelo IP do computador
	testIP   = "192.0.2.1"         // IP do celular nos testes
	testPIN  = "246810"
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

var fakePQ = regexp.MustCompile(`\^PQ(\d+)`)

// PrintRaw conta como o app: cada ^XA é uma etiqueta, multiplicada pelo ^PQ.
func (f *fakeBackend) PrintRaw(name string, data []byte, maxLabels int) (string, int, error) {
	n := countXA(data)
	if m := fakePQ.FindSubmatch(data); m != nil {
		q, _ := strconv.Atoi(string(m[1]))
		n *= max(q, 1)
	}
	if n > maxLabels {
		return "", 0, &LabelLimitError{Labels: n}
	}
	f.mu.Lock()
	f.raw[name] = data
	f.mu.Unlock()
	return "arquivo enviado", n, nil
}
func (f *fakeBackend) PrinterName() string { return "Zebra GK420t" }

func (f *fakeBackend) printedCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.printed)
}

func do(t *testing.T, h http.Handler, req *http.Request) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// newReq monta um pedido como o celular faz: Host = IP:porta do computador.
func newReq(method, target string, body io.Reader) *http.Request {
	req := httptest.NewRequest(method, "http://"+testHost+target, body)
	req.RemoteAddr = testIP + ":5555"
	return req
}

func get(t *testing.T, h http.Handler, target string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	req := newReq("GET", target, nil)
	for _, c := range cookies {
		req.AddCookie(c)
	}
	return do(t, h, req)
}

func postJSON(t *testing.T, h http.Handler, target string, v any, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	b, _ := json.Marshal(v)
	req := newReq("POST", target, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	for _, c := range cookies {
		req.AddCookie(c)
	}
	return do(t, h, req)
}

func loginReq(ip, pin, origin, referer string) *http.Request {
	form := url.Values{"pin": {pin}}
	req := newReq("POST", "/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.RemoteAddr = ip + ":5555"
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	if referer != "" {
		req.Header.Set("Referer", referer)
	}
	return req
}

// login envia o formulário do PIN como o navegador, com Origin da própria página.
func login(t *testing.T, h http.Handler, ip, pin string) *httptest.ResponseRecorder {
	return do(t, h, loginReq(ip, pin, "http://"+testHost, ""))
}

func sessionOf(rec *httptest.ResponseRecorder) *http.Cookie {
	for _, c := range rec.Result().Cookies() {
		if c.Name == sessionCookie {
			return c
		}
	}
	return nil
}

// newAuthed cria um servidor com PIN e já entra pelo IP de testes.
func newAuthed(t *testing.T, b Backend) (*Server, http.Handler, *http.Cookie) {
	t.Helper()
	s := New(b)
	if err := s.SetPIN(testPIN); err != nil {
		t.Fatal(err)
	}
	h := s.Handler()
	rec := login(t, h, testIP, testPIN)
	c := sessionOf(rec)
	if rec.Code != http.StatusSeeOther || c == nil {
		t.Fatalf("login de teste falhou: %d %s", rec.Code, rec.Body)
	}
	return s, h, c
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
	_, h, c := newAuthed(t, newFake())

	var all []Item
	rec := get(t, h, "/api/items", c)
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
		rec := get(t, h, "/api/items?q="+url.QueryEscape(q), c)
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
	if body := strings.TrimSpace(get(t, h, "/api/items?q=zzz", c).Body.String()); body != "[]" {
		t.Errorf("vazio deveria ser [], veio %s", body)
	}
}

func TestPrint(t *testing.T) {
	fb := newFake()
	_, h, c := newAuthed(t, fb)

	rec := postJSON(t, h, "/api/print", PrintRequest{ID: "1", Quantity: 5, Vars: map[string]string{"LOTE": "A1"}}, c)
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
		rec := postJSON(t, h, "/api/print", bad, c)
		if rec.Code != 400 || decodeResult(t, rec).OK {
			t.Errorf("%+v: esperava 400, veio %d", bad, rec.Code)
		}
	}
	if len(fb.printed) != 1 {
		t.Fatalf("pedidos inválidos chegaram ao backend")
	}

	rec = postJSON(t, h, "/api/print", PrintRequest{ID: "nao-existe", Quantity: 1}, c)
	r := decodeResult(t, rec)
	if rec.Code != http.StatusUnprocessableEntity || r.OK || !strings.Contains(r.Message, "não encontrada") {
		t.Fatalf("id desconhecido: %d %+v", rec.Code, r)
	}

	// JSON malformado e content-type errado.
	req := newReq("POST", "/api/print", strings.NewReader("{"))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(c)
	if rec := do(t, h, req); rec.Code != 400 {
		t.Errorf("JSON inválido: %d", rec.Code)
	}
	req = newReq("POST", "/api/print", strings.NewReader(`{"id":"1","quantity":1}`))
	req.Header.Set("Content-Type", "text/plain")
	req.AddCookie(c)
	if rec := do(t, h, req); rec.Code != http.StatusUnsupportedMediaType {
		t.Errorf("text/plain: %d", rec.Code)
	}
}

// Pedidos pequenos não podem virar muita memória: corpo de 64 KB, valores de até
// 256 caracteres, até 50 variáveis e quantidade × texto limitada.
func TestPrintRequestLimits(t *testing.T) {
	fb := newFake()
	_, h, c := newAuthed(t, fb)

	ok := func(req PrintRequest) {
		t.Helper()
		if rec := postJSON(t, h, "/api/print", req, c); rec.Code != 200 {
			t.Fatalf("deveria aceitar: %d %s", rec.Code, rec.Body)
		}
	}
	bad := func(status int, req any, want string) {
		t.Helper()
		rec := postJSON(t, h, "/api/print", req, c)
		if rec.Code != status || !strings.Contains(rec.Body.String(), want) {
			t.Fatalf("esperava %d com %q, veio %d %s", status, want, rec.Code, rec.Body)
		}
	}

	ok(PrintRequest{ID: "1", Quantity: 1, Vars: map[string]string{"LOTE": strings.Repeat("ç", maxVarValue)}})
	bad(400, PrintRequest{ID: "1", Quantity: 1, Vars: map[string]string{"LOTE": strings.Repeat("a", maxVarValue+1)}}, "256 caracteres")
	bad(400, PrintRequest{ID: "1", Quantity: 1, Vars: map[string]string{strings.Repeat("n", maxVarName+1): "x"}}, "Nome de variável")

	many := map[string]string{}
	for i := 0; i <= maxVars; i++ {
		many[fmt.Sprintf("v%d", i)] = "x"
	}
	bad(400, PrintRequest{ID: "1", Quantity: 1, Vars: many}, "Variáveis demais")

	// 256 caracteres × 9999 unidades passa do limite de trabalho; × 100 não.
	big := map[string]string{"LOTE": strings.Repeat("_", maxVarValue)}
	bad(400, PrintRequest{ID: "1", Quantity: maxQuantity, Vars: big}, "grandes demais para essa quantidade")
	ok(PrintRequest{ID: "1", Quantity: 100, Vars: big})

	// Corpo acima de 64 KB nem é lido até o fim.
	pad := map[string]any{"id": "1", "quantity": 1, "pad": strings.Repeat("x", maxJSONBytes)}
	bad(http.StatusRequestEntityTooLarge, pad, "grande demais")

	if n := fb.printedCount(); n != 2 {
		t.Fatalf("esperava 2 impressões, houve %d", n)
	}
}

// {{seq}} não pode passar de 12 dígitos nem estourar o inteiro.
func TestSeqLimits(t *testing.T) {
	fb := newFake()
	_, h, c := newAuthed(t, fb)
	for _, start := range []int{MaxSeq, MaxSeq - 1, math.MaxInt64 - 1, math.MaxInt64} {
		rec := postJSON(t, h, "/api/print", PrintRequest{ID: "2", Quantity: 3, SeqStart: start}, c)
		if rec.Code != 400 || !strings.Contains(rec.Body.String(), "dígitos") {
			t.Errorf("início %d: esperava 400, veio %d %s", start, rec.Code, rec.Body)
		}
	}
	// O último número possível ainda vale.
	if rec := postJSON(t, h, "/api/print", PrintRequest{ID: "2", Quantity: 3, SeqStart: MaxSeq - 2}, c); rec.Code != 200 {
		t.Fatalf("até o limite deveria passar: %d %s", rec.Code, rec.Body)
	}
	if fb.printedCount() != 1 {
		t.Fatal("pedido com numeração inválida chegou ao backend")
	}
}

func TestCrossOriginPostRejected(t *testing.T) {
	fb := newFake()
	_, h, c := newAuthed(t, fb)
	b, _ := json.Marshal(PrintRequest{ID: "1", Quantity: 1})
	for _, origin := range []string{"http://evil.example", "null", "http://192.168.0.10:9999"} {
		req := newReq("POST", "/api/print", bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", origin)
		req.AddCookie(c)
		if rec := do(t, h, req); rec.Code != http.StatusForbidden {
			t.Fatalf("Origin %s: esperava 403, veio %d", origin, rec.Code)
		}
	}
	req := newReq("POST", "/api/print", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "http://"+testHost)
	req.AddCookie(c)
	if rec := do(t, h, req); rec.Code != 200 {
		t.Fatalf("mesma origem: esperava 200, veio %d %s", rec.Code, rec.Body)
	}
	if fb.printedCount() != 1 {
		t.Fatal("pedido de outra origem chegou ao backend")
	}
}

// browserOrigin imita o que o Chrome manda em Origin e Referer quando uma página
// envia um formulário POST, conforme a Referrer-Policy dela (especificação Fetch,
// "serializing a request origin"; testado no Chrome pela auditoria).
func browserOrigin(policy string, page, action *url.URL) (origin, referer string) {
	same := strings.EqualFold(page.Scheme, action.Scheme) && strings.EqualFold(page.Host, action.Host)
	pageOrigin := page.Scheme + "://" + page.Host
	origin = pageOrigin
	switch policy {
	case "no-referrer":
		origin = "null"
	case "same-origin":
		if !same {
			origin = "null"
		}
	case "", "strict-origin-when-cross-origin", "strict-origin", "no-referrer-when-downgrade":
		if page.Scheme == "https" && action.Scheme != "https" {
			origin = "null"
		}
	}
	switch {
	case policy == "no-referrer":
	case policy == "same-origin":
		if same {
			referer = page.String()
		}
	case same:
		referer = page.String()
	default:
		referer = pageOrigin + "/"
	}
	return origin, referer
}

// O formulário do PIN precisa funcionar no Chrome: com "Referrer-Policy: no-referrer"
// ele manda "Origin: null" e o próprio servidor recusava o login.
func TestLoginFormWorksInChrome(t *testing.T) {
	s := New(newFake())
	if err := s.SetPIN(testPIN); err != nil {
		t.Fatal(err)
	}
	h := s.Handler()

	page, _ := url.Parse("http://" + testHost + "/")
	rec := get(t, h, "/")
	m := regexp.MustCompile(`<form[^>]*method="post"[^>]*action="([^"]+)"`).FindStringSubmatch(rec.Body.String())
	if m == nil {
		t.Fatalf("página sem o formulário do PIN: %s", rec.Body)
	}
	action, err := page.Parse(m[1])
	if err != nil {
		t.Fatal(err)
	}
	policy := rec.Header().Get("Referrer-Policy")
	origin, referer := browserOrigin(policy, page, action)
	if origin == "null" {
		t.Fatalf("com Referrer-Policy %q o Chrome manda Origin: null e o login é recusado", policy)
	}
	rec = do(t, h, loginReq(testIP, testPIN, origin, referer))
	if rec.Code != http.StatusSeeOther || sessionOf(rec) == nil {
		t.Fatalf("login pelo formulário (Origin %q): %d %s", origin, rec.Code, rec.Body)
	}

	// A política antiga reproduzida: Origin null, recusado (e continua recusado).
	if o, _ := browserOrigin("no-referrer", page, action); o != "null" {
		t.Fatalf("simulação errada: %q", o)
	}
	if rec := do(t, h, loginReq(testIP, testPIN, "null", "")); rec.Code != http.StatusForbidden {
		t.Fatalf("Origin null deveria continuar recusado: %d", rec.Code)
	}
}

// Só IP ou "localhost" no Host: um domínio apontado para este computador (DNS
// rebinding) não pode ler a biblioteca nem imprimir.
func TestHostHeader(t *testing.T) {
	fb := newFake()
	_, h, c := newAuthed(t, fb)

	for _, host := range []string{"192.168.0.10:8787", "192.168.0.10", "127.0.0.1:8787", "localhost:8787",
		"LOCALHOST", "[::1]:8787", "[::1]", "[fe80::1]:8787", "10.0.0.2:80"} {
		req := newReq("GET", "/", nil)
		req.Host = host
		if rec := do(t, h, req); rec.Code != 200 {
			t.Errorf("Host %q deveria ser aceito: %d", host, rec.Code)
		}
	}
	for _, host := range []string{"", "evil.example", "rebind.atacante.example:8787", "localhost.evil.example",
		"127.0.0.1.nip.io:8787", "oficina.local:8787", "[evil]:8787", "192.168.0.10.evil.example"} {
		for _, p := range []string{"/", "/api/items", "/static/app.js"} {
			req := newReq("GET", p, nil)
			req.Host = host
			req.AddCookie(c)
			if rec := do(t, h, req); rec.Code != http.StatusMisdirectedRequest {
				t.Errorf("Host %q em %s: esperava 421, veio %d", host, p, rec.Code)
			}
		}
	}

	// O cenário da página maliciosa: Host e Origin do domínio dela, com a sessão de quem está no PC.
	b, _ := json.Marshal(PrintRequest{ID: "1", Quantity: 3})
	req := httptest.NewRequest("POST", "http://rebind.atacante.example:8787/api/print", bytes.NewReader(b))
	req.RemoteAddr = testIP + ":5555"
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "http://rebind.atacante.example:8787")
	req.AddCookie(c)
	if rec := do(t, h, req); rec.Code != http.StatusMisdirectedRequest {
		t.Fatalf("print com Host de domínio: %d", rec.Code)
	}
	if fb.printedCount() != 0 {
		t.Fatal("imprimiu com Host de domínio")
	}
}

// O PIN é obrigatório: não existe servidor "aberto".
func TestPINRequired(t *testing.T) {
	s := New(newFake())
	h := s.Handler()
	if s.HasPIN() {
		t.Fatal("servidor novo não tem PIN")
	}
	// Sem PIN definido, ninguém entra: nem com PIN vazio.
	for _, pin := range []string{"", "0000", testPIN} {
		if rec := login(t, h, "10.0.0.7", pin); rec.Code == http.StatusSeeOther || sessionOf(rec) != nil {
			t.Fatalf("sem PIN definido, %q entrou: %d", pin, rec.Code)
		}
	}
	for _, p := range []string{"/api/items", "/api/info"} {
		if rec := get(t, h, p); rec.Code != 401 {
			t.Errorf("%s sem PIN definido: %d", p, rec.Code)
		}
	}

	for _, pin := range []string{"", "1234", "12345", "12ab56", "123456789", " 123456"} {
		if err := s.SetPIN(pin); err == nil {
			t.Errorf("SetPIN(%q) deveria falhar", pin)
		}
		if err := s.Start(0, pin); err == nil {
			_ = s.Stop()
			t.Fatalf("Start com PIN %q deveria falhar", pin)
		}
	}
	for _, pin := range []string{"123456", "1234567", "12345678"} {
		if err := s.SetPIN(pin); err != nil {
			t.Errorf("SetPIN(%q): %v", pin, err)
		}
	}
	if !s.HasPIN() {
		t.Fatal("deveria ter PIN")
	}

	seen := map[string]bool{}
	for i := 0; i < 50; i++ {
		pin, err := GeneratePIN()
		if err != nil {
			t.Fatal(err)
		}
		if len(pin) != 6 || !ValidPIN(pin) {
			t.Fatalf("PIN gerado inválido: %q", pin)
		}
		seen[pin] = true
	}
	if len(seen) < 45 {
		t.Fatalf("PINs gerados se repetem demais: %d distintos em 50", len(seen))
	}
}

func TestPINFlow(t *testing.T) {
	s := New(newFake())
	if err := s.SetPIN("432198"); err != nil {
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
	if rec := do(t, h, uploadReq(t, "a.zpl", []byte("^XA^XZ"))); rec.Code != 401 {
		t.Errorf("upload sem sessão: %d", rec.Code)
	}
	page := get(t, h, "/").Body.String()
	if !strings.Contains(page, `action="/login"`) || strings.Contains(page, "app.js") || !strings.Contains(page, `minlength="6"`) {
		t.Fatalf("página sem sessão deveria ser o formulário de PIN")
	}

	// PIN errado.
	rec := login(t, h, "10.0.0.5", "000000")
	if rec.Code != 401 || !strings.Contains(rec.Body.String(), "PIN incorreto") {
		t.Fatalf("PIN errado: %d", rec.Code)
	}
	if len(rec.Result().Cookies()) != 0 {
		t.Fatal("PIN errado não pode gerar cookie")
	}

	// PIN certo (espaços digitados no meio são ignorados).
	rec = login(t, h, "10.0.0.5", "432 198")
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("PIN certo: %d", rec.Code)
	}
	sess := sessionOf(rec)
	if sess == nil || !sess.HttpOnly || sess.SameSite != http.SameSiteStrictMode || len(sess.Value) < 40 ||
		sess.MaxAge != int((8*time.Hour)/time.Second) || sess.Path != "/" {
		t.Fatalf("cookie de sessão inadequado: %+v", sess)
	}
	from := func(ip, p string, c *http.Cookie) int {
		req := newReq("GET", p, nil)
		req.RemoteAddr = ip + ":40000"
		req.AddCookie(c)
		return do(t, h, req).Code
	}
	if code := from("10.0.0.5", "/api/items", sess); code != 200 {
		t.Fatalf("com sessão: %d", code)
	}
	req := newReq("GET", "/", nil)
	req.RemoteAddr = "10.0.0.5:1"
	req.AddCookie(sess)
	if rec := do(t, h, req); !strings.Contains(rec.Body.String(), "app.js") {
		t.Fatal("com sessão deveria mostrar a página principal")
	}
	if code := from("10.0.0.5", "/api/items", &http.Cookie{Name: sessionCookie, Value: "forjado"}); code != 401 {
		t.Fatalf("cookie forjado aceito: %d", code)
	}

	// Trocar o PIN derruba as sessões.
	if err := s.SetPIN("135790"); err != nil {
		t.Fatal(err)
	}
	if code := from("10.0.0.5", "/api/items", sess); code != 401 {
		t.Fatalf("sessão deveria cair com o PIN novo: %d", code)
	}
}

// A sessão vale só para o IP que digitou o PIN, e por 8 horas.
func TestSessionBoundToIP(t *testing.T) {
	s := New(newFake())
	_ = s.SetPIN(testPIN)
	clock := time.Date(2026, 1, 1, 8, 0, 0, 0, time.UTC)
	s.now = func() time.Time { return clock }
	h := s.Handler()
	sess := sessionOf(login(t, h, "10.0.0.5", testPIN))
	if sess == nil {
		t.Fatal("login falhou")
	}
	from := func(ip string) int {
		req := newReq("GET", "/api/items", nil)
		req.RemoteAddr = ip + ":2222"
		req.AddCookie(sess)
		return do(t, h, req).Code
	}
	if code := from("10.0.0.5"); code != 200 {
		t.Fatalf("mesmo IP: %d", code)
	}
	if code := from("10.0.0.99"); code != 401 {
		t.Fatalf("cookie reaproveitado de outro IP: %d", code)
	}
	if code := from("10.0.0.5"); code != 200 {
		t.Fatalf("o dono da sessão continua: %d", code)
	}
	clock = clock.Add(8*time.Hour - time.Minute)
	if code := from("10.0.0.5"); code != 200 {
		t.Fatalf("antes de 8 h: %d", code)
	}
	clock = clock.Add(2 * time.Minute)
	if code := from("10.0.0.5"); code != 401 {
		t.Fatalf("sessão deveria expirar em 8 h: %d", code)
	}

	// Muitas sessões não crescem sem limite.
	for i := 0; i < maxSessions+50; i++ {
		login(t, h, fmt.Sprintf("10.1.%d.%d", i/250, 1+i%250), testPIN)
	}
	s.authMu.Lock()
	n := len(s.sessions)
	s.authMu.Unlock()
	if n > maxSessions {
		t.Fatalf("%d sessões guardadas (máximo %d)", n, maxSessions)
	}
}

// A cada 5 erros o IP espera, e a espera dobra a cada bloqueio, até 1 hora.
func TestPINLockoutProgressive(t *testing.T) {
	s := New(newFake())
	_ = s.SetPIN("987654")
	clock := time.Date(2026, 1, 1, 8, 0, 0, 0, time.UTC)
	s.now = func() time.Time { return clock }
	h := s.Handler()

	fiveWrong := func(ip string) *httptest.ResponseRecorder {
		t.Helper()
		for i := 1; i <= 4; i++ {
			if rec := login(t, h, ip, "111111"); rec.Code != 401 {
				t.Fatalf("%s tentativa %d: %d", ip, i, rec.Code)
			}
		}
		return login(t, h, ip, "111111")
	}

	rec := fiveWrong("10.0.0.9")
	if rec.Code != http.StatusTooManyRequests || rec.Header().Get("Retry-After") != "60" {
		t.Fatalf("5ª tentativa errada deveria bloquear por 60 s: %d %q", rec.Code, rec.Header().Get("Retry-After"))
	}
	// Bloqueado mesmo com o PIN certo.
	rec = login(t, h, "10.0.0.9", "987654")
	if rec.Code != http.StatusTooManyRequests || !strings.Contains(rec.Body.String(), "Aguarde 60 segundos") {
		t.Fatalf("IP bloqueado aceitou login: %d %s", rec.Code, rec.Body)
	}
	// Outro IP não é afetado.
	if rec := login(t, h, "10.0.0.10", "987654"); rec.Code != http.StatusSeeOther {
		t.Fatalf("outro IP: %d", rec.Code)
	}
	// Depois do 1º bloqueio, mais 5 erros bloqueiam por 2 minutos.
	clock = clock.Add(61 * time.Second)
	rec = fiveWrong("10.0.0.9")
	if rec.Code != http.StatusTooManyRequests || rec.Header().Get("Retry-After") != "120" {
		t.Fatalf("2º bloqueio deveria durar 120 s: %d %q", rec.Code, rec.Header().Get("Retry-After"))
	}
	clock = clock.Add(61 * time.Second)
	if rec := login(t, h, "10.0.0.9", "987654"); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("61 s não bastam no 2º bloqueio: %d", rec.Code)
	}
	clock = clock.Add(60 * time.Second)
	if rec := login(t, h, "10.0.0.9", "987654"); rec.Code != http.StatusSeeOther {
		t.Fatalf("após o 2º bloqueio: %d", rec.Code)
	}

	// A espera dobra até o teto de 1 hora (intervalos longos para não acionar o limite geral).
	want := []int{60, 120, 240, 480, 960, 1920, 3600, 3600}
	for i, w := range want {
		clock = clock.Add(11 * time.Minute)
		rec := fiveWrong("10.0.0.11")
		if got := rec.Header().Get("Retry-After"); rec.Code != http.StatusTooManyRequests || got != strconv.Itoa(w) {
			t.Fatalf("bloqueio %d: esperava %d s, veio %d %q", i+1, w, rec.Code, got)
		}
		clock = clock.Add(time.Duration(w) * time.Second)
	}
	if rec := login(t, h, "10.0.0.11", "111111"); !strings.Contains(rec.Body.String(), "PIN incorreto") {
		t.Fatalf("passado o bloqueio, volta a conferir o PIN: %s", rec.Body)
	}
}

// Trocar de IP não ajuda: 20 erros em 10 minutos, somando a rede, pausam a
// entrada com PIN para todos por 15 minutos (quem já entrou continua).
func TestPINGlobalPause(t *testing.T) {
	s := New(newFake())
	_ = s.SetPIN("731600")
	clock := time.Date(2026, 1, 1, 8, 0, 0, 0, time.UTC)
	s.now = func() time.Time { return clock }
	h := s.Handler()
	inside := sessionOf(login(t, h, "10.0.0.2", "731600"))

	for i := 1; i < globalMaxFailures; i++ {
		if rec := login(t, h, fmt.Sprintf("10.0.1.%d", i), "000000"); rec.Code != 401 {
			t.Fatalf("erro %d: %d", i, rec.Code)
		}
	}
	rec := login(t, h, "10.0.1.200", "000000")
	if rec.Code != http.StatusTooManyRequests || !strings.Contains(rec.Body.String(), "pausada") {
		t.Fatalf("20º erro deveria pausar o login: %d %s", rec.Code, rec.Body)
	}
	if rec := login(t, h, "10.0.0.3", "731600"); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("durante a pausa ninguém entra: %d", rec.Code)
	}
	req := newReq("GET", "/api/items", nil)
	req.RemoteAddr = "10.0.0.2:1"
	req.AddCookie(inside)
	if rec := do(t, h, req); rec.Code != 200 {
		t.Fatalf("quem já tinha entrado continua: %d", rec.Code)
	}
	clock = clock.Add(globalLockout + time.Second)
	if rec := login(t, h, "10.0.0.3", "731600"); rec.Code != http.StatusSeeOther {
		t.Fatalf("depois da pausa: %d", rec.Code)
	}

	// Força bruta trocando de IP a cada bloqueio, sem o relógio andar (como na auditoria):
	// o servidor confere no máximo 20 PINs e, daí em diante, só responde "pausada".
	clock = clock.Add(time.Hour)
	evaluated, paused, ipIdx := 0, 0, 0
	for pin := 0; pin < 2000; pin++ {
		ip := fmt.Sprintf("192.168.%d.%d", 1+ipIdx/250, 2+ipIdx%250)
		rec := login(t, h, ip, fmt.Sprintf("%06d", pin))
		switch {
		case rec.Code == http.StatusSeeOther:
			t.Fatalf("PIN achado por força bruta")
		case strings.Contains(rec.Body.String(), "pausada"):
			if paused == 0 {
				evaluated++ // o erro que causou a pausa
			}
			paused++
		case rec.Code == http.StatusUnauthorized:
			evaluated++
		case rec.Code == http.StatusTooManyRequests:
			evaluated++ // 5º erro deste IP: bloqueado, troca de IP
			ipIdx++
		}
	}
	if evaluated > globalMaxFailures || paused == 0 {
		t.Fatalf("%d PINs conferidos (máximo %d); pausas: %d", evaluated, globalMaxFailures, paused)
	}
}

func uploadReq(t *testing.T, name string, content []byte, cookies ...*http.Cookie) *http.Request {
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	_ = mw.WriteField("outro", "campo antes do arquivo")
	fw, _ := mw.CreateFormFile("file", name)
	_, _ = fw.Write(content)
	_ = mw.Close()
	req := newReq("POST", "/api/upload", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	for _, c := range cookies {
		req.AddCookie(c)
	}
	return req
}

func TestUpload(t *testing.T) {
	fb := newFake()
	_, h, c := newAuthed(t, fb)

	rec := do(t, h, uploadReq(t, "pedido.ZPL", []byte("^XA^FO10,10^FDOi^FS^XZ"), c))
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
		rec := do(t, h, uploadReq(t, name, []byte(content), c))
		if rec.Code != 400 || decodeResult(t, rec).OK {
			t.Errorf("%s deveria ser rejeitado: %d", name, rec.Code)
		}
	}
	if len(fb.raw) != 1 {
		t.Fatalf("arquivos inválidos chegaram ao backend: %v", fb.raw)
	}

	// Caminho no nome do arquivo é descartado.
	rec = do(t, h, uploadReq(t, `..\..\x.prn`, []byte("^xa^xz"), c))
	if rec.Code != 200 {
		t.Fatalf("prn: %d %s", rec.Code, rec.Body)
	}
	if _, ok := fb.raw["x.prn"]; !ok {
		t.Fatalf("nome não foi limpo: %v", fb.raw)
	}

	// Sem o campo do arquivo, ou sem multipart.
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	_ = mw.WriteField("x", "y")
	_ = mw.Close()
	req := newReq("POST", "/api/upload", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.AddCookie(c)
	if rec := do(t, h, req); rec.Code != 400 || !strings.Contains(rec.Body.String(), "Escolha um arquivo") {
		t.Fatalf("sem arquivo: %d %s", rec.Code, rec.Body)
	}
	req = newReq("POST", "/api/upload", strings.NewReader("^XA^XZ"))
	req.Header.Set("Content-Type", "text/plain")
	req.AddCookie(c)
	if rec := do(t, h, req); rec.Code != 400 {
		t.Fatalf("sem multipart: %d", rec.Code)
	}
}

func TestBodyLimit(t *testing.T) {
	fb := newFake()
	_, h, c := newAuthed(t, fb)
	big := bytes.Repeat([]byte("^XA"), (maxUploadBytes/3)+10)
	rec := do(t, h, uploadReq(t, "grande.zpl", big, c))
	if rec.Code != http.StatusRequestEntityTooLarge || !strings.Contains(rec.Body.String(), "20 MB") {
		t.Fatalf("corpo > 20MB: %d %s", rec.Code, rec.Body)
	}
	if len(fb.raw) != 0 {
		t.Fatal("arquivo grande chegou ao backend")
	}
	// O formulário do PIN também tem limite.
	req := loginReq(testIP, strings.Repeat("1", maxJSONBytes+10), "http://"+testHost, "")
	if rec := do(t, h, req); rec.Code != 400 {
		t.Fatalf("formulário enorme: %d", rec.Code)
	}
}

// slowBackend segura cada impressão até liberar, e mede quantas rodaram juntas.
type slowBackend struct {
	*fakeBackend
	started  chan struct{}
	release  chan struct{}
	inFlight atomic.Int32
	maxSeen  atomic.Int32
}

func (b *slowBackend) enter() func() {
	n := b.inFlight.Add(1)
	for {
		m := b.maxSeen.Load()
		if n <= m || b.maxSeen.CompareAndSwap(m, n) {
			break
		}
	}
	b.started <- struct{}{}
	<-b.release
	return func() { b.inFlight.Add(-1) }
}

func (b *slowBackend) Print(req PrintRequest) (string, error) {
	defer b.enter()()
	return b.fakeBackend.Print(req)
}

func (b *slowBackend) PrintRaw(name string, data []byte, maxLabels int) (string, int, error) {
	defer b.enter()()
	return b.fakeBackend.PrintRaw(name, data, maxLabels)
}

// Um pedido de impressão por vez: os outros esperam a vez e, se demorar, recebem
// "ocupada" sem ler o arquivo para a memória.
func TestOnePrintAtATime(t *testing.T) {
	sb := &slowBackend{fakeBackend: newFake(), started: make(chan struct{}, 100), release: make(chan struct{})}
	s, h, c := newAuthed(t, sb)
	s.printWait = 50 * time.Millisecond

	first := make(chan int)
	go func() { first <- postJSON(t, h, "/api/print", PrintRequest{ID: "1", Quantity: 1}, c).Code }()
	<-sb.started

	rec := postJSON(t, h, "/api/print", PrintRequest{ID: "1", Quantity: 1}, c)
	if rec.Code != http.StatusServiceUnavailable || rec.Header().Get("Retry-After") == "" ||
		!strings.Contains(decodeResult(t, rec).Message, "ocupada") {
		t.Fatalf("segundo pedido: esperava 503, veio %d %s", rec.Code, rec.Body)
	}
	body := &countingWriter{}
	up := uploadReq(t, "a.zpl", []byte("^XA^XZ"), c)
	up.Body = io.NopCloser(io.TeeReader(up.Body, body))
	if rec := do(t, h, up); rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("envio durante outra impressão: %d", rec.Code)
	}
	if body.n.Load() != 0 {
		t.Fatalf("o envio foi lido (%d bytes) mesmo sem a vez de imprimir", body.n.Load())
	}

	close(sb.release)
	if code := <-first; code != 200 {
		t.Fatalf("primeiro pedido: %d", code)
	}

	// Com espera suficiente, todos imprimem, um de cada vez.
	s.printWait = 10 * time.Second
	var wg sync.WaitGroup
	codes := make(chan int, 8)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if i%2 == 0 {
				codes <- postJSON(t, h, "/api/print", PrintRequest{ID: "1", Quantity: 1}, c).Code
			} else {
				codes <- do(t, h, uploadReq(t, fmt.Sprintf("f%d.zpl", i), []byte("^XA^XZ"), c)).Code
			}
		}(i)
	}
	wg.Wait()
	close(codes)
	for code := range codes {
		if code != 200 {
			t.Fatalf("pedido simultâneo: %d", code)
		}
	}
	if m := sb.maxSeen.Load(); m != 1 {
		t.Fatalf("%d impressões rodaram ao mesmo tempo", m)
	}
}

// countingWriter conta quantos bytes do corpo o servidor leu.
type countingWriter struct{ n atomic.Int64 }

func (c *countingWriter) Write(p []byte) (int, error) { c.n.Add(int64(len(p))); return len(p), nil }

// Limite de etiquetas pela rede: um pedido grande de uma vez e, depois, 2000 por minuto.
func TestLabelRateLimit(t *testing.T) {
	fb := newFake()
	s, h, c := newAuthed(t, fb)
	clock := time.Date(2026, 1, 1, 8, 0, 0, 0, time.UTC)
	s.now = func() time.Time { return clock }

	if rec := postJSON(t, h, "/api/print", PrintRequest{ID: "1", Quantity: maxQuantity}, c); rec.Code != 200 {
		t.Fatalf("pedido grande: %d %s", rec.Code, rec.Body)
	}
	rec := postJSON(t, h, "/api/print", PrintRequest{ID: "1", Quantity: 1}, c)
	if rec.Code != http.StatusTooManyRequests || rec.Header().Get("Retry-After") == "" ||
		!strings.Contains(decodeResult(t, rec).Message, "2000 por minuto") {
		t.Fatalf("limite esgotado: %d %s", rec.Code, rec.Body)
	}
	clock = clock.Add(30 * time.Second) // +1000
	if rec := postJSON(t, h, "/api/print", PrintRequest{ID: "1", Quantity: 1000}, c); rec.Code != 200 {
		t.Fatalf("depois de 30 s cabem 1000: %d %s", rec.Code, rec.Body)
	}
	if rec := postJSON(t, h, "/api/print", PrintRequest{ID: "1", Quantity: 1}, c); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("de novo esgotado: %d", rec.Code)
	}
	if n := fb.printedCount(); n != 2 {
		t.Fatalf("esperava 2 impressões, houve %d", n)
	}

	clock = clock.Add(time.Minute) // +2000
	// Pedido que falha não gasta o limite.
	if rec := postJSON(t, h, "/api/print", PrintRequest{ID: "nao-existe", Quantity: 1500}, c); rec.Code != 422 {
		t.Fatalf("id desconhecido: %d", rec.Code)
	}
	if b := s.labelBudget(); b != 2000 {
		t.Fatalf("saldo depois da falha: %d", b)
	}
	// Envio de arquivo: os ^XA contam antes de chamar o app…
	if rec := do(t, h, uploadReq(t, "muitas.zpl", bytes.Repeat([]byte("^XA^XZ"), 2001), c)); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("2001 etiquetas num arquivo: %d %s", rec.Code, rec.Body)
	}
	// …e o ^PQ conta no app.
	if rec := do(t, h, uploadReq(t, "pq.zpl", []byte("^XA^FDx^FS^PQ5000^XZ"), c)); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("^PQ5000: %d %s", rec.Code, rec.Body)
	}
	if len(fb.raw) != 0 {
		t.Fatal("arquivos acima do limite chegaram à impressora")
	}
	if rec := do(t, h, uploadReq(t, "tres.zpl", []byte("^XA^XZ^XA^XZ^XA^FDx^FS^PQ2^XZ"), c)); rec.Code != 200 {
		t.Fatalf("arquivo pequeno: %d %s", rec.Code, rec.Body)
	}
	if b := s.labelBudget(); b != 2000-6 {
		t.Fatalf("o envio deveria gastar 6 etiquetas: saldo %d", b)
	}
	// Mais do que cabe num pedido nunca passa.
	clock = clock.Add(time.Hour)
	rec = do(t, h, uploadReq(t, "enorme.zpl", bytes.Repeat([]byte("^XA^XZ"), labelBurst+1), c))
	if rec.Code != http.StatusRequestEntityTooLarge || !strings.Contains(rec.Body.String(), "9999") {
		t.Fatalf("acima de 9999 por pedido: %d %s", rec.Code, rec.Body)
	}
}

func TestHTMLEscapingAndHeaders(t *testing.T) {
	_, h, c := newAuthed(t, newFake())

	for _, p := range []string{"/", "/static/app.js", "/static/style.css"} {
		rec := get(t, h, p, c)
		if rec.Code != 200 {
			t.Fatalf("%s: %d", p, rec.Code)
		}
		if strings.Contains(rec.Body.String(), `<script>alert`) {
			t.Fatalf("%s contém nome de item sem escape", p)
		}
		if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("%s sem nosniff", p)
		}
		if got := rec.Header().Get("Referrer-Policy"); got != "same-origin" {
			t.Errorf("%s Referrer-Policy %q", p, got)
		}
		csp := rec.Header().Get("Content-Security-Policy")
		if !strings.Contains(csp, "default-src 'none'") || strings.Contains(csp, "unsafe-inline") {
			t.Errorf("%s CSP fraca: %q", p, csp)
		}
	}
	// A página não pode ter scripts ou estilos inline (a CSP os bloquearia).
	for _, page := range []string{get(t, h, "/", c).Body.String(), get(t, h, "/").Body.String()} {
		if strings.Contains(page, "<script>") || strings.Contains(page, "<style") || strings.Contains(page, " style=") {
			t.Error("página contém script/estilo inline")
		}
	}

	// JSON não devolve < > crus.
	items := get(t, h, "/api/items", c).Body.String()
	if strings.Contains(items, "<script>") || strings.Contains(items, "<b>") {
		t.Fatalf("JSON contém HTML sem escape: %s", items)
	}

	// Mensagem de erro do login passa pelo html/template.
	rec := login(t, h, "10.1.1.1", `<script>alert(1)</script>`)
	if strings.Contains(rec.Body.String(), "<script>alert") {
		t.Fatal("login refletiu entrada sem escape")
	}

	// Sem listagem de diretório nem acesso a arquivos arbitrários.
	for _, p := range []string{"/static/", "/static/index.html", "/static/login.html", "/static/../server.go", "/server.go", "/static/%2e%2e/server.go"} {
		if rec := get(t, h, p, c); rec.Code == 200 {
			t.Errorf("%s deveria falhar, veio 200", p)
		}
	}
}

func TestThumbAndInfo(t *testing.T) {
	_, h, c := newAuthed(t, newFake())
	rec := get(t, h, "/api/thumb?id=1&w=99999", c)
	if rec.Code != 200 || rec.Header().Get("Content-Type") != "image/png" ||
		!strings.Contains(rec.Header().Get("Cache-Control"), "max-age=60") {
		t.Fatalf("thumb: %d %v", rec.Code, rec.Header())
	}
	if rec := get(t, h, "/api/thumb?id=x", c); rec.Code != 404 {
		t.Errorf("thumb inexistente: %d", rec.Code)
	}
	if rec := get(t, h, "/api/thumb?id=1&w=abc", c); rec.Code != 400 {
		t.Errorf("largura inválida: %d", rec.Code)
	}
	var info map[string]any
	_ = json.Unmarshal(get(t, h, "/api/info", c).Body.Bytes(), &info)
	if info["printer"] != "Zebra GK420t" || info["pin"] != true {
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
	if err := s.Start(0, ""); err == nil {
		t.Fatal("sem PIN não pode ligar")
	}
	if s.Running() {
		t.Fatal("não deveria estar rodando")
	}
	if err := s.Start(0, testPIN); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Stop() })
	if !s.Running() || s.Port() == 0 || !s.HasPIN() {
		t.Fatal("deveria estar rodando, com PIN")
	}
	if err := s.Start(0, testPIN); err == nil {
		t.Fatal("Start duplo deveria falhar")
	}

	base := "http://" + net.JoinHostPort("127.0.0.1", strconv.Itoa(s.Port()))
	resp, err := http.Get(base + "/")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || !strings.Contains(string(body), `action="/login"`) {
		t.Fatalf("GET real: %d %s", resp.StatusCode, body)
	}
	resp, err = http.Get(base + "/api/info")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 401 {
		t.Fatalf("API sem sessão: %d", resp.StatusCode)
	}
	req, _ := http.NewRequest("GET", base+"/", nil)
	req.Host = "rebind.atacante.example"
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusMisdirectedRequest {
		t.Fatalf("Host de domínio numa conexão real: %d", resp.StatusCode)
	}
	for _, u := range s.URLs() {
		if !strings.HasPrefix(u, "http://") || strings.HasPrefix(u, "http://127.") {
			t.Errorf("URL inesperada: %s", u)
		}
	}

	// Porta ocupada.
	other := New(newFake())
	if err := other.Start(s.Port(), testPIN); err == nil {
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
	if err := s.Start(0, "123456"); err != nil {
		t.Fatal(err)
	}
	if err := s.Stop(); err != nil {
		t.Fatal(err)
	}
}
