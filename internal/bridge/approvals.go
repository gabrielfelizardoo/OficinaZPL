package bridge

import (
	"context"
	"sort"
	"sync"
	"time"
)

// Limites dos pedidos de autorização de sites (valem para a ponte e para o Browser Print).
const (
	// ApproveTimeout é quanto um site espera a pessoa responder antes de receber recusa.
	ApproveTimeout = 2 * time.Minute
	// MaxPendingApprovals é quantos sites diferentes podem esperar resposta ao mesmo tempo.
	// Os que chegarem depois são recusados sem aparecer na tela.
	MaxPendingApprovals = 5
	// DenyCooldown é quanto tempo um site recusado fica sem poder perguntar de novo.
	DenyCooldown = 2 * time.Minute
	// RaiseEvery é o intervalo mínimo entre duas vezes que a janela do app vem para a frente.
	RaiseEvery = 10 * time.Second
)

type approval struct {
	origin  string
	done    chan struct{}
	allow   bool
	timer   *time.Timer
	waiting int // pedidos HTTP que ainda esperam esta resposta
}

// Approvals é a fila de sites esperando a resposta de quem está no computador.
//
// A tela mostra um pedido por vez (o primeiro da fila); um pedido novo espera a sua vez
// em vez de fechar o que está na tela. Pedidos do mesmo site esperam a mesma resposta.
// Só uma resposta dada a um pedido aberto vale.
type Approvals struct {
	show  func(origin string) // mostra o pedido na tela; origin vazio fecha
	raise func()              // traz a janela para a frente

	timeout    time.Duration
	cooldown   time.Duration
	raiseEvery time.Duration
	maxPending int
	now        func() time.Time

	mu     sync.Mutex
	queue  []*approval
	denied map[string]time.Time // site recusado → até quando não pergunta de novo

	// emitMu deixa as mensagens para a tela em ordem: a última sempre mostra a fila atual.
	emitMu   sync.Mutex
	shown    string
	raisedAt time.Time
}

// NewApprovals cria a fila. show recebe o site que a tela deve mostrar ("" = nenhum);
// raise traz a janela para a frente. Os dois podem ser nil.
func NewApprovals(show func(origin string), raise func()) *Approvals {
	return &Approvals{
		show: show, raise: raise,
		timeout: ApproveTimeout, cooldown: DenyCooldown, raiseEvery: RaiseEvery, maxPending: MaxPendingApprovals,
		now:    time.Now,
		denied: map[string]time.Time{},
	}
}

func (q *Approvals) find(origin string) *approval {
	for _, p := range q.queue {
		if p.origin == origin {
			return p
		}
	}
	return nil
}

// remove tira o pedido da fila; false se ele já tinha saído.
func (q *Approvals) remove(p *approval) bool {
	for i, x := range q.queue {
		if x == p {
			q.queue = append(q.queue[:i], q.queue[i+1:]...)
			return true
		}
	}
	return false
}

// Ask pergunta se o site pode imprimir e espera a resposta (ou o tempo acabar).
func (q *Approvals) Ask(origin string) bool {
	return q.AskContext(context.Background(), origin)
}

// AskContext é Ask para um pedido HTTP. Se o site desistir (ctx cancelado) antes da
// resposta, ele para de esperar; quando ninguém mais espera, a pergunta sai da tela.
func (q *Approvals) AskContext(ctx context.Context, origin string) bool {
	q.mu.Lock()
	now := q.now()
	for o, until := range q.denied {
		if !now.Before(until) {
			delete(q.denied, o)
		}
	}
	if _, cooling := q.denied[origin]; cooling {
		q.mu.Unlock()
		return false
	}
	p := q.find(origin)
	if p == nil {
		if len(q.queue) >= q.maxPending {
			q.mu.Unlock()
			return false
		}
		p = &approval{origin: origin, done: make(chan struct{})}
		q.queue = append(q.queue, p)
		p.timer = time.AfterFunc(q.timeout, func() { q.expire(p) })
	}
	p.waiting++
	q.mu.Unlock()
	q.present()
	select {
	case <-p.done:
		return p.allow
	case <-ctx.Done():
		q.leave(p)
		return false
	}
}

