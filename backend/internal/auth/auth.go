package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"oci-monitor-anything/internal/store"
)

const CookieName = "oci_noc_session"

type Manager struct {
	username     string
	password     string
	cookieSecure bool
	sessionTTL   time.Duration
	store        *store.Store

	mu       sync.Mutex
	attempts map[string][]time.Time
}

func NewManager(st *store.Store, username, password string, cookieSecure bool) *Manager {
	return &Manager{
		username:     username,
		password:     password,
		cookieSecure: cookieSecure,
		sessionTTL:   7 * 24 * time.Hour,
		store:        st,
		attempts:     make(map[string][]time.Time),
	}
}

// ClientIP returns the client address used for rate limiting and audit logs.
//
// Forwarded headers (CF-Connecting-IP, X-Forwarded-For, X-Real-IP) are only
// trusted when the immediate peer is loopback/private/link-local, i.e. a
// local reverse proxy or tunnel, or when TRUST_PROXY_HEADERS=1 is set
// explicitly. Otherwise any direct client could spoof a fresh IP per login
// attempt and defeat the rate limit.
func ClientIP(r *http.Request) string {
	remote := r.RemoteAddr
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		remote = host
	}
	if trustForwardedHeaders(remote) {
		if cf := strings.TrimSpace(r.Header.Get("CF-Connecting-IP")); cf != "" {
			return cf
		}
		if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
			parts := strings.Split(xff, ",")
			return strings.TrimSpace(parts[0])
		}
		if xri := strings.TrimSpace(r.Header.Get("X-Real-IP")); xri != "" {
			return xri
		}
	}
	return remote
}

func trustForwardedHeaders(remote string) bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("TRUST_PROXY_HEADERS"))) {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	}
	ip := net.ParseIP(strings.TrimSpace(remote))
	if ip == nil {
		return false
	}
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast()
}

func (m *Manager) CheckRateLimit(ip string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	cutoff := now.Add(-5 * time.Minute)
	recent := m.attempts[ip][:0]
	for _, ts := range m.attempts[ip] {
		if ts.After(cutoff) {
			recent = append(recent, ts)
		}
	}
	if len(recent) == 0 {
		delete(m.attempts, ip)
	} else {
		m.attempts[ip] = recent
	}
	// Bound memory: sweep expired entries when many distinct IPs show up.
	if len(m.attempts) > 1024 {
		for other, stamps := range m.attempts {
			kept := stamps[:0]
			for _, ts := range stamps {
				if ts.After(cutoff) {
					kept = append(kept, ts)
				}
			}
			if len(kept) == 0 {
				delete(m.attempts, other)
			} else {
				m.attempts[other] = kept
			}
		}
	}
	return len(recent) < 12
}

func (m *Manager) RecordFailure(ip string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.attempts[ip] = append(m.attempts[ip], time.Now())
}

func (m *Manager) VerifyCredentials(user, pass string) bool {
	uOK := subtle.ConstantTimeCompare([]byte(user), []byte(m.username)) == 1
	pOK := subtle.ConstantTimeCompare([]byte(pass), []byte(m.password)) == 1
	return uOK && pOK
}

func (m *Manager) IssueSession(w http.ResponseWriter, r *http.Request, user string) (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	token := hex.EncodeToString(buf)
	exp := time.Now().Add(m.sessionTTL)
	if err := m.store.CreateSession(token, user, ClientIP(r), r.UserAgent(), exp.Unix()); err != nil {
		return "", err
	}
	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    token,
		Path:     "/",
		Expires:  exp,
		MaxAge:   int(m.sessionTTL.Seconds()),
		HttpOnly: true,
		Secure:   m.cookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
	return token, nil
}

func (m *Manager) ClearSession(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(CookieName); err == nil && c.Value != "" {
		_ = m.store.DeleteSession(c.Value)
	}
	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   m.cookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}

func (m *Manager) CurrentUser(r *http.Request) (string, bool) {
	c, err := r.Cookie(CookieName)
	if err != nil || c.Value == "" {
		return "", false
	}
	return m.store.ValidateSession(c.Value)
}
