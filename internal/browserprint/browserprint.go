// Package browserprint deixa o OficinaZPL responder como o Zebra Browser Print, o
// programa que alguns sites usam para mandar etiquetas a impressoras Zebra (por
// exemplo, a impressão de etiquetas de marketplaces). Com o modo ligado, esses
// sites imprimem pelo OficinaZPL, em qualquer impressora, com os ajustes do app.
//
// O protocolo segue a biblioteca JavaScript pública do Browser Print: a página
// fala com http://localhost:9100 (páginas http) ou https://localhost:9101
// (páginas https) e usa as rotas /available, /default, /config, /write e /read.
//
// As impressoras aparecem com o nome e o fabricante verdadeiros: o modo é
// compatível com o Browser Print, mas não diz que as impressoras são Zebra.
//
// Segurança, igual à ponte (internal/bridge):
//   - escuta só em 127.0.0.1 (e ::1): nada fica aberto para a rede;
//   - confere o cabeçalho Host (contra "DNS rebinding");
//   - cada site (Origin) precisa ser autorizado por quem está no computador, uma vez;
//   - chamadas sem Origin vêm de programas do próprio computador e são aceitas; páginas
//     da internet sem Origin (Sec-Fetch-Site) são recusadas;
//   - só sites autorizados leem as respostas (CORS);
//   - o registro tem linhas curtas e cota por site: nenhum site enche a tela.
package browserprint

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/gabrielfelizardoo/oficinazpl/internal/bridge"
)

// Portas fixas do Browser Print: as páginas só procuram nelas.
const (
	HTTPPort  = 9100
	HTTPSPort = 9101
)

const (
	maxBody       = 20 << 20
	maxQueued     = 10
	maxReplyKeys  = 32 // impressoras (por site) com respostas guardadas para /read
	apiLevel      = 5
	repeatQuietly = 30 * time.Second // o mesmo pedido repetido nesse tempo não vai de novo para o registro
)

// Limites do registro que a tela de Configurações mostra.
const (
	maxLogText = 200             // bytes de cada frase
	maxLogSite = 100             // bytes do nome do site
	logBurst   = 10              // linhas seguidas que um site pode pôr no registro
	logEvery   = 6 * time.Second // depois, uma linha nova a cada logEvery
	maxLogKeys = 256             // linhas lembradas para não repetir
	// unauthorizedKey junta os sites sem permissão numa cota só: trocar de subdomínio
	// não dá mais espaço no registro.
	unauthorizedKey = "?"
)

// Backend é o que o aplicativo oferece. Pode ser chamado por várias requisições ao mesmo tempo.
type Backend interface {
	Version() string
	CurrentPrinter() string
	Printers() []string
	// PrintZPL imprime o ZPL com os ajustes do app. printer vazio = a escolhida no app.
	PrintZPL(origin, title string, zpl []byte, printer string, copies int) (string, error)
	// Allowed diz se o site já foi autorizado.
	Allowed(origin string) bool
	// Approve pergunta a quem está no computador se o site pode imprimir (bloqueia até a
	// resposta, ou até ctx ser cancelado pelo site que desistiu).
	Approve(ctx context.Context, origin string) bool
	// Cooling diz se o site foi recusado há pouco e não pode perguntar de novo ainda.
	Cooling(origin string) bool
}

// Event é uma linha do registro que a tela de Configurações mostra.
// Nunca leva o conteúdo das etiquetas.
type Event struct {
	Time string `json:"time"`
	Site string `json:"site"`
	What string `json:"what"`
	OK   bool   `json:"ok"`
}

// Device é uma impressora no formato que a biblioteca do Browser Print espera.
type Device struct {
	Name         string `json:"name"`
	UID          string `json:"uid"`
	Connection   string `json:"connection"`
	DeviceType   string `json:"deviceType"`
	Version      int    `json:"version"`
	Provider     string `json:"provider"`
	Manufacturer string `json:"manufacturer"`
}

// netPrefix marca as impressoras de rede cadastradas no app (igual a printer.NetPrefix).
const netPrefix = "rede:"

