// Package server expõe a biblioteca de etiquetas e a impressora do OficinaZPL
// para outros dispositivos da rede local (celulares, tablets, outros PCs) por
// meio de uma página web leve, sem instalar nada nesses dispositivos.
//
// O pacote não acessa o sistema de arquivos: tudo o que é servido vem de
// arquivos embutidos no binário ou do Backend fornecido pelo aplicativo.
//
// A conexão é HTTP, sem criptografia, e serve só para a rede da loja. Por isso:
// o PIN é obrigatório (o app gera um de 6 dígitos), a sessão vale só para o IP
// que digitou o PIN, o cabeçalho Host precisa ser um IP ou "localhost", sai um
// pedido de impressão por vez e há um limite de etiquetas por minuto.
package server

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Item é uma etiqueta salva na biblioteca, como mostrada na página.
type Item struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Tags     []string `json:"tags"`
	Vars     []string `json:"vars"`
	UsesSeq  bool     `json:"usesSeq"`
	LastSeq  int      `json:"lastSeq"`
	WidthMM  float64  `json:"widthMM"`
	HeightMM float64  `json:"heightMM"`
}

// PrintRequest é um pedido de impressão de uma etiqueta da biblioteca.
//
// Número inicial: SeqAuto é verdadeiro quando o pedido quer "continuar do último
// número guardado" (a página não mandou número, mandou null, ou mandou 0 sem
// seqSet, como uma página antiga em cache). Nesse caso quem escolhe o número é o
// Backend, com o pedido já na vez dele (um por vez), para que dois aparelhos
// imprimindo juntos não repitam a numeração. Com SeqAuto falso, SeqStart é o
// número digitado, inclusive 0 (a página manda seqSet: true).
//
// SeqSet não vem para o Backend: existe só no JSON que a página envia.
type PrintRequest struct {
	ID        string            `json:"id"`
	Quantity  int               `json:"quantity"`
	Vars      map[string]string `json:"vars"`
	SeqStart  int               `json:"seqStart"`
	SeqDigits int               `json:"seqDigits"`
	SeqSet    bool              `json:"seqSet,omitempty"`
	SeqAuto   bool              `json:"-"`
}

// UnmarshalJSON preenche SeqAuto a partir de seqStart e seqSet (ver PrintRequest).
func (r *PrintRequest) UnmarshalJSON(b []byte) error {
	var w struct {
		ID        string            `json:"id"`
		Quantity  int               `json:"quantity"`
		Vars      map[string]string `json:"vars"`
		SeqStart  *int              `json:"seqStart"`
		SeqDigits int               `json:"seqDigits"`
		SeqSet    bool              `json:"seqSet"`
	}
	if err := json.Unmarshal(b, &w); err != nil {
		return err
	}
	*r = PrintRequest{ID: w.ID, Quantity: w.Quantity, Vars: w.Vars, SeqDigits: w.SeqDigits, SeqSet: w.SeqSet}
	if w.SeqStart == nil || (!w.SeqSet && *w.SeqStart == 0) {
		r.SeqAuto = true
	} else {
		r.SeqStart = *w.SeqStart
	}
	return nil
}

// Backend é implementado pelo aplicativo de desktop.
// Items, Thumb e PrinterName podem ser chamados concorrentemente; Print e
// PrintRaw são chamados um de cada vez (o servidor só imprime um pedido por vez).
type Backend interface {
	Items() []Item
	Thumb(id string, width int) ([]byte, error) // bytes PNG
	Print(req PrintRequest) (string, error)     // mensagem legível, ex.: "5 etiquetas enviadas para X"
	// PrintRaw imprime um .zpl/.txt/.prn enviado pela página. maxLabels é quantas
	// etiquetas o limite por minuto ainda deixa sair: se o arquivo pedir mais
	// (contando o ^PQ), nada é impresso e o erro é um *LabelLimitError.
	// labels é quantas etiquetas foram enviadas.
	PrintRaw(name string, data []byte, maxLabels int) (msg string, labels int, err error)
	PrinterName() string
}

// LabelLimitError é devolvido por Backend.PrintRaw quando o arquivo pede mais
// etiquetas do que o limite por minuto deixa sair agora.
type LabelLimitError struct{ Labels int }

func (e *LabelLimitError) Error() string {
	s := ""
	if e.Labels != 1 {
		s = "s"
	}
	return fmt.Sprintf("o arquivo pede %d etiqueta%s, mais do que o limite deixa sair agora", e.Labels, s)
}

