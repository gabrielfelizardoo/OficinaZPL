package server

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io"
	"math"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
)

//go:embed static/index.html static/login.html static/i18n.js static/app.js static/style.css
var staticFS embed.FS

var loginTmpl = template.Must(template.ParseFS(staticFS, "static/login.html"))

// Apenas estes arquivos podem ser servidos em /static/ (sem listagem de diretório).
var staticFiles = map[string]string{
	"i18n.js":   "text/javascript; charset=utf-8",
	"app.js":    "text/javascript; charset=utf-8",
	"style.css": "text/css; charset=utf-8",
}

const csp = "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' data:; " +
	"connect-src 'self'; form-action 'self'; frame-ancestors 'none'; base-uri 'none'"

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.handleIndex)
	mux.HandleFunc("POST /login", s.handleLogin)
	mux.HandleFunc("POST /logout", s.handleLogout)
	mux.HandleFunc("GET /static/{file}", s.handleStatic)
	mux.HandleFunc("GET /api/items", s.requireAuth(s.handleItems))
	mux.HandleFunc("GET /api/thumb", s.requireAuth(s.handleThumb))
	mux.HandleFunc("GET /api/info", s.requireAuth(s.handleInfo))
	mux.HandleFunc("POST /api/print", s.requireAuth(s.handlePrint))
	mux.HandleFunc("POST /api/upload", s.requireAuth(s.handleUpload))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "Página não encontrada", http.StatusNotFound)
	})
	return s.secure(mux)
}

// secure aplica cabeçalhos de segurança, conferência do Host, limite de corpo e
// verificação de origem.
func (s *Server) secure(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Content-Security-Policy", csp)
		h.Set("X-Frame-Options", "DENY")
		// "same-origin" (e não "no-referrer"): com "no-referrer" o navegador manda
		// Origin: null no formulário do PIN, e o login seria recusado logo abaixo.
		h.Set("Referrer-Policy", "same-origin")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		h.Set("Cache-Control", "no-store")
		// Só atende quem chegou pelo IP (ou por "localhost"): um site com nome de
		// domínio apontado para este computador não vira "mesma origem" da página.
		if !allowedHost(r.Host) {
			http.Error(w, "Endereço não reconhecido. Abra a página pelo endereço com números (IP) "+
				"mostrado no computador da impressora, por exemplo http://192.168.0.10:8787", http.StatusMisdirectedRequest)
			return
		}
		if r.Body != nil {
			limit := int64(maxJSONBytes)
			if r.URL.Path == "/api/upload" {
				limit = maxUploadBytes + uploadSlack
			}
			r.Body = http.MaxBytesReader(w, r.Body, limit)
		}
		// Contra CSRF: requisições que alteram estado precisam vir da própria página.
		if r.Method != http.MethodGet && r.Method != http.MethodHead && !sameOrigin(r) {
			writeJSON(w, http.StatusForbidden, result{OK: false, Message: "Origem da requisição não permitida."})
			return
		}
		next.ServeHTTP(w, r)
	})
}

// allowedHost aceita no cabeçalho Host só um IP (v4 ou v6, com ou sem porta)
// ou "localhost". Nomes de domínio são recusados.
func allowedHost(host string) bool {
	if host == "" {
		return false
	}
	name := host
	if h, _, err := net.SplitHostPort(host); err == nil {
		name = h
	} else if strings.HasPrefix(host, "[") && strings.HasSuffix(host, "]") {
		name = host[1 : len(host)-1]
	}
	if strings.EqualFold(name, "localhost") {
		return true
	}
	_, err := netip.ParseAddr(name)
	return err == nil
}

func sameOrigin(r *http.Request) bool {
	// Navegadores enviam Origin em POSTs; sem Origin (clientes não-navegador),
	// recorremos ao Referer, se houver. "null" (origem opaca) é recusado.
	src := r.Header.Get("Origin")
	if src == "" {
		src = r.Header.Get("Referer")
		if src == "" {
			return true
		}
	}
	if src == "null" {
		return false
	}
	u, err := url.Parse(src)
	return err == nil && u.Host != "" && strings.EqualFold(u.Host, r.Host)
}

func (s *Server) requireAuth(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.authorized(r) {
			writeJSON(w, http.StatusUnauthorized, result{OK: false, Message: "Sessão expirada ou PIN necessário. Recarregue a página."})
			return
		}
		h(w, r)
	}
}