func deviceFor(name string) Device {
	conn := "driver"
	if strings.HasPrefix(name, netPrefix) {
		conn = "network"
	}
	return Device{Name: name, UID: name, Connection: conn, DeviceType: "printer", Version: 3,
		Provider: "OficinaZPL", Manufacturer: "OficinaZPL"}
}

// Server é o modo Browser Print em funcionamento.
type Server struct {
	b       Backend
	notify  func(Event)
	closing atomic.Bool // desligando: nenhum pedido novo é atendido

	mu      sync.Mutex
	servers []*http.Server
	replies map[string][]string  // respostas guardadas para /read, por site e impressora (uid)
	seen    map[string]time.Time // linha do registro → última vez que apareceu
	quota   map[string]*logQuota // cota do registro por site
}

// logQuota é a cota de linhas de um site no registro.
type logQuota struct {
	tokens float64
	at     time.Time
}

// New cria o servidor. notify recebe cada linha do registro (pode ser nil).
func New(b Backend, notify func(Event)) *Server {
	return &Server{b: b, notify: notify, replies: map[string][]string{},
		seen: map[string]time.Time{}, quota: map[string]*logQuota{}}
}

// PortError diz que uma das portas já está em uso, quase sempre pelo próprio Zebra Browser Print.
type PortError struct{ Port int }

func (e PortError) Error() string {
	return fmt.Sprintf("a porta %d já está em uso por outro programa (talvez o Zebra Browser Print)", e.Port)
}

// Start liga as duas portas. certDir guarda o certificado de localhost usado no https.
// Se uma das portas não abrir, nenhuma fica ligada.
func (s *Server) Start(certDir string) error { return s.start(certDir, HTTPPort, HTTPSPort) }

// ipv6Loopback diz se o computador tem o endereço ::1 (alguns têm o IPv6 desligado).
func ipv6Loopback() bool {
	ln, err := net.Listen("tcp", "[::1]:0")
	if err != nil {
		return false
	}
	ln.Close()
	return true
}

func (s *Server) start(certDir string, httpPort, httpsPort int) error {
	s.closing.Store(false)
	cert, err := EnsureCert(certDir, time.Now())
	if err != nil {
		return fmt.Errorf("não consegui preparar o certificado: %w", err)
	}
	type listener struct {
		ln     net.Listener
		secure bool
		port   int
	}
	var lns []listener
	closeAll := func() {
		for _, l := range lns {
			l.ln.Close()
		}
	}
	for _, p := range []struct {
		port   int
		secure bool
	}{{httpPort, false}, {httpsPort, true}} {
		ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", p.port))
		if err != nil {
			closeAll()
			return PortError{p.port}
		}
		lns = append(lns, listener{ln, p.secure, p.port})
		// "localhost" pode virar ::1 no navegador. Sem IPv6 no computador, segue só com o
		// 127.0.0.1; com IPv6, a porta ocupada é erro: o outro programa receberia as etiquetas.
		ln6, err := net.Listen("tcp", fmt.Sprintf("[::1]:%d", p.port))
		if err == nil {
			lns = append(lns, listener{ln6, p.secure, p.port})
		} else if ipv6Loopback() {
			closeAll()
			return PortError{p.port}
		}
	}
	var servers []*http.Server
	for _, l := range lns {
		srv := bridge.NewHTTPServer(s.Handler(l.port))
		ln := l.ln
		if l.secure {
			ln = tls.NewListener(ln, &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12})
		}
		servers = append(servers, srv)
		go func() { _ = srv.Serve(ln) }()
	}
	s.mu.Lock()
	s.servers = servers
	s.mu.Unlock()
	return nil
}

// Refuse para de aceitar pedidos novos, sem fechar os que estão em andamento. Ao desligar:
// Refuse, cancelar as perguntas abertas (Approvals.CancelAll) e Stop. Nessa ordem nenhum
// pedido entra na fila de perguntas depois do cancelamento.
func (s *Server) Refuse() { s.closing.Store(true) }