const (
	// Corpo dos pedidos: 64 KB para JSON e formulários; o envio de arquivo ZPL tem
	// o próprio limite (mais uma folga para os cabeçalhos do multipart).
	maxJSONBytes   = 64 << 10
	maxUploadBytes = 20 << 20
	uploadSlack    = 64 << 10

	// Sessão: vale 8 h e só para o IP que digitou o PIN.
	sessionTTL    = 8 * time.Hour
	maxSessions   = 200
	sessionCookie = "ozpl_sessao"

	// PIN errado, por IP: a cada 5 erros um bloqueio, que começa em 1 minuto e
	// dobra a cada novo bloqueio, até 1 hora. O histórico do IP é esquecido depois
	// de 24 h sem erros.
	maxFailures   = 5
	lockoutBase   = time.Minute
	lockoutMax    = time.Hour
	failureMemory = 24 * time.Hour
	// PIN errado, somando todos os IPs: 20 erros em 10 minutos pausam o login de
	// todo mundo por 15 minutos (quem já entrou continua usando).
	globalWindow      = 10 * time.Minute
	globalMaxFailures = 20
	globalLockout     = 15 * time.Minute

	// Pedido de impressão.
	maxQuantity  = 9999
	maxSeqDigits = 12
	maxVars      = 50
	maxVarName   = 64
	maxVarValue  = 256 // caracteres
	// maxVarWork limita quantidade × bytes dos valores digitados: cada valor é
	// copiado em todas as etiquetas, e isso não pode encher a memória.
	maxVarWork = 2 << 20

	// Limite de etiquetas pela rede (balde de fichas): até labelBurst de uma vez e,
	// gastas essas, labelsPerMinute por minuto. Uma impressora térmica comum faz
	// de 300 a 800 etiquetas por minuto, então o limite não atrapalha o uso normal.
	labelsPerMinute = 2000
	labelBurst      = maxQuantity

	// Quanto um pedido espera a vez de imprimir antes de receber "ocupada".
	defaultPrintWait = 15 * time.Second

	// Envios de arquivo lidos ao mesmo tempo. Cada um pode ter até maxUploadBytes na
	// memória: com 3, no pior caso, são 60 MB.
	maxUploads = 3

	shutdownTimeout = 5 * time.Second
)

// MaxSeq é o maior número que {{seq}} pode chegar (12 dígitos).
const MaxSeq = 999_999_999_999

var pinRe = regexp.MustCompile(`^[0-9]{6,8}$`)

// ValidPIN informa se o PIN serve para o servidor: de 6 a 8 números.
func ValidPIN(pin string) bool { return pinRe.MatchString(pin) }

// GeneratePIN cria um PIN aleatório de 6 dígitos (crypto/rand).
func GeneratePIN() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

// Server é o servidor HTTP de impressão pela rede.
type Server struct {
	backend   Backend
	handler   http.Handler
	now       func() time.Time // substituível nos testes
	printWait time.Duration    // substituível nos testes

	lifeMu sync.Mutex
	srv    *http.Server
	ln     net.Listener
	done   chan struct{}

	authMu      sync.Mutex
	pinHash     []byte // sha256 do PIN; nil = sem PIN (ninguém entra)
	sessions    map[string]session
	failures    map[string]*failure
	recentFails []time.Time // erros de PIN de qualquer IP, dentro de globalWindow
	pausedUntil time.Time   // login pausado para todos até aqui

	printSem  chan struct{} // um pedido de impressão por vez
	uploadSem chan struct{} // envios de arquivo sendo lidos (até maxUploads)

	rateMu      sync.Mutex
	labelTokens float64
	labelLast   time.Time
}

type session struct {
	ip  string
	exp time.Time
}

type failure struct {
	count        int // erros desde o último bloqueio
	lockouts     int // bloqueios já aplicados (cada um dura o dobro do anterior)
	last         time.Time
	blockedUntil time.Time
}

// New cria um servidor (ainda parado) para o backend dado. Sem PIN definido
// (SetPIN ou Start), ninguém passa da tela de PIN.
func New(b Backend) *Server {
	s := &Server{
		backend:   b,
		now:       time.Now,
		printWait: defaultPrintWait,
		sessions:  map[string]session{},
		failures:  map[string]*failure{},
		printSem:  make(chan struct{}, 1),
		uploadSem: make(chan struct{}, maxUploads),
	}
	s.handler = s.routes()
	return s
}

// Handler devolve o http.Handler completo (com cabeçalhos de segurança,
// autenticação e limite de corpo). Útil para testes ou para embutir em outro servidor.
func (s *Server) Handler() http.Handler { return s.handler }