type result struct {
	OK      bool   `json:"ok"`
	Message string `json:"message"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v) // json escapa <, > e & por padrão
}

// ---- páginas ----

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if !s.authorized(r) {
		s.renderLogin(w, http.StatusOK, "")
		return
	}
	b, err := staticFS.ReadFile("static/index.html")
	if err != nil {
		http.Error(w, "erro interno", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(b)
}

func (s *Server) renderLogin(w http.ResponseWriter, status int, msg string) {
	var buf bytes.Buffer
	if err := loginTmpl.Execute(&buf, struct{ Error string }{msg}); err != nil {
		http.Error(w, "erro interno", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(buf.Bytes())
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		s.renderLogin(w, http.StatusBadRequest, "Requisição inválida.")
		return
	}
	pin := strings.ReplaceAll(strings.TrimSpace(r.PostForm.Get("pin")), " ", "")
	res, token, wait := s.checkLogin(clientIP(r), pin)
	switch res {
	case loginBlocked, loginPaused:
		secs := int(math.Ceil(wait.Seconds()))
		w.Header().Set("Retry-After", strconv.Itoa(secs))
		msg := "Muitas tentativas erradas. Aguarde " + waitText(wait) + " e tente de novo."
		if res == loginPaused {
			msg = "Muitas tentativas erradas na rede. A entrada com PIN está pausada por " + waitText(wait) +
				" para todos os aparelhos. Quem já entrou continua usando."
		}
		s.renderLogin(w, http.StatusTooManyRequests, msg)
	case loginWrong:
		s.renderLogin(w, http.StatusUnauthorized, "PIN incorreto.")
	default:
		http.SetCookie(w, &http.Cookie{
			Name:     sessionCookie,
			Value:    token,
			Path:     "/",
			MaxAge:   int(sessionTTL / time.Second),
			HttpOnly: true,
			SameSite: http.SameSiteStrictMode,
		})
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

// waitText escreve uma espera em segundos ou minutos, como a pessoa lê.
func waitText(d time.Duration) string {
	secs := int(math.Ceil(d.Seconds()))
	switch {
	case secs <= 1:
		return "1 segundo"
	case secs < 120:
		return fmt.Sprintf("%d segundos", secs)
	default:
		return fmt.Sprintf("%d minutos", (secs+59)/60)
	}
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(sessionCookie); err == nil {
		s.authMu.Lock()
		delete(s.sessions, c.Value)
		s.authMu.Unlock()
	}
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: "", Path: "/", MaxAge: -1,
		HttpOnly: true, SameSite: http.SameSiteStrictMode})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *Server) handleStatic(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("file")
	ctype, ok := staticFiles[name]
	if !ok {
		http.NotFound(w, r)
		return
	}
	b, err := staticFS.ReadFile(path.Join("static", name))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", ctype)
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = w.Write(b)
}

// ---- API ----

func (s *Server) handleInfo(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"printer": s.backend.PrinterName(),
		"pin":     s.HasPIN(),
	})
}

func (s *Server) handleItems(w http.ResponseWriter, r *http.Request) {
	items := filterItems(s.backend.Items(), r.URL.Query().Get("q"))
	if items == nil {
		items = []Item{}
	}
	writeJSON(w, http.StatusOK, items)
}

// filterItems mantém os itens cujo nome ou alguma tag contém todos os termos
// da busca, ignorando maiúsculas e acentos.
func filterItems(items []Item, q string) []Item {
	terms := strings.Fields(fold(q))
	if len(terms) == 0 {
		return items
	}
	var out []Item
	for _, it := range items {
		hay := fold(it.Name) + "\x00" + fold(strings.Join(it.Tags, "\x00"))
		match := true
		for _, t := range terms {
			if !strings.Contains(hay, t) {
				match = false
				break
			}
		}
		if match {
			out = append(out, it)
		}
	}
	return out
}

var accentFold = map[rune]rune{
	'á': 'a', 'à': 'a', 'â': 'a', 'ã': 'a', 'ä': 'a', 'å': 'a',
	'é': 'e', 'è': 'e', 'ê': 'e', 'ë': 'e',
	'í': 'i', 'ì': 'i', 'î': 'i', 'ï': 'i',
	'ó': 'o', 'ò': 'o', 'ô': 'o', 'õ': 'o', 'ö': 'o',
	'ú': 'u', 'ù': 'u', 'û': 'u', 'ü': 'u',
	'ç': 'c', 'ñ': 'n', 'ý': 'y', 'ÿ': 'y',
}

// fold converte para minúsculas e remove acentos comuns (latinos).
// Marcas combinantes (forma decomposta, NFD) também são descartadas.
func fold(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range strings.ToLower(s) {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		if m, ok := accentFold[r]; ok {
			r = m
		}
		b.WriteRune(r)
	}
	return b.String()
}

func (s *Server) handleThumb(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	id := q.Get("id")
	if id == "" {
		http.Error(w, "id obrigatório", http.StatusBadRequest)
		return
	}
	width := 240
	if v := q.Get("w"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			http.Error(w, "largura inválida", http.StatusBadRequest)
			return
		}
		width = min(max(n, 32), 1200)
	}
	png, err := s.backend.Thumb(id, width)
	if err != nil || len(png) == 0 {
		http.Error(w, "miniatura indisponível", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "private, max-age=60")
	_, _ = w.Write(png)
}

// noWriteDeadline tira o prazo de escrita da resposta. Imprimir pode demorar mais
// que o prazo do servidor (2 min); sem isto a etiqueta sai, mas a resposta não
// chega ao celular.
func noWriteDeadline(w http.ResponseWriter) {
	_ = http.NewResponseController(w).SetWriteDeadline(time.Time{}) // ignorado se o servidor não suportar
}

func (s *Server) handlePrint(w http.ResponseWriter, r *http.Request) {
	noWriteDeadline(w)
	if ct := r.Header.Get("Content-Type"); !strings.HasPrefix(strings.ToLower(ct), "application/json") {
		writeJSON(w, http.StatusUnsupportedMediaType, result{false, "Envie o pedido em JSON."})
		return
	}
	var req PrintRequest
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(&req); err != nil {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			writeJSON(w, http.StatusRequestEntityTooLarge, result{false, "Pedido grande demais."})
			return
		}
		writeJSON(w, http.StatusBadRequest, result{false, "Pedido inválido."})
		return
	}
	if msg := validatePrint(&req); msg != "" {
		writeJSON(w, http.StatusBadRequest, result{false, msg})
		return
	}
	release, ok := s.acquirePrint(r.Context())
	if !ok {
		writeBusy(w)
		return
	}
	defer release()
	if !s.takeLabels(req.Quantity) {
		s.writeLabelLimit(w, req.Quantity)
		return
	}
	msg, err := s.backend.Print(req)
	if err != nil {
		s.returnLabels(req.Quantity)
		writeJSON(w, http.StatusUnprocessableEntity, result{false, "Não foi possível imprimir: " + err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, result{true, msg})
}

func validatePrint(req *PrintRequest) string {
	req.ID = strings.TrimSpace(req.ID)
	switch {
	case req.ID == "":
		return "Escolha uma etiqueta."
	case req.Quantity < 1 || req.Quantity > maxQuantity:
		return fmt.Sprintf("A quantidade deve ser de 1 a %d.", maxQuantity)
	case req.SeqStart < 0:
		return "O número inicial não pode ser negativo."
	case req.SeqStart > MaxSeq-(req.Quantity-1):
		return fmt.Sprintf("A numeração passaria de %d dígitos. Use um número inicial menor.", maxSeqDigits)
	case req.SeqDigits < 0 || req.SeqDigits > maxSeqDigits:
		return fmt.Sprintf("Os dígitos devem ser de 0 a %d.", maxSeqDigits)
	case len(req.Vars) > maxVars:
		return "Variáveis demais."
	}
	work := 0
	for name, v := range req.Vars {
		if len(name) > maxVarName {
			return "Nome de variável grande demais."
		}
		if utf8.RuneCountInString(v) > maxVarValue {
			return fmt.Sprintf("O valor de “%s” passa de %d caracteres.", name, maxVarValue)
		}
		work += len(v)
	}
	if work*req.Quantity > maxVarWork {
		return "Os textos digitados são grandes demais para essa quantidade. Diminua a quantidade ou encurte os textos."
	}
	return ""
}

// writeBusy responde que outro pedido está imprimindo agora.
func writeBusy(w http.ResponseWriter) {
	w.Header().Set("Retry-After", "5")
	writeJSON(w, http.StatusServiceUnavailable, result{false,
		"A impressora está ocupada com outro pedido da rede. Tente de novo em alguns segundos."})
}

// writeLabelLimit responde que n etiquetas não cabem no limite por minuto agora.
func (s *Server) writeLabelLimit(w http.ResponseWriter, n int) {
	if n > labelBurst {
		writeJSON(w, http.StatusRequestEntityTooLarge, result{false,
			fmt.Sprintf("Pela rede saem no máximo %d etiquetas por pedido; este pede %d.", labelBurst, n)})
		return
	}
	wait := s.labelWait(n)
	w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(wait.Seconds()))))
	writeJSON(w, http.StatusTooManyRequests, result{false, fmt.Sprintf(
		"Muitas etiquetas em pouco tempo pela rede (o limite é %d por minuto). Aguarde %s e tente de novo.",
		labelsPerMinute, waitText(wait))})
}

var allowedUploadExt = map[string]bool{".zpl": true, ".txt": true, ".prn": true}

func (s *Server) handleUpload(w http.ResponseWriter, r *http.Request) {
	noWriteDeadline(w)
	// O arquivo é lido antes da vez de imprimir, para um envio lento não segurar a
	// impressora. Mas só alguns são lidos ao mesmo tempo (uploadSem): quem passar
	// disso recebe "ocupada", e a memória não cresce sem limite.
	select {
	case s.uploadSem <- struct{}{}:
		defer func() { <-s.uploadSem }()
	default:
		writeBusy(w)
		return
	}
	name, data, status, msg := readUpload(r)
	if msg != "" {
		writeJSON(w, status, result{false, msg})
		return
	}
	release, ok := s.acquirePrint(r.Context())
	if !ok {
		writeBusy(w)
		return
	}
	defer release()
	budget := s.labelBudget()
	if n := countXA(data); n > budget {
		s.writeLabelLimit(w, n)
		return
	}
	msg, labels, err := s.backend.PrintRaw(name, data, budget)
	if err != nil {
		var lim *LabelLimitError
		if errors.As(err, &lim) {
			s.writeLabelLimit(w, lim.Labels)
			return
		}
		writeJSON(w, http.StatusUnprocessableEntity, result{false, "Não foi possível imprimir: " + err.Error()})
		return
	}
	s.spendLabels(labels)
	writeJSON(w, http.StatusOK, result{true, msg})
}

// readUpload lê o campo "file" do envio multipart direto para a memória (sem
// arquivos temporários), respeitando maxUploadBytes. msg vazio = deu certo.
func readUpload(r *http.Request) (name string, data []byte, status int, msg string) {
	tooBig := fmt.Sprintf("Arquivo grande demais (máximo %d MB).", maxUploadBytes>>20)
	mr, err := r.MultipartReader()
	if err != nil {
		return "", nil, http.StatusBadRequest, "Envio inválido."
	}
	for {
		part, err := mr.NextPart()
		if err == io.EOF {
			return "", nil, http.StatusBadRequest, "Escolha um arquivo para enviar."
		}
		if err != nil {
			var mbe *http.MaxBytesError
			if errors.As(err, &mbe) {
				return "", nil, http.StatusRequestEntityTooLarge, tooBig
			}
			return "", nil, http.StatusBadRequest, "Envio inválido."
		}
		if part.FormName() != "file" {
			continue
		}
		name = path.Base(strings.ReplaceAll(part.FileName(), "\\", "/"))
		if !allowedUploadExt[strings.ToLower(path.Ext(name))] {
			return "", nil, http.StatusBadRequest, "Só são aceitos arquivos .zpl, .txt ou .prn."
		}
		data, err = io.ReadAll(io.LimitReader(part, maxUploadBytes+1))
		if err != nil {
			var mbe *http.MaxBytesError
			if errors.As(err, &mbe) {
				return "", nil, http.StatusRequestEntityTooLarge, tooBig
			}
			return "", nil, http.StatusBadRequest, "Não foi possível ler o arquivo."
		}
		if len(data) > maxUploadBytes {
			return "", nil, http.StatusRequestEntityTooLarge, tooBig
		}
		data = textoZPL(data)
		if countXA(data) == 0 {
			return "", nil, http.StatusBadRequest, "O arquivo não parece ser ZPL (falta ^XA)."
		}
		return name, data, 0, ""
	}
}

// textoZPL converte um arquivo UTF-16 com BOM (o Bloco de Notas salva assim) para
// UTF-8, que é o que a impressora espera. Outros arquivos ficam como estão.
func textoZPL(b []byte) []byte {
	var bigEndian bool
	switch {
	case bytes.HasPrefix(b, []byte{0xFF, 0xFE}):
	case bytes.HasPrefix(b, []byte{0xFE, 0xFF}):
		bigEndian = true
	default:
		return b
	}
	b = b[2:]
	u := make([]uint16, len(b)/2) // um byte sobrando no fim é ignorado
	for i := range u {
		if bigEndian {
			u[i] = uint16(b[2*i])<<8 | uint16(b[2*i+1])
		} else {
			u[i] = uint16(b[2*i+1])<<8 | uint16(b[2*i])
		}
	}
	return []byte(string(utf16.Decode(u)))
}

// countXA conta os ^XA (início de etiqueta), sem diferenciar maiúsculas.
func countXA(b []byte) int {
	n := 0
	for i := 0; i+2 < len(b); i++ {
		if b[i] == '^' && b[i+1]|0x20 == 'x' && b[i+2]|0x20 == 'a' {
			n++
		}
	}
	return n
}
