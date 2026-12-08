// Package bridge é a ponte entre sites e o OficinaZPL: uma API pequena, só no próprio
// computador (127.0.0.1), para um sistema web mandar etiquetas para a impressora.
//
// Segurança:
//   - escuta só em 127.0.0.1: nada fica aberto para a rede;
//   - confere o cabeçalho Host (contra "DNS rebinding");
//   - cada site (Origin) precisa ser autorizado por quem está no computador, uma vez;
//   - chamadas sem Origin vêm de programas do próprio computador, não de sites, e são aceitas.
//
// A documentação para quem integra está em docs/integracao.html.
package bridge

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// DefaultPort é a porta fixa da ponte (documentada para os sites).
const DefaultPort = 9180

const (
	maxBody    = 20 << 20
	maxCopies  = 999
	maxQty     = 9999
	apiVersion = 1
)

// Backend é o que o aplicativo oferece à ponte. Pode ser chamado por várias requisições ao mesmo tempo.
type Backend interface {
	Version() string
	CurrentPrinter() string
	Printers() []string
	// PrintZPL imprime o ZPL como veio (com os ajustes do app). printer vazio = a escolhida no app.
	PrintZPL(origin, title string, zpl []byte, printer string, copies int) (string, error)
	// PrintLibrary imprime uma etiqueta da biblioteca achada pelo código, SKU ou nome.
	PrintLibrary(origin, code string, quantity int, printer string, vars map[string]string) (string, error)
	// Allowed diz se o site já foi autorizado.
	Allowed(origin string) bool
	// Approve pergunta a quem está no computador se o site pode imprimir (bloqueia até a resposta).
	Approve(origin string) bool
}

// ErrNotFound é devolvido pelo Backend quando a etiqueta pedida não existe na biblioteca.
var ErrNotFound = errors.New("não encontrada")

// Server é a ponte em funcionamento.
type Server struct {
	b    Backend
	port int

	mu  sync.Mutex
	srv *http.Server
}

func New(b Backend) *Server { return &Server{b: b, port: DefaultPort} }

// Start liga a ponte em 127.0.0.1:port.
func (s *Server) Start(port int) error {
	if port <= 0 {
		port = DefaultPort
	}
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return err
	}
	srv := &http.Server{Handler: s.Handler(port), ReadHeaderTimeout: 10 * time.Second}
	s.mu.Lock()
	s.port, s.srv = port, srv
	s.mu.Unlock()
	go func() { _ = srv.Serve(ln) }()
	return nil
}

// Stop desliga a ponte.
func (s *Server) Stop() error {
	s.mu.Lock()
	srv := s.srv
	s.srv = nil
	s.mu.Unlock()
	if srv == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return srv.Shutdown(ctx)
}

// Running diz se a ponte está ligada.
func (s *Server) Running() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.srv != nil
}

// Port é a porta em uso.
func (s *Server) Port() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.port
}

// ---------- respostas ----------