// Stop desliga as portas. Quem ainda estiver ligado depois de 3 s perde a conexão.
// Antes de chamar, ver Refuse.
func (s *Server) Stop() {
	s.mu.Lock()
	servers := s.servers
	s.servers = nil
	s.mu.Unlock()
	s.closing.Store(true)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	for _, srv := range servers {
		if err := srv.Shutdown(ctx); err != nil {
			_ = srv.Close()
		}
	}
}

// Running diz se o modo está ligado.
func (s *Server) Running() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.servers) > 0
}

// ---------- registro ----------

func siteOf(origin string) string {
	if origin == "" {
		return "Programa do computador"
	}
	if u, err := url.Parse(origin); err == nil && u.Host != "" {
		return u.Host
	}
	return origin
}

// clip corta o texto em n bytes, sem partir uma letra.
func clip(s string, n int) string {
	if len(s) <= n {
		return s
	}
	cut := n - len("…")
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut] + "…"
}

// log põe uma linha no registro. origin é o site já conferido ("" = sem Origin).
// Pedidos sem Origin que só leem (um <img> numa página, por exemplo) não entram.
func (s *Server) log(r *http.Request, origin, what string, ok bool) {
	if s.notify == nil {
		return
	}
	if origin == "" && (r.Method == http.MethodGet || r.Method == http.MethodHead) {
		return
	}
	key := origin
	if origin != "" && !s.b.Allowed(origin) {
		key = unauthorizedKey
	}
	now := time.Now()
	ev := Event{Time: now.Format("15:04:05"), Site: clip(siteOf(origin), maxLogSite), What: clip(what, maxLogText), OK: ok}
	s.mu.Lock()
	admit := s.admitLog(key, ev, now)
	s.mu.Unlock()
	if admit {
		s.notify(ev)
	}
}

// admitLog decide se a linha entra: a mesma linha repetida em pouco tempo entra uma vez,
// e cada site tem uma cota (logBurst linhas, depois uma a cada logEvery). Chamar com s.mu.
func (s *Server) admitLog(key string, ev Event, now time.Time) bool {
	line := fmt.Sprintf("%s\x00%s\x00%v", ev.Site, ev.What, ev.OK)
	last, repeated := s.seen[line]
	if len(s.seen) >= maxLogKeys {
		for l, at := range s.seen {
			if now.Sub(at) >= repeatQuietly {
				delete(s.seen, l)
			}
		}
		if len(s.seen) >= maxLogKeys {
			clear(s.seen)
		}
	}
	s.seen[line] = now
	if repeated && now.Sub(last) < repeatQuietly {
		return false
	}
	q := s.quota[key]
	if q == nil {
		if len(s.quota) >= maxLogKeys {
			clear(s.quota)
		}
		q = &logQuota{tokens: logBurst, at: now}
		s.quota[key] = q
	}
	q.tokens = min(logBurst, q.tokens+float64(now.Sub(q.at))/float64(logEvery))
	q.at = now
	if q.tokens < 1 {
		return false
	}
	q.tokens--
	return true
}

// ---------- rotas ----------

// Handler monta as rotas de uma das portas (separado de Start para os testes).
func (s *Server) Handler(port int) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.welcome)
	mux.HandleFunc("GET /ssl_support", s.welcome)
	mux.HandleFunc("GET /available", s.guard(s.available))
	mux.HandleFunc("GET /default", s.guard(s.defaultDevice))
	mux.HandleFunc("GET /config", s.guard(s.config))
	mux.HandleFunc("POST /write", s.guard(s.write))
	mux.HandleFunc("POST /read", s.guard(s.read))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Só vai para o registro o que vem de um site autorizado ou de um programa do computador.
		origin := ""
		if raw := r.Header.Get("Origin"); raw != "" {
			o, ok := bridge.CleanOrigin(raw)
			if !ok || !s.b.Allowed(o) {
				http.Error(w, "Rota desconhecida.", http.StatusNotFound)
				return
			}
			origin = o
		}
		if !bridge.WebPageWithoutOrigin(r) {
			s.log(r, origin, "Pediu "+r.Method+" "+clip(r.URL.Path, 80)+", que o OficinaZPL ainda não conhece.", false)
		}
		http.Error(w, "Rota desconhecida.", http.StatusNotFound)
	})
	return s.wrap(port, mux)
}