// SetPIN troca o PIN (6 a 8 dígitos), encerra todas as sessões abertas e zera os
// bloqueios por PIN errado: o PIN novo tem que funcionar já, em todos os aparelhos.
// Não existe "sem PIN": string vazia é recusada. Start já chama SetPIN; use isto
// para trocar o PIN com o servidor rodando.
func (s *Server) SetPIN(pin string) error {
	if !ValidPIN(pin) {
		return errors.New("o PIN deve ter de 6 a 8 números")
	}
	h := hashPIN(pin)
	s.authMu.Lock()
	defer s.authMu.Unlock()
	s.pinHash = h[:]
	s.sessions = map[string]session{}
	s.failures = map[string]*failure{}
	s.recentFails = nil
	s.pausedUntil = time.Time{}
	return nil
}

// HasPIN informa se o servidor está protegido por PIN (sempre, depois de Start).
func (s *Server) HasPIN() bool {
	s.authMu.Lock()
	defer s.authMu.Unlock()
	return s.pinHash != nil
}

// Start começa a escutar em 0.0.0.0:port (port 0 escolhe uma porta livre).
// O PIN é obrigatório (6 a 8 números). Retorna erro se o servidor já estiver
// rodando, se o PIN for inválido ou se a porta estiver ocupada.
func (s *Server) Start(port int, pin string) error {
	if port < 0 || port > 65535 {
		return fmt.Errorf("porta inválida: %d", port)
	}
	s.lifeMu.Lock()
	defer s.lifeMu.Unlock()
	if s.srv != nil {
		return errors.New("o servidor de rede já está em execução")
	}
	if err := s.SetPIN(pin); err != nil {
		return err
	}
	ln, err := net.Listen("tcp4", net.JoinHostPort("0.0.0.0", strconv.Itoa(port)))
	if err != nil {
		return fmt.Errorf("não foi possível abrir a porta %d (talvez já esteja em uso): %w", port, err)
	}
	srv := &http.Server{
		Handler:           s.handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       2 * time.Minute,
		WriteTimeout:      2 * time.Minute,
		IdleTimeout:       2 * time.Minute,
		MaxHeaderBytes:    64 << 10,
	}
	done := make(chan struct{})
	s.srv, s.ln, s.done = srv, ln, done
	go func() {
		defer close(done)
		_ = srv.Serve(ln) // retorna http.ErrServerClosed no Stop
	}()
	return nil
}

// Stop encerra o servidor graciosamente (aguarda até 5 s pelas requisições em
// andamento). Chamar Stop com o servidor parado não faz nada.
func (s *Server) Stop() error {
	s.lifeMu.Lock()
	defer s.lifeMu.Unlock()
	if s.srv == nil {
		return nil
	}
	srv, done := s.srv, s.done
	s.srv, s.ln, s.done = nil, nil, nil

	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	err := srv.Shutdown(ctx)
	if err != nil {
		_ = srv.Close()
	}
	<-done
	s.authMu.Lock()
	s.sessions = map[string]session{}
	s.authMu.Unlock()
	return err
}

// Running informa se o servidor está escutando.
func (s *Server) Running() bool {
	s.lifeMu.Lock()
	defer s.lifeMu.Unlock()
	return s.srv != nil
}

// Port devolve a porta em uso (útil quando Start recebeu 0), ou 0 se parado.
func (s *Server) Port() int {
	s.lifeMu.Lock()
	defer s.lifeMu.Unlock()
	if s.ln == nil {
		return 0
	}
	if a, ok := s.ln.Addr().(*net.TCPAddr); ok {
		return a.Port
	}
	return 0
}

// URLs devolve http://<IPv4>:porta para cada IPv4 não-loopback da máquina.
// Vazio se o servidor estiver parado.
func (s *Server) URLs() []string {
	port := s.Port()
	if port == 0 {
		return nil
	}
	var out []string
	for _, ip := range LocalIPv4() {
		out = append(out, "http://"+net.JoinHostPort(ip, strconv.Itoa(port)))
	}
	return out
}

// LocalIPv4 lista os endereços IPv4 não-loopback (e não link-local) das
// interfaces de rede ativas, na ordem de preferência (ver ordenaIPv4).
func LocalIPv4() []string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	var list []ifaceIPv4
	for _, ifc := range ifaces {
		if ifc.Flags&net.FlagUp == 0 || ifc.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := ifc.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			var ip net.IP
			switch v := a.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}
			ip4 := ip.To4()
			if ip4 == nil || ip4.IsLoopback() || ip4.IsLinkLocalUnicast() {
				continue
			}
			list = append(list, ifaceIPv4{Name: ifc.Name, Flags: ifc.Flags, IP: ip4.String()})
		}
	}
	return ordenaIPv4(list)
}

