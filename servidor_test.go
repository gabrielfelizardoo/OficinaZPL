package main

// Testes do servidor na rede ligado ao App de verdade. A "impressora" é um socket
// do próprio teste em 127.0.0.1 que só guarda os bytes recebidos: nada é impresso.

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gabrielfelizardoo/oficinazpl/internal/designer"
	"github.com/gabrielfelizardoo/oficinazpl/internal/server"
	"github.com/gabrielfelizardoo/oficinazpl/internal/store"
	"github.com/gabrielfelizardoo/oficinazpl/internal/zpl"
)

type loopPrinter struct {
	ln    net.Listener
	delay atomic.Int64 // demora para "imprimir" cada trabalho
	mu    sync.Mutex
	jobs  [][]byte
}

func newLoopPrinter(t *testing.T) *loopPrinter {
	t.Helper()
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	p := &loopPrinter{ln: ln}
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				time.Sleep(time.Duration(p.delay.Load()))
				b, _ := io.ReadAll(c)
				p.mu.Lock()
				p.jobs = append(p.jobs, b)
				p.mu.Unlock()
			}(c)
		}
	}()
	t.Cleanup(func() { ln.Close() })
	return p
}

func (p *loopPrinter) all() [][]byte {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([][]byte(nil), p.jobs...)
}

// newServerApp cria um App com dados numa pasta temporária e a impressora de teste escolhida.
func newServerApp(t *testing.T) (*App, *loopPrinter) {
	t.Helper()
	t.Setenv("OFICINAZPL_DADOS", t.TempDir())
	a := NewApp()
	p := newLoopPrinter(t)
	a.mu.Lock()
	a.settings.NetPrinters = []store.NetPrinter{{Name: "teste", Host: "127.0.0.1", Port: p.ln.Addr().(*net.TCPAddr).Port}}
	a.settings.Printer = "rede:teste"
	a.mu.Unlock()
	return a, p
}

func addSerialLabel(t *testing.T, a *App) string {
	t.Helper()
	d := designer.Design{WidthMM: 50, HeightMM: 30, Elements: []designer.Element{
		{ID: "t", Type: "texto", X: 2, Y: 2, FontMM: 3, Text: "Serie {{seq}}"},
	}}
	it, err := a.lib.AddDesign("Numero de serie", []string{"serie"}, d)
	if err != nil {
		t.Fatal(err)
	}
	return it.ID
}

