package server

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"net"
	"net/http"
	"time"
)

func hashPIN(pin string) [32]byte { return sha256.Sum256([]byte("oficinazpl-pin:" + pin)) }

func (s *Server) pinEnabled() bool {
	s.authMu.Lock()
	defer s.authMu.Unlock()
	return s.pinHash != nil
}

// authorized informa se a requisição pode acessar as áreas protegidas.
func (s *Server) authorized(r *http.Request) bool {
	s.authMu.Lock()
	defer s.authMu.Unlock()
	if s.pinHash == nil {
		return true
	}
	c, err := r.Cookie(sessionCookie)
	if err != nil || c.Value == "" {
		return false
	}
	exp, ok := s.sessions[c.Value]
	if !ok {
		return false
	}
	if s.now().After(exp) {
		delete(s.sessions, c.Value)
		return false
	}
	return true
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

type loginResult int

const (
	loginOK loginResult = iota
	loginWrong
	loginBlocked
)

// checkLogin valida o PIN aplicando o bloqueio por IP. Em caso de sucesso
// devolve um novo token de sessão. wait indica quanto falta do bloqueio.
func (s *Server) checkLogin(ip, pin string) (res loginResult, token string, wait time.Duration) {
	s.authMu.Lock()
	defer s.authMu.Unlock()
	now := s.now()
	s.purgeLocked(now)

	f := s.failures[ip]
	if f != nil && now.Before(f.blockedUntil) {
		return loginBlocked, "", f.blockedUntil.Sub(now)
	}
	if s.pinHash == nil {
		return loginOK, "", 0
	}
	got := hashPIN(pin)
	if subtle.ConstantTimeCompare(got[:], s.pinHash) != 1 {
		if f == nil {
			f = &failure{}
			s.failures[ip] = f
		}
		f.count++
		f.last = now
		if f.count >= maxFailures {
			f.count = 0
			f.blockedUntil = now.Add(lockoutDuration)
			return loginBlocked, "", lockoutDuration
		}
		return loginWrong, "", 0
	}
	delete(s.failures, ip)
	token = newToken()
	s.sessions[token] = now.Add(sessionTTL)
	return loginOK, token, 0
}

// purgeLocked remove sessões expiradas e registros de falha antigos.
func (s *Server) purgeLocked(now time.Time) {
	for k, exp := range s.sessions {
		if now.After(exp) {
			delete(s.sessions, k)
		}
	}
	for ip, f := range s.failures {
		if now.After(f.blockedUntil) && now.Sub(f.last) > 15*time.Minute {
			delete(s.failures, ip)
		}
	}
}

func newToken() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic("server: crypto/rand indisponível: " + err.Error())
	}
	return base64.RawURLEncoding.EncodeToString(b)
}
