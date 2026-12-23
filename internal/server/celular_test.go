package server

import (
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
	"unicode/utf16"
)

// ---- B25: número inicial 0 e "continuar" ----

// O número inicial é automático quando a página não manda número (ou manda null,
// ou 0 de uma página antiga em cache). Só vale o 0 digitado com seqSet true.
func TestSeqAutoFromJSON(t *testing.T) {
	cases := []struct {
		body  string
		auto  bool
		start int
	}{
		{`{"id":"2","quantity":1}`, true, 0},
		{`{"id":"2","quantity":1,"seqStart":null}`, true, 0},
		{`{"id":"2","quantity":1,"seqStart":0}`, true, 0}, // página antiga em cache
		{`{"id":"2","quantity":1,"seqStart":0,"seqSet":true}`, false, 0},
		{`{"id":"2","quantity":1,"seqStart":57,"seqSet":true}`, false, 57},
		{`{"id":"2","quantity":1,"seqStart":57}`, false, 57},
	}
	for _, c := range cases {
		var req PrintRequest
		if err := json.Unmarshal([]byte(c.body), &req); err != nil {
			t.Fatalf("%s: %v", c.body, err)
		}
		if req.SeqAuto != c.auto || req.SeqStart != c.start {
			t.Errorf("%s: SeqAuto=%v SeqStart=%d, esperava %v %d", c.body, req.SeqAuto, req.SeqStart, c.auto, c.start)
		}
	}

	// Pelo servidor: o Backend recebe o 0 digitado como pedido de começar do zero.
	fb := newFake()
	_, h, c := newAuthed(t, fb)
	req := newReq("POST", "/api/print", strings.NewReader(`{"id":"2","quantity":2,"seqStart":0,"seqSet":true}`))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(c)
	if rec := do(t, h, req); rec.Code != 200 {
		t.Fatalf("0 digitado: %d %s", rec.Code, rec.Body)
	}
	if len(fb.printed) != 1 || fb.printed[0].SeqAuto || fb.printed[0].SeqStart != 0 {
		t.Fatalf("backend recebeu %+v", fb.printed)
	}
}

// ---- B26: trocar o PIN destrava o aparelho ----

func TestPINChangeClearsLockout(t *testing.T) {
	s := New(newFake())
	_ = s.SetPIN("111222")
	clock := time.Date(2026, 1, 1, 8, 0, 0, 0, time.UTC)
	s.now = func() time.Time { return clock }
	h := s.Handler()

	// Este aparelho errou 5 vezes e está bloqueado.
	for i := 0; i < maxFailures; i++ {
		login(t, h, "10.0.0.50", "000000")
	}
	if rec := login(t, h, "10.0.0.50", "111222"); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("antes da troca deveria estar bloqueado: %d", rec.Code)
	}
	// A rede toda também errou o bastante para pausar a entrada.
	for i := 0; i < globalMaxFailures-maxFailures; i++ {
		login(t, h, fmt.Sprintf("10.0.2.%d", i+1), "000000")
	}
	if rec := login(t, h, "10.0.3.1", "111222"); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("a rede deveria estar pausada: %d", rec.Code)
	}

	if err := s.SetPIN("333444"); err != nil {
		t.Fatal(err)
	}
	if rec := login(t, h, "10.0.0.50", "333444"); rec.Code != http.StatusSeeOther {
		t.Fatalf("com o PIN novo, o aparelho deveria entrar: %d %s", rec.Code, rec.Body)
	}
	if rec := login(t, h, "10.0.3.2", "333444"); rec.Code != http.StatusSeeOther {
		t.Fatalf("com o PIN novo, a rede deveria estar liberada: %d %s", rec.Code, rec.Body)
	}
}

// ---- B27: impressão longa não derruba a resposta ----

type slowPrintBackend struct {
	*fakeBackend
	delay time.Duration
}

func (b slowPrintBackend) Print(req PrintRequest) (string, error) {
	time.Sleep(b.delay)
	return b.fakeBackend.Print(req)
}

