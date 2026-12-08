package bridge

import (
	"strings"
	"sync"
	"testing"
	"time"
)

// tela finge a janela do app: guarda o que foi mostrado e quantas vezes ela veio para a frente.
type tela struct {
	mu     sync.Mutex
	shown  []string
	raised int
}

func (s *tela) show(o string) { s.mu.Lock(); s.shown = append(s.shown, o); s.mu.Unlock() }
func (s *tela) raise()        { s.mu.Lock(); s.raised++; s.mu.Unlock() }
func (s *tela) seq() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return strings.Join(s.shown, ",")
}
func (s *tela) raises() int { s.mu.Lock(); defer s.mu.Unlock(); return s.raised }

// relogio é um relógio de teste que só anda quando mandam.
type relogio struct {
	mu sync.Mutex
	t  time.Time
}

func (c *relogio) now() time.Time        { c.mu.Lock(); defer c.mu.Unlock(); return c.t }
func (c *relogio) andar(d time.Duration) { c.mu.Lock(); c.t = c.t.Add(d); c.mu.Unlock() }
func novaFila(s *tela) (*Approvals, *relogio) {
	c := &relogio{t: time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)}
	q := NewApprovals(s.show, s.raise)
	q.now = c.now
	return q, c
}

// perguntar pede em segundo plano e devolve onde a resposta chega.
func perguntar(q *Approvals, origin string) chan bool {
	ch := make(chan bool, 1)
	go func() { ch <- q.Ask(origin) }()
	return ch
}

func esperarFila(t *testing.T, q *Approvals, origins ...string) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		ok := true
		for _, o := range origins {
			ok = ok && q.Pending(o)
		}
		if ok {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("os pedidos %v não chegaram na fila", origins)
}

func resposta(t *testing.T, ch chan bool) bool {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(2 * time.Second):
		t.Fatal("o pedido ficou esperando para sempre")
		return false
	}
}

func semResposta(t *testing.T, ch chan bool) {
	t.Helper()
	select {
	case v := <-ch:
		t.Fatalf("o pedido não deveria ter resposta ainda (veio %v)", v)
	case <-time.After(20 * time.Millisecond):
	}
}

// Um pedido novo espera a vez: não fecha nem recusa o que está na tela.
func TestApprovalsQueueInsteadOfReplacing(t *testing.T) {
	s := &tela{}
	q, _ := novaFila(s)
	a := perguntar(q, "https://loja.exemplo")
	esperarFila(t, q, "https://loja.exemplo")
	b := perguntar(q, "https://outro.exemplo")
	esperarFila(t, q, "https://outro.exemplo")
	semResposta(t, a)
	if s.seq() != "https://loja.exemplo" {
		t.Fatalf("só o primeiro pedido deveria estar na tela: %q", s.seq())
	}
	if !q.Decide("https://loja.exemplo", true, nil) || !resposta(t, a) {
		t.Fatal("o primeiro site deveria ser liberado")
	}
	if s.seq() != "https://loja.exemplo,https://outro.exemplo" {
		t.Fatalf("o segundo pedido deveria aparecer depois do primeiro: %q", s.seq())
	}
	semResposta(t, b)
	if !q.Decide("https://outro.exemplo", false, nil) || resposta(t, b) {
		t.Fatal("o segundo site deveria ser recusado")
	}
	if s.seq() != "https://loja.exemplo,https://outro.exemplo," {
		t.Fatalf("com a fila vazia a tela deveria fechar o pedido: %q", s.seq())
	}
}

// Vários pedidos do mesmo site esperam uma pergunta só.
func TestApprovalsSameSiteAsksOnce(t *testing.T) {
	s := &tela{}
	q, _ := novaFila(s)
	var chs []chan bool
	for i := 0; i < 4; i++ {
		chs = append(chs, perguntar(q, "https://loja.exemplo"))
	}
	esperarFila(t, q, "https://loja.exemplo")
	time.Sleep(20 * time.Millisecond)
	q.Decide("https://loja.exemplo", true, nil)
	for _, ch := range chs {
		if !resposta(t, ch) {
			t.Fatal("todos os pedidos do site deveriam receber a mesma resposta")
		}
	}
	if s.seq() != "https://loja.exemplo," || s.raises() != 1 {
		t.Fatalf("deveria perguntar uma vez só: %q, janela %d vezes", s.seq(), s.raises())
	}
}

// Com a fila cheia, os sites seguintes são recusados sem aparecer na tela.
func TestApprovalsQueueIsCapped(t *testing.T) {
	s := &tela{}
	q, _ := novaFila(s)
	var origins []string
	for i := 0; i < MaxPendingApprovals; i++ {
		o := "https://site" + string(rune('a'+i)) + ".exemplo"
		origins = append(origins, o)
		perguntar(q, o)
	}
	esperarFila(t, q, origins...)
	if q.Ask("https://mais-um.exemplo") {
		t.Fatal("com a fila cheia o pedido deveria ser recusado")
	}
	if q.Pending("https://mais-um.exemplo") || strings.Contains(s.seq(), "mais-um") {
		t.Fatalf("o pedido além do limite não pode aparecer: %q", s.seq())
	}
	q.CancelAll()
}

