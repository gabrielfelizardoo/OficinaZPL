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
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"
	"unicode"
)

//go:embed static/index.html static/login.html static/app.js static/style.css
var staticFS embed.FS

var loginTmpl = template.Must(template.ParseFS(staticFS, "static/login.html"))

// Apenas estes arquivos podem ser servidos em /static/ (sem listagem de diretório).
var staticFiles = map[string]string{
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

// secure aplica cabeçalhos de segurança, limite de corpo e verificação de origem.
func (s *Server) secure(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Content-Security-Policy", csp)
		h.Set("X-Frame-Options", "DENY")
		// same-origin: nenhum Referer vai para outros sites, mas o navegador
		// mantém o Origin real nos POSTs de formulário para o próprio servidor.
		// Com no-referrer, o formulário de PIN chegava com "Origin: null" e era
		// recusado pela verificação abaixo.
		h.Set("Referrer-Policy", "same-origin")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		h.Set("Cache-Control", "no-store")
		if r.Body != nil {
			r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
		}
		// Contra CSRF: requisições que alteram estado precisam vir da própria página.
		if r.Method != http.MethodGet && r.Method != http.MethodHead && !sameOrigin(r) {
			writeJSON(w, http.StatusForbidden, result{OK: false, Message: "Origem da requisição não permitida."})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func sameOrigin(r *http.Request) bool {
	// Navegadores enviam Origin em POSTs entre sites; sem Origin (clientes
	// não-navegador), recorremos ao Referer, se houver.
	src := r.Header.Get("Origin")
	if src == "" {
		src = r.Header.Get("Referer")
		if src == "" {
			return true
		}
	}
	// "null" vem de iframes com sandbox, páginas data:/file: ou de qualquer
	// página com Referrer-Policy no-referrer (inclusive de outro site): não dá
	// para saber a origem, então é recusado.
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
	if !s.pinEnabled() {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	if err := r.ParseForm(); err != nil {
		s.renderLogin(w, http.StatusBadRequest, "Requisição inválida.")
		return
	}
	res, token, wait := s.checkLogin(clientIP(r), strings.TrimSpace(r.PostForm.Get("pin")))
	switch res {
	case loginBlocked:
		secs := int(math.Ceil(wait.Seconds()))
		w.Header().Set("Retry-After", strconv.Itoa(secs))
		s.renderLogin(w, http.StatusTooManyRequests,
			fmt.Sprintf("Muitas tentativas erradas. Aguarde %d segundos e tente de novo.", secs))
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
		"pin":     s.pinEnabled(),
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

func (s *Server) handlePrint(w http.ResponseWriter, r *http.Request) {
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
	msg, err := s.backend.Print(req)
	if err != nil {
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
	case req.SeqDigits < 0 || req.SeqDigits > maxSeqDigits:
		return fmt.Sprintf("Os dígitos devem ser de 0 a %d.", maxSeqDigits)
	case len(req.Vars) > 200:
		return "Variáveis demais."
	}
	return ""
}

var allowedUploadExt = map[string]bool{".zpl": true, ".txt": true, ".prn": true}

func (s *Server) handleUpload(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(maxBodyBytes); err != nil {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			writeJSON(w, http.StatusRequestEntityTooLarge, result{false, "Arquivo grande demais (máximo 20 MB)."})
			return
		}
		writeJSON(w, http.StatusBadRequest, result{false, "Envio inválido."})
		return
	}
	defer func() { _ = r.MultipartForm.RemoveAll() }()
	f, hdr, err := r.FormFile("file")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, result{false, "Escolha um arquivo para enviar."})
		return
	}
	defer f.Close()

	name := path.Base(strings.ReplaceAll(hdr.Filename, "\\", "/"))
	if !allowedUploadExt[strings.ToLower(path.Ext(name))] {
		writeJSON(w, http.StatusBadRequest, result{false, "Só são aceitos arquivos .zpl, .txt ou .prn."})
		return
	}
	data, err := io.ReadAll(io.LimitReader(f, maxBodyBytes+1))
	if err != nil || len(data) > maxBodyBytes {
		writeJSON(w, http.StatusBadRequest, result{false, "Não foi possível ler o arquivo."})
		return
	}
	if !bytes.Contains(bytes.ToUpper(data), []byte("^XA")) {
		writeJSON(w, http.StatusBadRequest, result{false, "O arquivo não parece ser ZPL (falta ^XA)."})
		return
	}
	msg, err := s.backend.PrintRaw(name, data)
	if err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, result{false, "Não foi possível imprimir: " + err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, result{true, msg})
}