// Com um prazo de escrita curto (no lugar dos 2 min de produção), a impressão que
// demora ainda devolve a resposta: o prazo é tirado enquanto imprime.
func TestPrintLongerThanWriteTimeout(t *testing.T) {
	s := New(slowPrintBackend{newFake(), 600 * time.Millisecond})
	_ = s.SetPIN(testPIN)
	ts := httptest.NewUnstartedServer(s.Handler())
	ts.Config.WriteTimeout = 200 * time.Millisecond
	ts.Start()
	defer ts.Close()
	client := &http.Client{
		Transport:     &http.Transport{DisableKeepAlives: true},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}

	form := url.Values{"pin": {testPIN}}
	lreq, _ := http.NewRequest("POST", ts.URL+"/login", strings.NewReader(form.Encode()))
	lreq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	lreq.Header.Set("Origin", ts.URL)
	lresp, err := client.Do(lreq)
	if err != nil {
		t.Fatal(err)
	}
	lresp.Body.Close()
	var cookie *http.Cookie
	for _, c := range lresp.Cookies() {
		if c.Name == sessionCookie {
			cookie = c
		}
	}
	if cookie == nil {
		t.Fatalf("login sem cookie: %d", lresp.StatusCode)
	}

	preq, _ := http.NewRequest("POST", ts.URL+"/api/print", strings.NewReader(`{"id":"1","quantity":1}`))
	preq.Header.Set("Content-Type", "application/json")
	preq.Header.Set("Origin", ts.URL)
	preq.AddCookie(cookie)
	presp, err := client.Do(preq)
	if err != nil {
		t.Fatalf("a impressão saiu, mas a resposta não chegou: %v", err)
	}
	defer presp.Body.Close()
	var r result
	_ = json.NewDecoder(presp.Body).Decode(&r)
	if presp.StatusCode != 200 || !r.OK {
		t.Fatalf("impressão longa: %d %+v", presp.StatusCode, r)
	}
}

// ---- M33: envio lento não segura a vez de imprimir ----

// stalledUpload começa um envio e para no meio (como uma rede lenta). started
// fecha quando o servidor já leu o começo; finish manda o resto e fecha o envio.
func stalledUpload(t *testing.T, h http.Handler, c *http.Cookie) (result chan *httptest.ResponseRecorder, started chan struct{}, finish func()) {
	t.Helper()
	pr, pw := io.Pipe()
	mw := multipart.NewWriter(pw)
	req := newReq("POST", "/api/upload", pr)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.AddCookie(c)
	result = make(chan *httptest.ResponseRecorder, 1)
	started = make(chan struct{})
	release := make(chan struct{})
	go func() { result <- do(t, h, req) }()
	go func() {
		fw, _ := mw.CreateFormFile("file", "lento.zpl")
		_, _ = fw.Write([]byte("^XA^FDinicio"))
		close(started)
		<-release
		_, _ = fw.Write([]byte("^FS^XZ"))
		_ = mw.Close()
		_ = pw.Close()
	}()
	// Espera o servidor começar a ler (ou falha, para o teste não travar).
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("o servidor não começou a ler o envio")
	}
	return result, started, func() { close(release) }
}

func TestStalledUploadDoesNotBlockPrint(t *testing.T) {
	s, h, c := newAuthed(t, newFake())
	s.printWait = 50 * time.Millisecond

	done, _, finish := stalledUpload(t, h, c) // já esperou o servidor começar a ler

	// Outro aparelho imprime enquanto o envio está parado no meio.
	if rec := postJSON(t, h, "/api/print", PrintRequest{ID: "1", Quantity: 1}, c); rec.Code != 200 {
		t.Fatalf("impressão com um envio parado: %d %s", rec.Code, rec.Body)
	}
	finish()
	if rec := <-done; rec.Code != 200 {
		t.Fatalf("o envio, depois de chegar ao fim: %d %s", rec.Code, rec.Body)
	}
}