// Recusado, o site espera um tempo antes de poder perguntar de novo (e não até reabrir o app).
func TestApprovalsDenyCooldown(t *testing.T) {
	s := &tela{}
	q, clock := novaFila(s)
	a := perguntar(q, "https://loja.exemplo")
	esperarFila(t, q, "https://loja.exemplo")
	q.Decide("https://loja.exemplo", false, nil)
	if resposta(t, a) {
		t.Fatal("deveria ser recusado")
	}
	clock.andar(DenyCooldown - time.Second)
	if q.Ask("https://loja.exemplo") || q.Pending("https://loja.exemplo") {
		t.Fatal("logo depois da recusa o site não pode perguntar de novo")
	}
	if s.seq() != "https://loja.exemplo," {
		t.Fatalf("a recusa recente não deveria abrir pergunta: %q", s.seq())
	}
	clock.andar(2 * time.Second)
	b := perguntar(q, "https://loja.exemplo")
	esperarFila(t, q, "https://loja.exemplo")
	q.Decide("https://loja.exemplo", true, nil)
	if !resposta(t, b) {
		t.Fatal("passado o tempo, o site deveria poder pedir de novo")
	}
}

// Resposta sem pedido aberto daquele site não faz nada (nem libera o site).
func TestApprovalsDecideNeedsPendingRequest(t *testing.T) {
	s := &tela{}
	q, _ := novaFila(s)
	saved := 0
	if q.Decide("https://intruso.exemplo", true, func() { saved++ }) || saved != 0 {
		t.Fatal("liberou um site que não pediu nada")
	}
	a := perguntar(q, "https://loja.exemplo")
	esperarFila(t, q, "https://loja.exemplo")
	if q.Decide("https://intruso.exemplo", true, func() { saved++ }) || saved != 0 {
		t.Fatal("a resposta para outro site não pode liberar ninguém")
	}
	if q.Decide("https://LOJA.exemplo", true, func() { saved++ }) || saved != 0 {
		t.Fatal("só vale a origem exata do pedido")
	}
	semResposta(t, a)
	if !q.Decide("https://loja.exemplo", true, func() { saved++ }) || saved != 1 || !resposta(t, a) {
		t.Fatal("a resposta ao pedido aberto deveria liberar o site")
	}
	if q.Decide("https://loja.exemplo", true, func() { saved++ }) || saved != 1 {
		t.Fatal("o pedido já respondido não vale de novo")
	}
}

// A janela vem para a frente no máximo uma vez a cada RaiseEvery.
func TestApprovalsRaiseIsThrottled(t *testing.T) {
	s := &tela{}
	q, clock := novaFila(s)
	for i := 0; i < 3; i++ {
		o := "https://site" + string(rune('a'+i)) + ".exemplo"
		ch := perguntar(q, o)
		esperarFila(t, q, o)
		q.Decide(o, false, nil)
		resposta(t, ch)
		clock.andar(time.Second)
	}
	if s.raises() != 1 {
		t.Fatalf("a janela veio para a frente %d vezes em 3 s", s.raises())
	}
	clock.andar(RaiseEvery)
	ch := perguntar(q, "https://loja.exemplo")
	esperarFila(t, q, "https://loja.exemplo")
	if s.raises() != 2 {
		t.Fatalf("passado o intervalo a janela deveria vir para a frente: %d", s.raises())
	}
	q.CancelAll()
	if resposta(t, ch) {
		t.Fatal("desligar a integração deveria recusar quem espera")
	}
}

// Ninguém respondeu: o site recebe recusa, o próximo aparece, e o site pode pedir de novo.
func TestApprovalsTimeout(t *testing.T) {
	s := &tela{}
	q, _ := novaFila(s)
	q.timeout = 30 * time.Millisecond
	a := perguntar(q, "https://loja.exemplo")
	esperarFila(t, q, "https://loja.exemplo")
	q.timeout = time.Hour
	b := perguntar(q, "https://outro.exemplo")
	if resposta(t, a) {
		t.Fatal("sem resposta deveria ser recusado")
	}
	esperarFila(t, q, "https://outro.exemplo")
	if s.seq() != "https://loja.exemplo,https://outro.exemplo" {
		t.Fatalf("o próximo pedido deveria aparecer: %q", s.seq())
	}
	c := perguntar(q, "https://loja.exemplo")
	esperarFila(t, q, "https://loja.exemplo")
	q.CancelAll()
	resposta(t, b)
	resposta(t, c)
}
