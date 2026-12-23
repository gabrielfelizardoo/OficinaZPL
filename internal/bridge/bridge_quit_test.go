package bridge

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// doCtx manda um pedido com um contexto próprio (para simular o site que desiste).
func doCtx(t *testing.T, h http.Handler, ctx context.Context, path, origin, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest("POST", path, strings.NewReader(body)).WithContext(ctx)
	req.Host = host
	req.Header.Set("Origin", origin)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// Copias e quantidade ausentes valem 1; 0 ou negativo mandados de propósito são recusados.
func TestQuantityZeroOrNegativeIsRefused(t *testing.T) {
	f := &fake{allowed: map[string]bool{"https://loja.exemplo": true}, approve: true}
	h := New(f).Handler(9180)
	for _, body := range []string{`{"zpl":"^XA^XZ","copies":0}`, `{"zpl":"^XA^XZ","copies":-3}`} {
		rec, out := do(t, h, "POST", "/v1/print", "https://loja.exemplo", host, body)
		if rec.Code != 400 || out["error"] != "quantidade_invalida" {
			t.Fatalf("%s deveria ser quantidade_invalida: %d %v", body, rec.Code, out)
		}
	}
	for _, body := range []string{`{"code":"PG-9P","quantity":0}`, `{"code":"PG-9P","quantity":-1}`} {
		rec, out := do(t, h, "POST", "/v1/print/library", "https://loja.exemplo", host, body)
		if rec.Code != 400 || out["error"] != "quantidade_invalida" {
			t.Fatalf("%s deveria ser quantidade_invalida: %d %v", body, rec.Code, out)
		}
	}
	if len(f.printed) != 0 {
		t.Fatalf("pedido inválido não pode imprimir: %v", f.printed)
	}
	rec, out := do(t, h, "POST", "/v1/print", "https://loja.exemplo", host, `{"zpl":"^XA^XZ"}`)
	if rec.Code != 200 || out["ok"] != true {
		t.Fatalf("copias ausente deveria imprimir 1: %d %v", rec.Code, out)
	}
	rec, out = do(t, h, "POST", "/v1/print/library", "https://loja.exemplo", host, `{"code":"PG-9P"}`)
	if rec.Code != 200 || out["ok"] != true {
		t.Fatalf("quantity ausente deveria imprimir 1: %d %v", rec.Code, out)
	}
	if len(f.printed) != 2 {
		t.Fatalf("esperava 2 impressões: %v", f.printed)
	}
}

// Site de castigo: não é perguntado de novo e recebe a frase que manda pedir de novo no app.
func TestCoolingSiteGetsTheRightMessage(t *testing.T) {
	f := &fake{allowed: map[string]bool{}, cooling: map[string]bool{"https://loja.exemplo": true}}
	h := New(f).Handler(9180)
	rec, out := do(t, h, "POST", "/v1/print", "https://loja.exemplo", host, `{"zpl":"^XA^XZ"}`)
	if rec.Code != 403 || out["error"] != "nao_autorizado" || out["message"] != MsgCooling || len(f.asked) != 0 {
		t.Fatalf("site de castigo: %d %v (perguntas %v)", rec.Code, out, f.asked)
	}
}

// Recusado agora, a mensagem diz isso; sem recusa (ninguém respondeu) diz outra coisa.
func TestRefusalMessagesSayWhatHappened(t *testing.T) {
	f := &fake{allowed: map[string]bool{}, recusa: true}
	h := New(f).Handler(9180)
	rec, out := do(t, h, "POST", "/v1/print", "https://loja.exemplo", host, `{"zpl":"^XA^XZ"}`)
	if rec.Code != 403 || out["message"] != MsgDenied {
		t.Fatalf("recusado agora: %d %v", rec.Code, out)
	}
	_, out = do(t, h, "POST", "/v1/print", "https://loja.exemplo", host, `{"zpl":"^XA^XZ"}`)
	if out["message"] != MsgCooling || len(f.asked) != 1 {
		t.Fatalf("na segunda vez o site está de castigo: %v (perguntas %v)", out, f.asked)
	}

	g := &fake{allowed: map[string]bool{}}
	rec, out = do(t, New(g).Handler(9180), "POST", "/v1/print", "https://outro.exemplo", host, `{"zpl":"^XA^XZ"}`)
	if rec.Code != 403 || out["message"] != MsgNoAnswer {
		t.Fatalf("sem resposta: %d %v", rec.Code, out)
	}
}

// Site que desistiu enquanto esperava: nada é impresso, e a permissão dada depois vale para ele.
func TestAbandonedRequestDoesNotPrint(t *testing.T) {
	f := &fake{allowed: map[string]bool{}, approve: true}
	h := New(f).Handler(9180)
	ctx, desistir := context.WithCancel(context.Background())
	desistir()
	rec := doCtx(t, h, ctx, "/v1/print", "https://loja.exemplo", `{"zpl":"^XA^FDx^FS^XZ"}`)
	if len(f.printed) != 0 {
		t.Fatalf("pedido abandonado não pode imprimir: %v", f.printed)
	}
	if rec.Body.Len() != 0 {
		t.Fatalf("pedido abandonado não deveria receber resposta: %q", rec.Body.String())
	}
	if !f.allowed["https://loja.exemplo"] {
		t.Fatal("a permissão dada depois deveria valer para o site")
	}
	rec, out := do(t, h, "POST", "/v1/print", "https://loja.exemplo", host, `{"zpl":"^XA^FDx^FS^XZ"}`)
	if rec.Code != 200 || out["ok"] != true || len(f.printed) != 1 {
		t.Fatalf("o site liberado deveria imprimir no pedido seguinte: %d %v", rec.Code, out)
	}
}

// Desligando, nenhum pedido novo é atendido (nem pergunta).
func TestClosingRefusesRequests(t *testing.T) {
	f := &fake{allowed: map[string]bool{"https://loja.exemplo": true}, approve: true}
	s := New(f)
	h := s.Handler(9180)
	s.closing.Store(true)
	rec, out := do(t, h, "POST", "/v1/print", "https://loja.exemplo", host, `{"zpl":"^XA^XZ"}`)
	if rec.Code != 503 || out["error"] != "integracao_desligada" || len(f.printed) != 0 {
		t.Fatalf("desligando deveria recusar: %d %v %v", rec.Code, out, f.printed)
	}
}

// KeepBody devolve o corpo ao handler, e um erro de leitura (corpo grande demais) volta igual.
func TestKeepBodyKeepsTheBodyAndItsError(t *testing.T) {
	r := httptest.NewRequest("POST", "/v1/print", strings.NewReader("abc"))
	KeepBody(r)
	got, err := io.ReadAll(r.Body)
	if err != nil || string(got) != "abc" {
		t.Fatalf("o corpo deveria voltar inteiro: %q %v", got, err)
	}

	r = httptest.NewRequest("POST", "/v1/print", strings.NewReader(strings.Repeat("x", 50)))
	r.Body = http.MaxBytesReader(httptest.NewRecorder(), r.Body, 10)
	KeepBody(r)
	if _, err := io.ReadAll(r.Body); err == nil {
		t.Fatal("o erro de corpo grande demais deveria continuar")
	}
}
