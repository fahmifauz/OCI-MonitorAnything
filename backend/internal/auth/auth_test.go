package auth

import (
	"net/http"
	"testing"
)

func req(remote string, headers map[string]string) *http.Request {
	r, _ := http.NewRequest(http.MethodPost, "http://hub/api/auth/login", nil)
	r.RemoteAddr = remote
	for k, v := range headers {
		r.Header.Set(k, v)
	}
	return r
}

func TestClientIPIgnoresSpoofedForwardedHeadersFromPublicPeer(t *testing.T) {
	t.Setenv("TRUST_PROXY_HEADERS", "")
	r := req("203.0.113.9:5555", map[string]string{"X-Forwarded-For": "198.51.100.1"})
	if got := ClientIP(r); got != "203.0.113.9" {
		t.Fatalf("public peer must not spoof client IP, got %s", got)
	}
}

func TestClientIPTrustsForwardedHeadersFromLoopbackProxy(t *testing.T) {
	t.Setenv("TRUST_PROXY_HEADERS", "")
	r := req("127.0.0.1:5555", map[string]string{"X-Forwarded-For": "198.51.100.1, 10.0.0.2"})
	if got := ClientIP(r); got != "198.51.100.1" {
		t.Fatalf("loopback proxy forwarded IP expected, got %s", got)
	}
}

func TestClientIPTrustProxyEnvOverride(t *testing.T) {
	t.Setenv("TRUST_PROXY_HEADERS", "1")
	r := req("203.0.113.9:5555", map[string]string{"CF-Connecting-IP": "198.51.100.7"})
	if got := ClientIP(r); got != "198.51.100.7" {
		t.Fatalf("explicit trust override expected, got %s", got)
	}
	t.Setenv("TRUST_PROXY_HEADERS", "0")
	r = req("127.0.0.1:5555", map[string]string{"X-Real-IP": "198.51.100.8"})
	if got := ClientIP(r); got != "127.0.0.1" {
		t.Fatalf("explicit distrust must win over loopback, got %s", got)
	}
}