type reply struct {
	OK      bool   `json:"ok"`
	Error   string `json:"error,omitempty"`
	Message string `json:"message,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, reply{OK: false, Error: code, Message: msg})
}

// ---------- rotas ----------

// Handler monta as rotas da ponte (separado de Start para os testes).
func (s *Server) Handler(port int) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/status", s.status)
	mux.HandleFunc("GET /v1/printers", s.guard(s.printers))
	mux.HandleFunc("POST /v1/print", s.guard(s.print))
	mux.HandleFunc("POST /v1/print/library", s.guard(s.printLibrary))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fail(w, http.StatusNotFound, "rota_inexistente", "Rota desconhecida. Veja a documentação da integração do OficinaZPL.")
	})
	return s.wrap(port, mux)
}

// wrap cuida do que vale para todas as rotas: Host, CORS e a pré-checagem do navegador.
func (s *Server) wrap(port int, next http.Handler) http.Handler {
	hosts := map[string]bool{
		fmt.Sprintf("127.0.0.1:%d", port): true,
		fmt.Sprintf("localhost:%d", port): true,
		fmt.Sprintf("[::1]:%d", port):     true,
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !hosts[strings.ToLower(r.Host)] {
			fail(w, http.StatusForbidden, "host_invalido", "Use http://127.0.0.1:"+fmt.Sprint(port)+" para falar com o OficinaZPL.")
			return
		}
		if origin := r.Header.Get("Origin"); origin != "" {
			h := w.Header()
			h.Set("Access-Control-Allow-Origin", origin)
			h.Add("Vary", "Origin")
			h.Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			h.Set("Access-Control-Allow-Headers", "Content-Type")
			// Chrome: um site da internet falando com o próprio computador precisa deste aval.
			h.Set("Access-Control-Allow-Private-Network", "true")
			h.Set("Access-Control-Max-Age", "600")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxBody)
		next.ServeHTTP(w, r)
	})
}

// CleanOrigin aceita só origens de verdade (esquema + host), para mostrar e guardar.
// Também é usada pelo modo Browser Print (internal/browserprint).
func CleanOrigin(o string) (string, bool) {
	u, err := url.Parse(o)
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") || (u.Path != "" && u.Path != "/") {
		return "", false
	}
	return u.Scheme + "://" + strings.ToLower(u.Host), true
}

// guard exige autorização do site (Origin). Sem Origin, é um programa do próprio computador.
func (s *Server) guard(next func(http.ResponseWriter, *http.Request, string)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		raw := r.Header.Get("Origin")
		if raw == "" {
			next(w, r, "")
			return
		}
		origin, ok := CleanOrigin(raw)
		if !ok {
			fail(w, http.StatusForbidden, "origem_invalida", "Origem não reconhecida.")
			return
		}
		if !s.b.Allowed(origin) && !s.b.Approve(origin) {
			fail(w, http.StatusForbidden, "nao_autorizado",
				"Este site não foi autorizado a imprimir. Peça para liberar no OficinaZPL (Configurações → Integração com sites).")
			return
		}
		next(w, r, origin)
	}
}

type statusReply struct {
	OK         bool   `json:"ok"`
	App        string `json:"app"`
	Version    string `json:"version"`
	API        int    `json:"api"`
	Printer    string `json:"printer"`
	Authorized bool   `json:"authorized"`
}

func (s *Server) status(w http.ResponseWriter, r *http.Request) {
	authorized := true
	if raw := r.Header.Get("Origin"); raw != "" {
		o, ok := CleanOrigin(raw)
		authorized = ok && s.b.Allowed(o)
	}
	writeJSON(w, http.StatusOK, statusReply{OK: true, App: "OficinaZPL", Version: s.b.Version(), API: apiVersion,
		Printer: s.b.CurrentPrinter(), Authorized: authorized})
}

func (s *Server) printers(w http.ResponseWriter, r *http.Request, _ string) {
	list := s.b.Printers()
	if list == nil {
		list = []string{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "printers": list, "default": s.b.CurrentPrinter()})
}

// checkPrinter confere se a impressora pedida existe (vazio = a do app).
func (s *Server) checkPrinter(w http.ResponseWriter, p string) bool {
	if p == "" {
		if s.b.CurrentPrinter() == "" {
			fail(w, http.StatusConflict, "sem_impressora", "Nenhuma impressora escolhida no OficinaZPL.")
			return false
		}
		return true
	}
	for _, q := range s.b.Printers() {
		if q == p {
			return true
		}
	}
	fail(w, http.StatusNotFound, "impressora_inexistente", fmt.Sprintf("A impressora %q não existe neste computador. Use GET /v1/printers.", p))
	return false
}

type printBody struct {
	ZPL     string `json:"zpl"`
	Printer string `json:"printer"`
	Copies  int    `json:"copies"`
	Title   string `json:"title"`
}

func (s *Server) print(w http.ResponseWriter, r *http.Request, origin string) {
	var body printBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		fail(w, http.StatusBadRequest, "json_invalido", "Mande JSON: {\"zpl\": \"^XA...^XZ\"}.")
		return
	}
	if !strings.Contains(strings.ToUpper(body.ZPL), "^XA") {
		fail(w, http.StatusBadRequest, "zpl_vazio", "O campo \"zpl\" precisa ter pelo menos uma etiqueta (^XA ... ^XZ).")
		return
	}
	if body.Copies < 1 {
		body.Copies = 1
	}
	if body.Copies > maxCopies {
		fail(w, http.StatusBadRequest, "copias_demais", fmt.Sprintf("No máximo %d cópias por pedido.", maxCopies))
		return
	}
	if !s.checkPrinter(w, body.Printer) {
		return
	}
	msg, err := s.b.PrintZPL(origin, strings.TrimSpace(body.Title), []byte(body.ZPL), body.Printer, body.Copies)
	if err != nil {
		fail(w, http.StatusBadGateway, "falha_impressao", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, reply{OK: true, Message: msg})
}

type libraryBody struct {
	Code     string            `json:"code"`
	Quantity int               `json:"quantity"`
	Printer  string            `json:"printer"`
	Vars     map[string]string `json:"vars"`
}

func (s *Server) printLibrary(w http.ResponseWriter, r *http.Request, origin string) {
	var body libraryBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		fail(w, http.StatusBadRequest, "json_invalido", "Mande JSON: {\"code\": \"SKU\", \"quantity\": 1}.")
		return
	}
	if strings.TrimSpace(body.Code) == "" {
		fail(w, http.StatusBadRequest, "codigo_vazio", "Informe o código, SKU ou nome da etiqueta em \"code\".")
		return
	}
	if body.Quantity < 1 {
		body.Quantity = 1
	}
	if body.Quantity > maxQty {
		fail(w, http.StatusBadRequest, "quantidade_demais", fmt.Sprintf("No máximo %d etiquetas por pedido.", maxQty))
		return
	}
	if !s.checkPrinter(w, body.Printer) {
		return
	}
	msg, err := s.b.PrintLibrary(origin, body.Code, body.Quantity, body.Printer, body.Vars)
	if errors.Is(err, ErrNotFound) {
		fail(w, http.StatusNotFound, "etiqueta_inexistente", err.Error())
		return
	}
	if err != nil {
		fail(w, http.StatusBadGateway, "falha_impressao", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, reply{OK: true, Message: msg})
}