// phone abre a página pelo IP, entra com o PIN e devolve uma função que manda pedidos.
func phone(t *testing.T, a *App) (*server.Server, func(path string, body any) *httptest.ResponseRecorder) {
	t.Helper()
	pin, err := a.ensureServerPIN()
	if err != nil {
		t.Fatal(err)
	}
	s := server.New(serverBackend{a})
	if err := s.SetPIN(pin); err != nil {
		t.Fatal(err)
	}
	h := s.Handler()
	const host = "192.168.0.10:8787"
	form := url.Values{"pin": {pin}}
	req := httptest.NewRequest("POST", "http://"+host+"/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Origin", "http://"+host)
	req.RemoteAddr = "192.168.0.50:4000"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	cookies := rec.Result().Cookies()
	if rec.Code != http.StatusSeeOther || len(cookies) == 0 {
		t.Fatalf("login: %d %s", rec.Code, rec.Body)
	}
	return s, func(path string, body any) *httptest.ResponseRecorder {
		b, _ := json.Marshal(body)
		req := httptest.NewRequest("POST", "http://"+host+path, bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", "http://"+host)
		req.RemoteAddr = "192.168.0.50:4001"
		req.AddCookie(cookies[0])
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
}

var serialRe = regexp.MustCompile(`Serie (\d+)`)

func serials(jobs [][]byte) []int {
	var out []int
	for _, j := range jobs {
		for _, m := range serialRe.FindAllSubmatch(j, -1) {
			n, _ := strconv.Atoi(string(m[1]))
			out = append(out, n)
		}
	}
	sort.Ints(out)
	return out
}

// Dois celulares imprimindo a mesma etiqueta com {{seq}} ao mesmo tempo não podem
// repetir números.
func TestPhonesDoNotRepeatSeq(t *testing.T) {
	a, p := newServerApp(t)
	p.delay.Store(int64(200 * time.Millisecond)) // impressora "lenta": os pedidos se sobrepõem
	id := addSerialLabel(t, a)
	_, send := phone(t, a)

	var wg sync.WaitGroup
	msgs := make(chan string, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			// seqStart 0: a página não mexeu no número sugerido (último + 1).
			rec := send("/api/print", server.PrintRequest{ID: id, Quantity: 2})
			if rec.Code != 200 {
				t.Errorf("print: %d %s", rec.Code, rec.Body)
			}
			msgs <- rec.Body.String()
		}()
	}
	wg.Wait()
	close(msgs)
	for m := range msgs {
		if !strings.Contains(m, "Numeração:") {
			t.Errorf("a resposta deveria dizer os números usados: %s", m)
		}
	}
	got := serials(waitJobs(p, 2))
	if want := []int{1, 2, 3, 4}; !equalInts(got, want) {
		t.Fatalf("números impressos %v, esperava %v", got, want)
	}
	if it, _ := a.lib.Get(id); it.LastSeq != 4 {
		t.Fatalf("LastSeq = %d", it.LastSeq)
	}

	// Número escolhido à mão (reimpressão) continua valendo.
	if rec := send("/api/print", server.PrintRequest{ID: id, Quantity: 1, SeqStart: 2}); rec.Code != 200 {
		t.Fatalf("reimpressão: %d %s", rec.Code, rec.Body)
	}
	if got := serials(waitJobs(p, 3)); !equalInts(got, []int{1, 2, 2, 3, 4}) {
		t.Fatalf("reimpressão do 2: %v", got)
	}
}

// A numeração não estoura: perto do limite o pedido é recusado sem imprimir, e um
// LastSeq estragado (negativo) recomeça do 1.
func TestPhoneSeqLimit(t *testing.T) {
	a, p := newServerApp(t)
	id := addSerialLabel(t, a)
	_, send := phone(t, a)

	a.lib.SetLastSeq(id, server.MaxSeq-1)
	rec := send("/api/print", server.PrintRequest{ID: id, Quantity: 2})
	if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "numeração") {
		t.Fatalf("passando do limite: %d %s", rec.Code, rec.Body)
	}
	if rec := send("/api/print", server.PrintRequest{ID: id, Quantity: 1}); rec.Code != 200 {
		t.Fatalf("o último número cabe: %d %s", rec.Code, rec.Body)
	}
	_ = a.lib.ResetSeq(id, 0) // recomeçar: a próxima é 1
	if rec := send("/api/print", server.PrintRequest{ID: id, Quantity: 1}); rec.Code != 200 {
		t.Fatalf("numeração recomeçada: %d %s", rec.Code, rec.Body)
	}
	if got := serials(waitJobs(p, 2)); !equalInts(got, []int{1, server.MaxSeq}) {
		t.Fatalf("números impressos: %v", got)
	}
}

