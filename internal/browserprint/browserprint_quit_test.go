package browserprint

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Site que desistiu enquanto a pergunta esperava: nada é impresso (e a tela registra isso).
func TestAbandonedWriteDoesNotPrint(t *testing.T) {
	f := newFake()
	f.approve = true
	var evs []Event
	h := New(f, func(ev Event) { evs = append(evs, ev) }).Handler(HTTPSPort)
	ctx, desistir := context.WithCancel(context.Background())
	desistir()
	req := httptest.NewRequest("POST", "/write", strings.NewReader(`{"data":"^XA^FDx^FS^XZ"}`)).WithContext(ctx)
	req.Host = "localhost:9101"
	req.Header.Set("Origin", "https://outro.site")
	h.ServeHTTP(httptest.NewRecorder(), req)
	if len(f.printed) != 0 {
		t.Fatalf("pedido abandonado não pode imprimir: %v", f.printed)
	}
	if !f.allowed["https://outro.site"] {
		t.Fatal("a permissão dada depois deveria valer para o site")
	}
	found := false
	for _, ev := range evs {
		found = found || strings.Contains(ev.What, "desistiu")
	}
	if !found {
		t.Fatalf("o registro deveria dizer que o site desistiu: %v", evs)
	}
}

// Site recusado há pouco: a mensagem diz para pedir de novo no app; não é perguntado de novo.
func TestRefusedSiteGetsCoolingMessage(t *testing.T) {
	f := newFake()
	f.recusa = true
	h := New(f, nil).Handler(HTTPSPort)
	rec := do(t, h, "POST", "/write", "https://outro.site", "localhost:9101", `{"data":"^XA^XZ"}`)
	if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "Perguntar de novo") {
		t.Fatalf("recusa agora: %d %q", rec.Code, rec.Body.String())
	}
	rec = do(t, h, "POST", "/write", "https://outro.site", "localhost:9101", `{"data":"^XA^XZ"}`)
	if rec.Code != http.StatusForbidden || len(f.asked) != 1 || !strings.Contains(rec.Body.String(), "recusado há pouco") {
		t.Fatalf("castigo: %d %q perguntas %v", rec.Code, rec.Body.String(), f.asked)
	}
}

// Impressora pedida que não existe: o trabalho sai na do app, e o registro diz isso.
func TestMissingDevicePrintsOnAppPrinterAndSaysSo(t *testing.T) {
	f := newFake()
	var evs []Event
	h := New(f, func(ev Event) { evs = append(evs, ev) }).Handler(HTTPSPort)
	rec := do(t, h, "POST", "/write", site, "localhost:9101", `{"data":"^XA^FDx^FS^XZ","device":{"uid":"Sumiu_Zebra","name":"Sumiu_Zebra"}}`)
	if rec.Code != 200 || len(f.printed) != 1 || !strings.HasPrefix(f.printed[0], site+"||") {
		t.Fatalf("deveria imprimir na do app: %d %v", rec.Code, f.printed)
	}
	last := ""
	for _, ev := range evs {
		if strings.Contains(ev.What, "não existe") {
			last = ev.What
		}
	}
	if last != "A impressora Sumiu_Zebra não existe; saiu em Elgin_L42DT." {
		t.Fatalf("o registro deveria dizer onde saiu: %q (%v)", last, evs)
	}
}

// Desligando, nenhum pedido novo é atendido.
func TestClosingRefusesWrites(t *testing.T) {
	f := newFake()
	s := New(f, nil)
	h := s.Handler(HTTPSPort)
	s.closing.Store(true)
	rec := do(t, h, "POST", "/write", site, "localhost:9101", `{"data":"^XA^XZ"}`)
	if rec.Code != http.StatusServiceUnavailable || len(f.printed) != 0 {
		t.Fatalf("desligando deveria recusar: %d %v", rec.Code, f.printed)
	}
}