// leave tira um pedido que desistiu de esperar. Se ninguém mais espera pelo site, a
// pergunta sai da tela (e o site não fica com a pergunta aberta sem ninguém).
func (q *Approvals) leave(p *approval) {
	q.mu.Lock()
	p.waiting--
	gone := p.waiting == 0 && q.remove(p)
	if gone {
		p.timer.Stop()
		close(p.done)
	}
	q.mu.Unlock()
	if gone {
		q.present()
	}
}

// expire recusa o pedido que ninguém respondeu a tempo (sem bloquear o site depois).
func (q *Approvals) expire(p *approval) {
	q.mu.Lock()
	if !q.remove(p) {
		q.mu.Unlock()
		return
	}
	close(p.done)
	q.mu.Unlock()
	q.present()
}

// Decide é a resposta de quem está no computador. Só vale para um pedido aberto desse
// site: devolve false (e não faz nada) se não houver. onAllow roda antes de o site
// receber a resposta, para a autorização já estar guardada quando ele imprimir.
func (q *Approvals) Decide(origin string, allow bool, onAllow func()) bool {
	q.mu.Lock()
	p := q.find(origin)
	if p == nil {
		q.mu.Unlock()
		return false
	}
	q.remove(p)
	p.timer.Stop()
	if allow && onAllow != nil {
		onAllow()
	}
	if !allow {
		q.denied[origin] = q.now().Add(q.cooldown)
	}
	p.allow = allow
	close(p.done)
	q.mu.Unlock()
	q.present()
	return true
}

// Cooling diz se o site foi recusado há pouco e ainda não pode perguntar de novo.
func (q *Approvals) Cooling(origin string) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	until, ok := q.denied[origin]
	return ok && q.now().Before(until)
}

// Denied lista os sites que estão de castigo (recusados há pouco). Nunca devolve nil.
func (q *Approvals) Denied() []string {
	q.mu.Lock()
	defer q.mu.Unlock()
	now := q.now()
	out := []string{}
	for o, until := range q.denied {
		if now.Before(until) {
			out = append(out, o)
		}
	}
	sort.Strings(out)
	return out
}

// Forgive tira o castigo de um site recusado, que pode perguntar de novo já. Devolve false
// se ele não estava de castigo.
func (q *Approvals) Forgive(origin string) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	until, ok := q.denied[origin]
	if !ok {
		return false
	}
	delete(q.denied, origin)
	return q.now().Before(until)
}

// Pending diz se o site está esperando resposta.
func (q *Approvals) Pending(origin string) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.find(origin) != nil
}

// CancelAll recusa todos os pedidos abertos (a integração foi desligada).
func (q *Approvals) CancelAll() {
	q.mu.Lock()
	for _, p := range q.queue {
		p.timer.Stop()
		close(p.done)
	}
	q.queue = nil
	q.mu.Unlock()
	q.present()
}

// present manda para a tela o primeiro pedido da fila, se ele mudou. A janela vem para a
// frente no máximo uma vez a cada raiseEvery.
func (q *Approvals) present() {
	q.emitMu.Lock()
	defer q.emitMu.Unlock()
	q.mu.Lock()
	head := ""
	if len(q.queue) > 0 {
		head = q.queue[0].origin
	}
	now := q.now()
	q.mu.Unlock()
	if head == q.shown {
		return
	}
	if head != "" && q.raise != nil && (q.raisedAt.IsZero() || now.Sub(q.raisedAt) >= q.raiseEvery) {
		q.raisedAt = now
		q.raise()
	}
	q.shown = head
	if q.show != nil {
		q.show(head)
	}
}