// Até 3 envios são lidos ao mesmo tempo; o quarto recebe "ocupada" sem ser lido.
func TestUploadReadSlots(t *testing.T) {
	fb := newFake()
	s, h, c := newAuthed(t, fb)
	s.printWait = 50 * time.Millisecond

	var dones []chan *httptest.ResponseRecorder
	var finishes []func()
	for i := 0; i < maxUploads; i++ {
		d, started, finish := stalledUpload(t, h, c)
		<-started
		dones = append(dones, d)
		finishes = append(finishes, finish)
	}
	rec := do(t, h, uploadReq(t, "quarto.zpl", []byte("^XA^XZ"), c))
	if rec.Code != http.StatusServiceUnavailable || !strings.Contains(decodeResult(t, rec).Message, "ocupada") {
		t.Fatalf("quarto envio: esperava 503, veio %d %s", rec.Code, rec.Body)
	}
	for i, finish := range finishes {
		finish()
		if rec := <-dones[i]; rec.Code != 200 {
			t.Fatalf("envio %d: %d %s", i, rec.Code, rec.Body)
		}
	}
}

// ---- UTF-16: .txt salvo pelo Bloco de Notas ----

func utf16File(s string, bigEndian bool) []byte {
	out := []byte{0xFF, 0xFE}
	if bigEndian {
		out = []byte{0xFE, 0xFF}
	}
	for _, u := range utf16.Encode([]rune(s)) {
		if bigEndian {
			out = append(out, byte(u>>8), byte(u))
		} else {
			out = append(out, byte(u), byte(u>>8))
		}
	}
	return out
}

func TestUploadUTF16(t *testing.T) {
	fb := newFake()
	_, h, c := newAuthed(t, fb)
	zpl := "^XA^FDAção^FS^XZ"
	for name, data := range map[string][]byte{
		"le.txt": utf16File(zpl, false),
		"be.txt": utf16File(zpl, true),
	} {
		if rec := do(t, h, uploadReq(t, name, data, c)); rec.Code != 200 {
			t.Fatalf("%s (UTF-16 com BOM) deveria passar: %d %s", name, rec.Code, rec.Body)
		}
		if got := fb.raw[name]; string(got) != zpl {
			t.Errorf("%s: a impressora recebeu %q, esperava o texto em UTF-8 %q", name, got, zpl)
		}
	}
	// UTF-16 sem ^XA continua recusado, com a mesma mensagem.
	rec := do(t, h, uploadReq(t, "sem.txt", utf16File("nada aqui", false), c))
	if rec.Code != 400 || !strings.Contains(rec.Body.String(), "falta ^XA") {
		t.Fatalf("UTF-16 sem etiqueta: %d %s", rec.Code, rec.Body)
	}
}

// ---- A17, M29, M30, B28: página do celular ----

func TestStaticAssetsAndPage(t *testing.T) {
	_, h, c := newAuthed(t, newFake())

	js := get(t, h, "/static/i18n.js", c)
	if js.Code != 200 || !strings.HasPrefix(js.Header().Get("Content-Type"), "text/javascript") {
		t.Fatalf("i18n.js não é servido: %d %s", js.Code, js.Header().Get("Content-Type"))
	}
	index := get(t, h, "/", c).Body.String()
	iI, iA := strings.Index(index, "/static/i18n.js"), strings.Index(index, "/static/app.js")
	if iI < 0 || iA < 0 || iI > iA {
		t.Fatal("i18n.js precisa vir antes de app.js na página")
	}
	login := get(t, h, "/").Body.String() // sem sessão: a tela de PIN
	for name, page := range map[string]string{"index": index, "login": login} {
		for _, m := range regexp.MustCompile(`<script([^>]*)>`).FindAllStringSubmatch(page, -1) {
			if !strings.Contains(m[1], "src=") {
				t.Errorf("%s: script inline (a CSP bloqueia): %s", name, m[0])
			}
		}
	}
	if !strings.Contains(login, "/static/i18n.js") {
		t.Error("a tela de PIN também precisa dos textos traduzidos")
	}

	// A17: a quantidade é texto com teclado numérico, nunca type=number (no iPhone o
	// número não fica selecionado ao tocar).
	qty := regexp.MustCompile(`<input[^>]*id="qty"[^>]*>`).FindString(index)
	if !strings.Contains(qty, `type="text"`) || !strings.Contains(qty, `inputmode="numeric"`) || strings.Contains(qty, `type="number"`) {
		t.Errorf("campo de quantidade: %s", qty)
	}

	// M29: o atributo hidden precisa ganhar do display de cada elemento.
	css := get(t, h, "/static/style.css", c).Body.String()
	if !strings.Contains(css, "[hidden] { display: none !important; }") {
		t.Error("style.css sem a regra geral do [hidden]")
	}
}

