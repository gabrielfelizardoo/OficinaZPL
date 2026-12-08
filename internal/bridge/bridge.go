// Package bridge é a ponte entre sites e o OficinaZPL: uma API pequena, só no próprio
// computador (127.0.0.1), para um sistema web mandar etiquetas para a impressora.
//
// Segurança:
//   - escuta só em 127.0.0.1: nada fica aberto para a rede;
//   - confere o cabeçalho Host (contra "DNS rebinding");
//   - cada site (Origin) precisa ser autorizado por quem está no computador, uma vez;
//   - chamadas sem Origin vêm de programas do próprio computador, não de sites, e são aceitas;
//     páginas da internet que não mandam Origin (um <img>, por exemplo) são reconhecidas
//     pelo Sec-Fetch-Site e recusadas;
//   - o CORS só libera a leitura das respostas para sites autorizados (e o /v1/status, que
//     diz a qualquer site só se o app está aberto e se ele já foi liberado).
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
	maxQty     = 9999
	apiVersion = 1
	// maxOrigin é o tamanho máximo de uma origem (esquema + host de até 253 letras + porta).
	maxOrigin = 300
)

const (
	// MaxCopies é o máximo de cópias por pedido.
	MaxCopies = 999
	// MaxJobBytes limita o trabalho montado na memória: tamanho do ZPL × cópias (ou
	// variáveis × quantidade). Sem isso, 20 MB × 999 cópias pediriam 20 GB.
	MaxJobBytes = 20 << 20
	// MaxLabels é o máximo de etiquetas que um pedido faz a impressora soltar, somando o
	// ^PQ do próprio ZPL e as cópias. Um site autorizado não esvazia o rolo de uma vez.
	MaxLabels = 10_000
)

// Tempos-limite dos servidores locais (ponte e Browser Print). O de escrita cobre a espera
// pela resposta de quem está no computador (até ApproveTimeout) e a resposta ao site.
// São variáveis só para os testes.
var (
	readHeaderTimeout = 10 * time.Second
	readTimeout       = time.Minute
	writeTimeout      = ApproveTimeout + time.Minute
	idleTimeout       = time.Minute
)

// NewHTTPServer cria o servidor HTTP com os tempos-limite. Também usado pelo Browser Print.
func NewHTTPServer(h http.Handler) *http.Server {
	return &http.Server{Handler: h, ReadHeaderTimeout: readHeaderTimeout, ReadTimeout: readTimeout,
		WriteTimeout: writeTimeout, IdleTimeout: idleTimeout}
}

// AfterApproval renova os prazos do pedido depois da espera pela resposta de quem está no
// computador: o corpo só é lido (e a resposta só é escrita) depois dela.
func AfterApproval(w http.ResponseWriter) {
	rc := http.NewResponseController(w)
	now := time.Now()
	_ = rc.SetReadDeadline(now.Add(readTimeout))
	_ = rc.SetWriteDeadline(now.Add(writeTimeout))
}

// WebPageWithoutOrigin diz se o pedido veio de uma página da internet que não mandou Origin
// (um <img> ou <script> apontando para o app, por exemplo). Os navegadores atuais marcam
// esses pedidos com Sec-Fetch-Site; programas do computador não mandam esse cabeçalho, e
// "none" é a própria pessoa digitando o endereço.
func WebPageWithoutOrigin(r *http.Request) bool {
	if r.Header.Get("Origin") != "" {
		return false
	}
	site := r.Header.Get("Sec-Fetch-Site")
	return site != "" && site != "none"
}

// AllowCORS deixa o site (o Origin do pedido, como veio) ler a resposta.
func AllowCORS(w http.ResponseWriter, rawOrigin string) {
	w.Header().Set("Access-Control-Allow-Origin", rawOrigin)
}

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
	srv := NewHTTPServer(s.Handler(port))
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
		if o, ok := CleanOrigin(r.Header.Get("Origin")); ok && s.b.Allowed(o) {
			AllowCORS(w, r.Header.Get("Origin"))
		}
		fail(w, http.StatusNotFound, "rota_inexistente", "Rota desconhecida. Veja a documentação da integração do OficinaZPL.")
	})
	return s.wrap(port, mux)
}

