package bridge

import (
	"context"
	"testing"
	"time"
)

// Recusado, o site aparece em Denied (para a tela) até o castigo acabar; a lista nunca é nil.
func TestApprovalsDeniedListAndForgive(t *testing.T) {
	s := &tela{}
	q, clock := novaFila(s)
	if d := q.Denied(); d == nil || len(d) != 0 {
		t.Fatalf("sem recusas a lista deveria ser vazia e não nil: %#v", d)
	}
	a := perguntar(q, "https://loja.exemplo")
	esperarFila(t, q, "https://loja.exemplo")
	q.Decide("https://loja.exemplo", false, nil)
	resposta(t, a)
	if d := q.Denied(); len(d) != 1 || d[0] != "https://loja.exemplo" {
		t.Fatalf("o site recusado deveria aparecer em Denied: %v", d)
	}
	if !q.Cooling("https://loja.exemplo") {
		t.Fatal("o site recusado deveria estar de castigo")
	}
	// tirar o castigo: pode perguntar de novo já, e a lista esvazia
	if !q.Forgive("https://loja.exemplo") {
		t.Fatal("Forgive deveria tirar o castigo de um site recusado")
	}
	if q.Forgive("https://loja.exemplo") || q.Cooling("https://loja.exemplo") || len(q.Denied()) != 0 {
		t.Fatal("depois de tirar o castigo, o site não deveria mais estar recusado")
	}
	b := perguntar(q, "https://loja.exemplo")
	esperarFila(t, q, "https://loja.exemplo")
	q.Decide("https://loja.exemplo", true, nil)
	if !resposta(t, b) {
		t.Fatal("sem castigo o site deveria poder perguntar de novo")
	}
	// castigo que passou do prazo não conta
	c := perguntar(q, "https://outro.exemplo")
	esperarFila(t, q, "https://outro.exemplo")
	q.Decide("https://outro.exemplo", false, nil)
	resposta(t, c)
	clock.andar(DenyCooldown + time.Second)
	if len(q.Denied()) != 0 || q.Forgive("https://outro.exemplo") {
		t.Fatal("castigo vencido não deveria aparecer nem ser tirado")
	}
}

// Quem desiste de esperar sai da fila, e a pergunta sai da tela quando ninguém mais espera.
func TestApprovalsAbandonedRequestLeavesTheScreen(t *testing.T) {
	s := &tela{}
	q, _ := novaFila(s)
	ctx, desistir := context.WithCancel(context.Background())
	got := make(chan bool, 1)
	go func() { got <- q.AskContext(ctx, "https://loja.exemplo") }()
	esperarFila(t, q, "https://loja.exemplo")
	desistir()
	if resposta(t, got) {
		t.Fatal("quem desistiu não pode receber permissão")
	}
	if q.Pending("https://loja.exemplo") {
		t.Fatal("o pedido desistido ainda está na fila")
	}
	if s.seq() != "https://loja.exemplo," {
		t.Fatalf("a pergunta deveria sair da tela: %q", s.seq())
	}
	if q.Cooling("https://loja.exemplo") {
		t.Fatal("desistir não é recusa: o site não pode ficar de castigo")
	}
}

// Com dois pedidos do mesmo site, a pergunta só some quando os dois desistirem.
func TestApprovalsStaysWhileAnotherRequestWaits(t *testing.T) {
	s := &tela{}
	q, _ := novaFila(s)
	ctx1, desistir1 := context.WithCancel(context.Background())
	ctx2, desistir2 := context.WithCancel(context.Background())
	a := make(chan bool, 1)
	b := make(chan bool, 1)
	go func() { a <- q.AskContext(ctx1, "https://loja.exemplo") }()
	esperarFila(t, q, "https://loja.exemplo")
	go func() { b <- q.AskContext(ctx2, "https://loja.exemplo") }()
	time.Sleep(20 * time.Millisecond)
	desistir1()
	resposta(t, a)
	if !q.Pending("https://loja.exemplo") {
		t.Fatal("a pergunta não pode sumir enquanto outro pedido ainda espera")
	}
	desistir2()
	resposta(t, b)
	if q.Pending("https://loja.exemplo") {
		t.Fatal("com todos os pedidos desistidos a pergunta deveria sair")
	}
}

// Quem continua esperando recebe a resposta normalmente mesmo com outro pedido desistido.
func TestApprovalsAnswerStillReachesWaiterAfterAbandon(t *testing.T) {
	s := &tela{}
	q, _ := novaFila(s)
	ctx1, desistir1 := context.WithCancel(context.Background())
	a := make(chan bool, 1)
	b := make(chan bool, 1)
	go func() { a <- q.AskContext(ctx1, "https://loja.exemplo") }()
	esperarFila(t, q, "https://loja.exemplo")
	go func() { b <- q.Ask("https://loja.exemplo") }()
	time.Sleep(20 * time.Millisecond)
	desistir1()
	resposta(t, a)
	q.Decide("https://loja.exemplo", true, nil)
	if !resposta(t, b) {
		t.Fatal("quem ficou esperando deveria receber a permissão")
	}
}