// O envio de arquivo conta o ^PQ no limite de etiquetas e não imprime nada se passar.
func TestPrintRawCountsPQ(t *testing.T) {
	a, p := newServerApp(t)
	b := serverBackend{a}
	_, n, err := b.PrintRaw("x.zpl", []byte("^XA^FO10,10^FDa^FS^PQ5000^XZ"), 2000)
	var lim *server.LabelLimitError
	if !errors.As(err, &lim) || lim.Labels != 5000 || n != 0 {
		t.Fatalf("^PQ5000 com limite 2000: n=%d err=%v", n, err)
	}
	if _, _, err := b.PrintRaw("x.zpl", []byte("^XA^FDa^FS^PQ99999999999999999999^XZ"), 9999); !errors.As(err, &lim) {
		t.Fatalf("^PQ gigante: %v", err)
	}
	time.Sleep(50 * time.Millisecond)
	if len(p.all()) != 0 {
		t.Fatal("arquivo acima do limite chegou à impressora")
	}
	msg, n, err := b.PrintRaw("y.zpl", []byte("^XA^FDa^FS^XZ\n^xa^fdb^fs^pq 3,0,0,N^xz"), 2000)
	if err != nil || n != 4 || !strings.Contains(msg, "4 etiquetas") {
		t.Fatalf("1 + ^PQ3: n=%d msg=%q err=%v", n, msg, err)
	}
	if len(waitJobs(p, 1)) != 1 {
		t.Fatal("não chegou à impressora")
	}
	if got := rawLabelCount([]zpl.JobItem{{Raw: "^XA^XZ"}, {Raw: "^XA^PQ0^XZ"}, {Raw: "^XA^PQ2^FDx^FS^PQ7^XZ"}}); got != 9 {
		t.Fatalf("contagem: %d", got)
	}
}

// O servidor nunca liga sem PIN: preferências sem PIN ou com PIN curto ganham um
// PIN novo de 6 dígitos, gravado.
func TestServerPINIsCreatedByTheApp(t *testing.T) {
	a, _ := newServerApp(t)
	for _, old := range []string{"", "1234", "12345", "12a456"} {
		a.mu.Lock()
		a.settings.ServerPIN = old
		a.mu.Unlock()
		if st := a.GetServerStatus(); st.PIN != "" || st.HasPIN {
			t.Fatalf("PIN %q não serve e não deveria aparecer: %+v", old, st)
		}
		pin, err := a.ensureServerPIN()
		if err != nil || len(pin) != 6 || !server.ValidPIN(pin) {
			t.Fatalf("PIN antigo %q virou %q (%v)", old, pin, err)
		}
		if saved := a.store.LoadSettings().ServerPIN; saved != pin {
			t.Fatalf("PIN novo não foi gravado: %q", saved)
		}
		if st := a.GetServerStatus(); st.PIN != pin || !st.HasPIN {
			t.Fatalf("status: %+v", st)
		}
	}
	for _, good := range []string{"123456", "12345678"} {
		a.mu.Lock()
		a.settings.ServerPIN = good
		a.mu.Unlock()
		if pin, _ := a.ensureServerPIN(); pin != good {
			t.Fatalf("PIN válido %q foi trocado por %q", good, pin)
		}
	}

	before := a.GetServerStatus().PIN
	if r := a.NewServerPIN(); !r.OK {
		t.Fatal(r.Message)
	}
	after := a.GetServerStatus().PIN
	if after == before || !server.ValidPIN(after) || a.store.LoadSettings().ServerPIN != after {
		t.Fatalf("PIN novo: antes %q, depois %q", before, after)
	}

	// Ligar pela tela cria o PIN antes de tentar abrir a porta (aqui ocupada, para o
	// teste não servir nada na rede).
	busy, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer busy.Close()
	a.mu.Lock()
	a.settings.ServerPIN = ""
	a.mu.Unlock()
	r := a.SetServer(true, busy.Addr().(*net.TCPAddr).Port)
	defer a.stopServer()
	st := a.GetServerStatus()
	if !server.ValidPIN(a.store.LoadSettings().ServerPIN) || !st.HasPIN {
		t.Fatalf("SetServer sem PIN criado: %+v (%s)", st, r.Message)
	}
	if st.Running && !st.HasPIN {
		t.Fatal("servidor rodando sem PIN")
	}
	if r := a.SetServer(false, 0); !r.OK || a.GetServerStatus().Running {
		t.Fatalf("desligar: %+v", r)
	}
}