// Cabeçalhos que a pré-checagem aceita devolver como pedidos (nomes simples, lista curta).
var reqHeaders = regexp.MustCompile(`^[A-Za-z0-9-]+(\s*,\s*[A-Za-z0-9-]+){0,9}$`)

// wrap cuida do que vale para todas as rotas: Host, CORS e a pré-checagem do navegador.
// As respostas só ficam legíveis (CORS) para sites autorizados; guard libera as dos sites
// que acabaram de ser autorizados.
func (s *Server) wrap(port int, next http.Handler) http.Handler {
	hosts := map[string]bool{
		fmt.Sprintf("127.0.0.1:%d", port): true,
		fmt.Sprintf("localhost:%d", port): true,
		fmt.Sprintf("[::1]:%d", port):     true,
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !hosts[strings.ToLower(r.Host)] {
			http.Error(w, "Endereço não aceito.", http.StatusForbidden)
			return
		}
		h := w.Header()
		h.Set("Cache-Control", "no-store")
		h.Add("Vary", "Origin")
		raw := r.Header.Get("Origin")
		origin, valid := bridge.CleanOrigin(raw)
		if r.Method == http.MethodOptions {
			// A pré-checagem vale para qualquer site de verdade: é o pedido seguinte que
			// pergunta a quem está no computador se ele pode imprimir.
			if raw != "" && valid {
				bridge.AllowCORS(w, raw)
				h.Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
				if req := r.Header.Get("Access-Control-Request-Headers"); reqHeaders.MatchString(req) {
					h.Set("Access-Control-Allow-Headers", req)
				} else {
					h.Set("Access-Control-Allow-Headers", "Content-Type")
				}
				// Chrome: um site da internet falando com o próprio computador precisa deste aval.
				h.Set("Access-Control-Allow-Private-Network", "true")
				h.Set("Access-Control-Max-Age", "600")
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if raw != "" && valid && s.b.Allowed(origin) {
			bridge.AllowCORS(w, raw)
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxBody)
		next.ServeHTTP(w, r)
	})
}

// guard exige autorização do site (Origin). Sem Origin, é um programa do próprio computador,
// a não ser que o navegador diga que veio de uma página (Sec-Fetch-Site).
func (s *Server) guard(next func(http.ResponseWriter, *http.Request, string)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		raw := r.Header.Get("Origin")
		if bridge.WebPageWithoutOrigin(r) {
			http.Error(w, "Origem não reconhecida.", http.StatusForbidden)
			return
		}
		if s.closing.Load() {
			http.Error(w, bridge.MsgClosing, http.StatusServiceUnavailable)
			return
		}
		if raw == "" {
			next(w, r, "")
			return
		}
		origin, ok := bridge.CleanOrigin(raw)
		if !ok {
			http.Error(w, "Origem não reconhecida.", http.StatusForbidden)
			return
		}
		if !s.b.Allowed(origin) {
			if s.b.Cooling(origin) {
				s.log(r, origin, "Site recusado há pouco: o pedido não foi nem perguntado.", false)
				http.Error(w, bridge.MsgCooling, http.StatusForbidden)
				return
			}
			bridge.KeepBody(r) // o Go só vê a desistência do site depois de ler o corpo
			allowed := s.b.Approve(r.Context(), origin)
			bridge.AfterApproval(w)
			if r.Context().Err() != nil {
				// o site desistiu enquanto a pergunta esperava: não imprime, mesmo se for permitido
				s.log(r, origin, "O site desistiu antes da resposta: o pedido não foi impresso.", false)
				return
			}
			if s.closing.Load() {
				http.Error(w, bridge.MsgClosing, http.StatusServiceUnavailable)
				return
			}
			if !allowed {
				msg := bridge.MsgNoAnswer
				if s.b.Cooling(origin) {
					msg = bridge.MsgDenied
				}
				s.log(r, origin, "Site sem permissão para imprimir: o pedido foi recusado.", false)
				http.Error(w, msg, http.StatusForbidden)
				return
			}
			bridge.AllowCORS(w, raw)
		}
		next(w, r, origin)
	}
}

