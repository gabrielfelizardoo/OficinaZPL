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

// authorized informa se a requisição pode acessar as áreas protegidas: precisa
// de uma sessão válida, aberta pelo mesmo IP. Sem PIN definido ninguém entra.
func (s *Server) authorized(r *http.Request) bool {
	c, err := r.Cookie(sessionCookie)
	if err != nil || c.Value == "" {
		return false
	}
	s.authMu.Lock()
	defer s.authMu.Unlock()
	if s.pinHash == nil {
		return false
	}
	sess, ok := s.sessions[c.Value]
	if !ok {
		return false
	}
	if !s.now().Before(sess.exp) {
		delete(s.sessions, c.Value)
		return false
	}
	return sess.ip == clientIP(r)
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
	loginOK      loginResult = iota
	loginWrong               // PIN errado
	loginBlocked             // este IP errou demais e está esperando
	loginPaused              // erros demais na rede toda: login pausado para todos
)

// checkLogin valida o PIN aplicando o bloqueio por IP (progressivo) e o limite
// geral da rede. Em caso de sucesso devolve um novo token de sessão, preso ao IP.
// wait indica quanto falta do bloqueio.
func (s *Server) checkLogin(ip, pin string) (res loginResult, token string, wait time.Duration) {
	s.authMu.Lock()
	defer s.authMu.Unlock()
	now := s.now()
	s.purgeLocked(now)

	if now.Before(s.pausedUntil) {
		return loginPaused, "", s.pausedUntil.Sub(now)
	}
	f := s.failures[ip]
	if f != nil && now.Before(f.blockedUntil) {
		return loginBlocked, "", f.blockedUntil.Sub(now)
	}
	got := hashPIN(pin)
	if s.pinHash == nil || subtle.ConstantTimeCompare(got[:], s.pinHash) != 1 {
		if f == nil {
			f = &failure{}
			s.failures[ip] = f
		}
		f.count++
		f.last = now
		s.recentFails = append(s.recentFails, now)
		if len(s.recentFails) >= globalMaxFailures {
			s.recentFails = s.recentFails[:0]
			s.pausedUntil = now.Add(globalLockout)
			return loginPaused, "", globalLockout
		}
		if f.count >= maxFailures {
			d := lockoutMax
			if f.lockouts < 10 {
				d = min(lockoutMax, lockoutBase<<f.lockouts)
			}
			f.count = 0
			f.lockouts++
			f.blockedUntil = now.Add(d)
			return loginBlocked, "", d
		}
		return loginWrong, "", 0
	}
	delete(s.failures, ip)
	token = newToken()
	s.addSessionLocked(token, ip, now)
	return loginOK, token, 0
}

// addSessionLocked guarda a sessão; passando do máximo, descarta a que vence primeiro.
func (s *Server) addSessionLocked(token, ip string, now time.Time) {
	for len(s.sessions) >= maxSessions {
		var oldest string
		var exp time.Time
		for k, v := range s.sessions {
			if oldest == "" || v.exp.Before(exp) {
				oldest, exp = k, v.exp
			}
		}
		delete(s.sessions, oldest)
	}
	s.sessions[token] = session{ip: ip, exp: now.Add(sessionTTL)}
}

// purgeLocked remove sessões expiradas, históricos de erro antigos e erros que
// já saíram da janela do limite geral.
func (s *Server) purgeLocked(now time.Time) {
	for k, sess := range s.sessions {
		if !now.Before(sess.exp) {
			delete(s.sessions, k)
		}
	}
	for ip, f := range s.failures {
		if now.After(f.blockedUntil) && now.Sub(f.last) > failureMemory {
			delete(s.failures, ip)
		}
	}
	i := 0
	for i < len(s.recentFails) && now.Sub(s.recentFails[i]) > globalWindow {
		i++
	}
	s.recentFails = s.recentFails[i:]
}

func newToken() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic("server: crypto/rand indisponível: " + err.Error())
	}
	return base64.RawURLEncoding.EncodeToString(b)
}