// wrap cuida do que vale para todas as rotas: Host e a pré-checagem do navegador.
// A leitura da resposta (CORS) é liberada rota a rota.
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
		w.Header().Add("Vary", "Origin")
		if r.Method == http.MethodOptions {
			// A pré-checagem vale para qualquer site de verdade: é o pedido seguinte que
			// pergunta a quem está no computador se ele pode imprimir.
			if origin := r.Header.Get("Origin"); origin != "" {
				if _, ok := CleanOrigin(origin); ok {
					h := w.Header()
					AllowCORS(w, origin)
					h.Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
					h.Set("Access-Control-Allow-Headers", "Content-Type")
					// Chrome: um site da internet falando com o próprio computador precisa deste aval.
					h.Set("Access-Control-Allow-Private-Network", "true")
					h.Set("Access-Control-Max-Age", "600")
				}
			}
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
	if len(o) > maxOrigin {
		return "", false
	}
	u, err := url.Parse(o)
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") || (u.Path != "" && u.Path != "/") ||
		u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.Opaque != "" {
		return "", false
	}
	return u.Scheme + "://" + strings.ToLower(u.Host), true
}

// guard exige autorização do site (Origin). Sem Origin, é um programa do próprio computador,
// a não ser que o navegador diga que veio de uma página (Sec-Fetch-Site).
func (s *Server) guard(next func(http.ResponseWriter, *http.Request, string)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		raw := r.Header.Get("Origin")
		if WebPageWithoutOrigin(r) {
			fail(w, http.StatusForbidden, "origem_invalida", "Origem não reconhecida.")
			return
		}
		if raw == "" {
			next(w, r, "")
			return
		}
		origin, ok := CleanOrigin(raw)
		if !ok {
			fail(w, http.StatusForbidden, "origem_invalida", "Origem não reconhecida.")
			return
		}
		if !s.b.Allowed(origin) {
			allowed := s.b.Approve(origin)
			AfterApproval(w)
			// O site lê a recusa (código nao_autorizado), como diz a documentação.
			AllowCORS(w, raw)
			if !allowed {
				fail(w, http.StatusForbidden, "nao_autorizado",
					"Este site não foi autorizado a imprimir. Peça para liberar no OficinaZPL (Configurações → Integração com sites).")
				return
			}
		}
		AllowCORS(w, raw)
		next(w, r, origin)
	}
}

// statusReply: versão e impressora só vão para sites autorizados e programas do computador.
type statusReply struct {
	OK         bool   `json:"ok"`
	App        string `json:"app"`
	Version    string `json:"version,omitempty"`
	API        int    `json:"api"`
	Printer    string `json:"printer,omitempty"`
	Authorized bool   `json:"authorized"`
}

// status diz a qualquer site se o app está aberto (é assim que ele descobre o OficinaZPL)
// e se o site já foi liberado. O resto só para quem já pode imprimir.
func (s *Server) status(w http.ResponseWriter, r *http.Request) {
	authorized := !WebPageWithoutOrigin(r)
	if raw := r.Header.Get("Origin"); raw != "" {
		o, ok := CleanOrigin(raw)
		authorized = ok && s.b.Allowed(o)
		if ok {
			AllowCORS(w, raw)
		}
	}
	rep := statusReply{OK: true, App: "OficinaZPL", API: apiVersion, Authorized: authorized}
	if authorized {
		rep.Version, rep.Printer = s.b.Version(), s.b.CurrentPrinter()
	}
	writeJSON(w, http.StatusOK, rep)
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
	if body.Copies > MaxCopies {
		fail(w, http.StatusBadRequest, "copias_demais", fmt.Sprintf("No máximo %d cópias por pedido.", MaxCopies))
		return
	}
	if int64(len(body.ZPL))*int64(body.Copies) > MaxJobBytes {
		fail(w, http.StatusBadRequest, "copias_demais",
			fmt.Sprintf("O ZPL vezes as cópias passa de %d MB. Mande menos cópias por pedido.", MaxJobBytes>>20))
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
	// cada etiqueta leva as variáveis: o total na memória é variáveis × quantidade
	varBytes := 0
	for k, v := range body.Vars {
		varBytes += len(k) + len(v)
	}
	if int64(varBytes)*int64(body.Quantity) > MaxJobBytes {
		fail(w, http.StatusBadRequest, "quantidade_demais",
			fmt.Sprintf("As variáveis vezes a quantidade passam de %d MB. Mande menos etiquetas por pedido.", MaxJobBytes>>20))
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