const welcomePage = `<!doctype html>
<html lang="pt-BR"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>OficinaZPL · modo Browser Print</title>
<style>body{font:17px/1.5 system-ui,sans-serif;max-width:34rem;margin:12vh auto;padding:0 1.2rem;color:#1f2430}
h1{font-size:1.5rem;margin:0 0 .6rem}p{margin:.6rem 0}.ok{color:#1d7a3a;font-weight:700}</style></head>
<body><h1>OficinaZPL · modo Browser Print</h1>
<p class="ok">Tudo certo: o navegador já fala com o OficinaZPL neste endereço.</p>
<p>Pode fechar esta aba e voltar ao site de onde você imprime as etiquetas.</p></body></html>`

// welcome é a página que a pessoa abre para o navegador aceitar o certificado do https.
func (s *Server) welcome(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = io.WriteString(w, welcomePage)
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(v)
}

// devices lista as impressoras com a escolhida no app em primeiro lugar. Muitos sites
// (o Mercado Livre, por exemplo) imprimem na primeira da lista e ignoram a padrão: no
// Browser Print de verdade só aparecem impressoras Zebra, então qualquer uma serve.
// Aqui aparecem todas as do computador, inclusive as de papel comum.
func (s *Server) devices() []Device {
	current := s.b.CurrentPrinter()
	list := []Device{}
	for _, name := range s.b.Printers() {
		if name == current {
			list = append([]Device{deviceFor(name)}, list...)
		} else {
			list = append(list, deviceFor(name))
		}
	}
	return list
}

func (s *Server) available(w http.ResponseWriter, r *http.Request, origin string) {
	list := s.devices()
	s.log(r, origin, fmt.Sprintf("Pediu a lista de impressoras (%d).", len(list)), true)
	writeJSON(w, map[string]any{"printer": list, "deviceList": list})
}

// defaultDevice devolve a impressora escolhida no app. Sem impressora, a resposta vem vazia,
// que é como o Browser Print diz "nenhuma padrão".
func (s *Server) defaultDevice(w http.ResponseWriter, r *http.Request, origin string) {
	if t := r.URL.Query().Get("type"); t != "" && t != "printer" {
		s.log(r, origin, "Pediu um aparelho padrão do tipo "+t+": o OficinaZPL só tem impressoras.", true)
		return
	}
	name := s.b.CurrentPrinter()
	if name == "" {
		s.log(r, origin, "Pediu a impressora padrão: nenhuma escolhida no OficinaZPL.", false)
		return
	}
	s.log(r, origin, "Pediu a impressora padrão: "+name+".", true)
	writeJSON(w, deviceFor(name))
}

func platform() string {
	switch runtime.GOOS {
	case "darwin":
		return "mac"
	default:
		return runtime.GOOS
	}
}

func (s *Server) config(w http.ResponseWriter, r *http.Request, origin string) {
	s.log(r, origin, "Pediu a versão do programa.", true)
	writeJSON(w, map[string]any{"application": map[string]any{
		"version":              s.b.Version(),
		"apiLevel":             apiLevel,
		"buildNumber":          0,
		"platform":             platform(),
		"supportedConversions": map[string][]string{},
	}})
}

type request struct {
	Device *Device `json:"device"`
	Data   *string `json:"data"`
	URL    string  `json:"url"`
}

// parseRequest lê o corpo como JSON, venha com o Content-Type que vier
// (a biblioteca do Browser Print manda como texto simples).
func parseRequest(r *http.Request) (request, error) {
	var req request
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return req, err
	}
	if len(strings.TrimSpace(string(body))) == 0 {
		return req, nil
	}
	err = json.Unmarshal(body, &req)
	return req, err
}