// Os dicionários têm as mesmas chaves em português, inglês e espanhol, e o idioma
// segue o navegador. Precisa do node; sem ele o teste é pulado.
func TestI18nDictionaries(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node não instalado")
	}
	dir := t.TempDir()
	js := filepath.Join(dir, "i18n.js")
	src, _ := staticFS.ReadFile("static/i18n.js")
	if err := os.WriteFile(js, src, 0o600); err != nil {
		t.Fatal(err)
	}
	runner := filepath.Join(dir, "run.js")
	const script = `
const fs = require("fs"), vm = require("vm");
const src = fs.readFileSync(process.argv[2], "utf8");
const out = {};
for (const langs of [["pt-BR", "en"], ["en-US"], ["es-ES"], ["fr-FR", "de"]]) {
  const sb = { window: { navigator: { languages: langs } } };
  vm.runInNewContext(src, sb);
  const o = sb.window.OZI18n;
  out[langs.join(",")] = { lang: o.lang(), texts: o.texts, print: o.t("sheet.print"), server: o.serverText("Escolha uma etiqueta.") };
}
console.log(JSON.stringify(out));`
	if err := os.WriteFile(runner, []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	outB, err := exec.Command(node, runner, js).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, outB)
	}
	var out map[string]struct {
		Lang  string                       `json:"lang"`
		Texts map[string]map[string]string `json:"texts"`
		Print string                       `json:"print"`
		Srv   string                       `json:"server"`
	}
	if err := json.Unmarshal(outB, &out); err != nil {
		t.Fatalf("saída do node: %v\n%s", err, outB)
	}
	want := map[string]string{"pt-BR,en": "pt", "en-US": "en", "es-ES": "es", "fr-FR,de": "pt"}
	for k, lang := range want {
		if out[k].Lang != lang {
			t.Errorf("navegador %s: idioma %q, esperava %q", k, out[k].Lang, lang)
		}
	}
	pt := out["pt-BR,en"].Texts
	if len(pt) != 3 {
		t.Fatalf("dicionários: %d idiomas", len(pt))
	}
	for _, lang := range []string{"pt", "en", "es"} {
		for key := range out["pt-BR,en"].Texts["pt"] {
			if _, ok := out["pt-BR,en"].Texts[lang][key]; !ok {
				t.Errorf("chave %q falta em %s", key, lang)
			}
		}
	}
	if out["es-ES"].Print != "Imprimir" || out["en-US"].Print != "Print" {
		t.Errorf("tradução: es=%q en=%q", out["es-ES"].Print, out["en-US"].Print)
	}
	if out["en-US"].Srv != "Choose a label." || out["pt-BR,en"].Srv != "Escolha uma etiqueta." {
		t.Errorf("mensagem do servidor: en=%q pt=%q", out["en-US"].Srv, out["pt-BR,en"].Srv)
	}
	// Sintaxe dos dois arquivos JS.
	for _, name := range []string{"app.js", "i18n.js"} {
		b, _ := staticFS.ReadFile("static/" + name)
		p := filepath.Join(dir, name)
		_ = os.WriteFile(p, b, 0o600)
		if out, err := exec.Command(node, "--check", p).CombinedOutput(); err != nil {
			t.Errorf("node --check %s: %v\n%s", name, err, out)
		}
	}
}
