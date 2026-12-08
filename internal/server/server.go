// Package server expõe a biblioteca de etiquetas e a impressora do OficinaZPL
// para outros dispositivos da rede local (celulares, tablets, outros PCs) por
// meio de uma página web leve, sem instalar nada nesses dispositivos.
//
// O pacote não acessa o sistema de arquivos: tudo o que é servido vem de
// arquivos embutidos no binário ou do Backend fornecido pelo aplicativo.
package server

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"regexp"
	"strconv"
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
type PrintRequest struct {
	ID        string            `json:"id"`
	Quantity  int               `json:"quantity"`
	Vars      map[string]string `json:"vars"`
	SeqStart  int               `json:"seqStart"`
	SeqDigits int               `json:"seqDigits"`
}

// Backend é implementado pelo aplicativo de desktop.
// Os métodos podem ser chamados concorrentemente por várias requisições.
type Backend interface {
	Items() []Item
	Thumb(id string, width int) ([]byte, error)        // bytes PNG
	Print(req PrintRequest) (string, error)            // mensagem legível, ex.: "5 etiqueta(s) enviadas para X"
	PrintRaw(name string, data []byte) (string, error) // imprime um .zpl/.txt enviado, com o rolo e os ajustes do app, sem separador
	PrinterName() string
}

const (
	maxBodyBytes    = 20 << 20
	sessionTTL      = 12 * time.Hour
	maxFailures     = 5
	lockoutDuration = 60 * time.Second
	shutdownTimeout = 5 * time.Second
	sessionCookie   = "ozpl_sessao"
	maxQuantity     = 9999
	maxSeqDigits    = 12
)

var pinRe = regexp.MustCompile(`^[0-9]{4,8}$`)

// Server é o servidor HTTP de impressão pela rede.
type Server struct {
	backend Backend
	handler http.Handler
	now     func() time.Time // substituível nos testes

	lifeMu sync.Mutex
	srv    *http.Server
	ln     net.Listener
	done   chan struct{}

	authMu   sync.Mutex
	pinHash  []byte // sha256 do PIN; nil = sem PIN
	sessions map[string]time.Time
	failures map[string]*failure
}

type failure struct {
	count        int
	last         time.Time
	blockedUntil time.Time
}

// New cria um servidor (ainda parado) para o backend dado.
func New(b Backend) *Server {
	s := &Server{
		backend:  b,
		now:      time.Now,
		sessions: map[string]time.Time{},
		failures: map[string]*failure{},
	}
	s.handler = s.routes()
	return s
}

// Handler devolve o http.Handler completo (com cabeçalhos de segurança,
// autenticação e limite de corpo). Útil para testes ou para embutir em outro servidor.
func (s *Server) Handler() http.Handler { return s.handler }

// SetPIN define o PIN (4 a 8 dígitos) ou o remove (string vazia) e encerra
// todas as sessões abertas. Start já chama SetPIN; use isto para trocar o PIN
// com o servidor rodando.
func (s *Server) SetPIN(pin string) error {
	if pin != "" && !pinRe.MatchString(pin) {
		return errors.New("o PIN deve ter de 4 a 8 dígitos numéricos")
	}
	s.authMu.Lock()
	defer s.authMu.Unlock()
	if pin == "" {
		s.pinHash = nil
	} else {
		h := hashPIN(pin)
		s.pinHash = h[:]
	}
	s.sessions = map[string]time.Time{}
	s.failures = map[string]*failure{}
	return nil
}

// Start começa a escutar em 0.0.0.0:port (port 0 escolhe uma porta livre).
// pin vazio desativa a proteção por PIN. Retorna erro se o servidor já estiver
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
	s.sessions = map[string]time.Time{}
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
// interfaces de rede ativas.
func LocalIPv4() []string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	var out []string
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
			out = append(out, ip4.String())
		}
	}
	return out
}