// printerFor acha a impressora do app pedida pelo site; se não existir mais, usa a escolhida no app.
func (s *Server) printerFor(d *Device) string {
	if d == nil {
		return ""
	}
	for _, name := range s.b.Printers() {
		if name == d.UID || name == d.Name {
			return name
		}
	}
	return ""
}

func (s *Server) queueReply(key, text string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, has := s.replies[key]; !has && len(s.replies) >= maxReplyKeys {
		for k := range s.replies { // cheio: esquece as respostas de outra impressora
			delete(s.replies, k)
			break
		}
	}
	q := append(s.replies[key], text)
	if len(q) > maxQueued {
		q = q[len(q)-maxQueued:]
	}
	s.replies[key] = q
}

// replyKey separa as respostas guardadas por site e impressora: um site não lê as do outro.
func replyKey(origin string, d *Device) string {
	uid := ""
	if d != nil {
		uid = clip(d.UID, 200)
	}
	return origin + "\x00" + uid
}

func (s *Server) write(w http.ResponseWriter, r *http.Request, origin string) {
	req, err := parseRequest(r)
	if err != nil {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			http.Error(w, "Pedido grande demais (máximo 20 MB).", http.StatusRequestEntityTooLarge)
			return
		}
		s.log(r, origin, "Mandou um pedido de impressão em formato desconhecido.", false)
		http.Error(w, "Pedido inválido.", http.StatusBadRequest)
		return
	}
	if req.Data == nil {
		if req.URL != "" {
			s.log(r, origin, "Pediu para imprimir um arquivo por endereço (url), que o OficinaZPL ainda não aceita.", false)
			http.Error(w, "O OficinaZPL ainda não imprime arquivos por endereço (url). Mande o ZPL no campo data.", http.StatusNotImplemented)
			return
		}
		s.log(r, origin, "Mandou um pedido de impressão sem conteúdo.", false)
		http.Error(w, "Pedido sem conteúdo.", http.StatusBadRequest)
		return
	}
	data := *req.Data
	key := replyKey(origin, req.Device)
	if !strings.Contains(strings.ToUpper(data), "^XA") {
		// Sem etiqueta: são perguntas à impressora (estado, configuração). O OficinaZPL responde
		// por ela e não manda nada para a impressora.
		answers, what := Answer(data)
		for _, a := range answers {
			s.queueReply(key, a)
		}
		s.log(r, origin, what, len(answers) > 0)
		return
	}
	printer := s.printerFor(req.Device)
	if req.Device != nil && printer == "" {
		// a impressora pedida sumiu: o trabalho sai na do app, e a tela tem de dizer isso
		want := req.Device.Name
		if want == "" {
			want = req.Device.UID
		}
		if cur := s.b.CurrentPrinter(); cur != "" {
			s.log(r, origin, fmt.Sprintf("A impressora %s não existe; saiu em %s.", want, cur), true)
		} else {
			s.log(r, origin, fmt.Sprintf("A impressora %s não existe, e nenhuma está escolhida no OficinaZPL.", want), false)
		}
	}
	msg, err := s.b.PrintZPL(origin, "Browser Print", []byte(data), printer, 1)
	if err != nil {
		s.log(r, origin, "Falhou ao imprimir: "+err.Error(), false)
		http.Error(w, "Não foi possível imprimir: "+err.Error(), http.StatusInternalServerError)
		return
	}
	s.log(r, origin, "Imprimiu: "+msg, true)
}

func (s *Server) read(w http.ResponseWriter, r *http.Request, origin string) {
	req, _ := parseRequest(r)
	key := replyKey(origin, req.Device)
	s.mu.Lock()
	q := s.replies[key]
	text := ""
	if len(q) > 0 {
		text = q[0]
		if len(q) == 1 {
			delete(s.replies, key)
		} else {
			s.replies[key] = q[1:]
		}
	}
	s.mu.Unlock()
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = io.WriteString(w, text)
}