func waitJobs(p *loopPrinter, n int) [][]byte {
	for i := 0; i < 200; i++ {
		if j := p.all(); len(j) >= n {
			return j
		}
		time.Sleep(20 * time.Millisecond)
	}
	return p.all()
}

func equalInts(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// Arquivo enviado pela rede não muda a configuração da impressora.
func TestServerUploadDropsPrinterConfig(t *testing.T) {
	a, p := newServerApp(t)
	b := serverBackend{a}
	msg, n, err := b.PrintRaw("x.zpl", []byte("^XA^JUS^NS1,10.0.0.9^FO10,10^FDok^FS^XZ\r\n! U1 do \"device.reset\" \"\"\r\n~JR"), 2000)
	if err != nil || n != 1 || !strings.Contains(msg, "^JU") {
		t.Fatalf("PrintRaw: %q %d %v", msg, n, err)
	}
	jobs := waitJobs(p, 1)
	if len(jobs) != 1 {
		t.Fatalf("esperava 1 trabalho, veio %d", len(jobs))
	}
	got := strings.ToUpper(string(jobs[0]))
	for _, bad := range []string{"^JU", "^NS", "~JR", "! U1", "DEVICE.RESET"} {
		if strings.Contains(got, bad) {
			t.Fatalf("%s chegou na impressora: %q", bad, jobs[0])
		}
	}
	if !strings.Contains(got, "^FDOK^FS") {
		t.Fatalf("a etiqueta deveria sair: %q", jobs[0])
	}
}

// Celular, computador e site imprimindo a mesma etiqueta numerada ao mesmo tempo: cada
// número sai uma vez só.
func TestSeqNotRepeatedAcrossChannels(t *testing.T) {
	a, p := newServerApp(t)
	id := addSerialLabel(t, a)
	b := serverBackend{a}
	const rounds = 6
	var wg sync.WaitGroup
	for i := 0; i < rounds; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			if _, err := b.Print(server.PrintRequest{ID: id, Quantity: 2, SeqAuto: true}); err != nil {
				t.Error(err)
			}
		}()
		go func() {
			defer wg.Done()
			if r := a.StationPrint(QueueItem{ID: id, Quantity: 2}); !r.OK {
				t.Error(r.Message)
			}
		}()
	}
	wg.Wait()
	jobs := waitJobs(p, 2*rounds)
	seen := map[string]bool{}
	for _, j := range jobs {
		for _, part := range strings.Split(string(j), "Serie ")[1:] {
			n := part[:3]
			if seen[n] {
				t.Fatalf("número %s saiu duas vezes", n)
			}
			seen[n] = true
		}
	}
	if len(seen) != 4*rounds {
		t.Fatalf("esperava %d números, saíram %d", 4*rounds, len(seen))
	}
	if it, _ := a.lib.Get(id); it.LastSeq != 4*rounds {
		t.Fatalf("último número gravado %d, esperava %d", it.LastSeq, 4*rounds)
	}
}

// 0 digitado no celular é o número 0, não "continuar de onde parou".
func TestPhoneSeqZeroTyped(t *testing.T) {
	a, p := newServerApp(t)
	id := addSerialLabel(t, a)
	_, send := phone(t, a)
	a.lib.SetLastSeq(id, 120)
	rec := send("/api/print", map[string]any{"id": id, "quantity": 2, "seqStart": 0, "seqSet": true, "seqDigits": 3})
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "0 a 1") {
		t.Fatalf("resposta: %d %s", rec.Code, rec.Body)
	}
	if rec := send("/api/print", map[string]any{"id": id, "quantity": 1, "seqStart": nil}); rec.Code != 200 {
		t.Fatalf("continuar: %d %s", rec.Code, rec.Body)
	}
	if got := serials(waitJobs(p, 2)); !equalInts(got, []int{0, 1, 121}) {
		t.Fatalf("números impressos: %v", got)
	}
}