// ifaceIPv4 é um endereço IPv4 de uma interface, como ordenaIPv4 precisa dele.
type ifaceIPv4 struct {
	Name  string
	Flags net.Flags
	IP    string
}

// prefixosVirtuais são nomes de interfaces de VPN e de máquina virtual (em minúsculas).
// Quando o celular ganha o endereço de uma dessas, o QR aponta para uma rede que não é a da loja.
var prefixosVirtuais = []string{
	"utun", "tun", "tap", "ppp", "ipsec", "wg", "tailscale", "zt", "docker", "br-", "bridge",
	"veth", "virbr", "vmnet", "vboxnet",
}

// trechosVirtuais marcam VPN e máquina virtual no meio do nome ("Ethernet (VPN)", "vEthernet (WSL)").
var trechosVirtuais = []string{"vpn", "wsl", "hyper-v"}

// ordenaIPv4 põe primeiro o endereço da rede local comum (interface que não é de VPN nem de
// máquina virtual, com IP privado: 192.168, 10 ou 172.16-31). Depois vêm as outras comuns.
// Por último ficam as ponto a ponto e as de VPN ou máquina virtual, pelo nome. Dentro de
// cada grupo vale a ordem do sistema. Função pura, para teste.
func ordenaIPv4(list []ifaceIPv4) []string {
	rank := func(x ifaceIPv4) int {
		nome := strings.ToLower(x.Name)
		virtual := x.Flags&net.FlagPointToPoint != 0
		for _, p := range prefixosVirtuais {
			if strings.HasPrefix(nome, p) {
				virtual = true
			}
		}
		for _, p := range trechosVirtuais {
			if strings.Contains(nome, p) {
				virtual = true
			}
		}
		if virtual {
			return 2
		}
		if ip := net.ParseIP(x.IP); ip != nil && ip.To4() != nil && ip.To4().IsPrivate() {
			return 0
		}
		return 1
	}
	ordem := make([]ifaceIPv4, len(list))
	copy(ordem, list)
	sort.SliceStable(ordem, func(i, j int) bool { return rank(ordem[i]) < rank(ordem[j]) })
	out := make([]string, 0, len(ordem))
	for _, x := range ordem {
		out = append(out, x.IP)
	}
	return out
}

// ---- um pedido de impressão por vez ----

// acquirePrint espera a vez de imprimir (até printWait). Devolve a função que
// libera a vez, ou false se a impressora continuou ocupada.
func (s *Server) acquirePrint(ctx context.Context) (func(), bool) {
	t := time.NewTimer(s.printWait)
	defer t.Stop()
	select {
	case s.printSem <- struct{}{}:
		return func() { <-s.printSem }, true
	case <-t.C:
		return nil, false
	case <-ctx.Done():
		return nil, false
	}
}

// ---- limite de etiquetas por minuto ----

func (s *Server) refillLocked(now time.Time) {
	if s.labelLast.IsZero() {
		s.labelTokens, s.labelLast = labelBurst, now
		return
	}
	if el := now.Sub(s.labelLast); el > 0 {
		s.labelTokens = min(labelBurst, s.labelTokens+el.Minutes()*labelsPerMinute)
		s.labelLast = now
	}
}

// labelBudget devolve quantas etiquetas ainda podem sair agora.
func (s *Server) labelBudget() int {
	s.rateMu.Lock()
	defer s.rateMu.Unlock()
	s.refillLocked(s.now())
	return max(0, int(s.labelTokens))
}

// labelWait diz quanto falta para caberem n etiquetas (0 = já cabem).
func (s *Server) labelWait(n int) time.Duration {
	s.rateMu.Lock()
	defer s.rateMu.Unlock()
	s.refillLocked(s.now())
	missing := float64(n) - s.labelTokens
	if missing <= 0 {
		return 0
	}
	return time.Duration(missing / labelsPerMinute * float64(time.Minute))
}

// takeLabels desconta n etiquetas do limite, se couberem.
func (s *Server) takeLabels(n int) bool {
	s.rateMu.Lock()
	defer s.rateMu.Unlock()
	s.refillLocked(s.now())
	if float64(n) > s.labelTokens {
		return false
	}
	s.labelTokens -= float64(n)
	return true
}

// spendLabels desconta n etiquetas que já saíram.
func (s *Server) spendLabels(n int) {
	s.rateMu.Lock()
	defer s.rateMu.Unlock()
	s.refillLocked(s.now())
	s.labelTokens -= float64(n)
}

// returnLabels devolve ao limite etiquetas de um pedido que não imprimiu.
func (s *Server) returnLabels(n int) {
	s.rateMu.Lock()
	defer s.rateMu.Unlock()
	s.labelTokens = min(labelBurst, s.labelTokens+float64(n))
}
