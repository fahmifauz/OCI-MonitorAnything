package prober

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"oci-monitor-anything/internal/protocol"
	"oci-monitor-anything/internal/store"
)

type Prober struct {
	store  *store.Store
	client *http.Client
	mu     sync.Mutex
	onDone func([]protocol.ProbeView)
}

// allowPrivateProbes reports whether probes may target private/loopback
// addresses. Default off: a probe URL must not become an SSRF lever into
// cloud metadata (169.254.169.254) or LAN services. Set
// ALLOW_PRIVATE_PROBES=1 only if you intentionally probe internal hosts.
func allowPrivateProbes() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("ALLOW_PRIVATE_PROBES"))) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}

func isBlockedProbeIP(ip net.IP) bool {
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() || ip.IsUnspecified()
}

// guardedDialContext resolves the host itself, rejects blocked addresses,
// and dials the validated IP directly so DNS rebinding between check and
// connect cannot swap in a private address. Redirects go through the same
// dialer, so they are covered too.
func guardedDialContext(ctx context.Context, network, addr string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, err
	}
	dialer := &net.Dialer{Timeout: 8 * time.Second}
	if allowPrivateProbes() {
		return dialer.DialContext(ctx, network, addr)
	}
	ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, err
	}
	var lastErr error
	for _, ipa := range ips {
		if isBlockedProbeIP(ipa.IP) {
			lastErr = fmt.Errorf("probe target %s resolves to blocked address %s", host, ipa.IP)
			continue
		}
		conn, err := dialer.DialContext(ctx, network, net.JoinHostPort(ipa.IP.String(), port))
		if err == nil {
			return conn, nil
		}
		lastErr = err
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("probe target %s did not resolve", host)
	}
	return nil, lastErr
}

func New(st *store.Store, onDone func([]protocol.ProbeView)) *Prober {
	tr := &http.Transport{
		DialContext: guardedDialContext,
		TLSClientConfig: &tls.Config{
			MinVersion: tls.VersionTLS12,
		},
		DisableKeepAlives:     true,
		TLSHandshakeTimeout:   8 * time.Second,
		ResponseHeaderTimeout: 10 * time.Second,
	}
	return &Prober{
		store: st,
		client: &http.Client{
			Transport: tr,
			Timeout:   12 * time.Second,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 3 {
					return http.ErrUseLastResponse
				}
				return nil
			},
		},
		onDone: onDone,
	}
}

// DefaultProbes returns initial probes from explicit config, or a single self-health probe when PORTAL_URL is set.
func DefaultProbes(portalURL string, configured []protocol.ProbeConfig) []protocol.ProbeConfig {
	if len(configured) > 0 {
		return configured
	}
	if portalURL != "" && (len(portalURL) > 8) {
		return []protocol.ProbeConfig{
			{Name: "OCI-MonitorAnything", URL: portalURL + "/api/healthz", NodeHint: "", Category: "ops", Enabled: true},
		}
	}
	return nil
}

func (p *Prober) Start(ctx context.Context, interval time.Duration) {
	go func() {
		time.Sleep(3 * time.Second)
		p.RunOnce(ctx)
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				p.RunOnce(ctx)
			}
		}
	}()
}

func (p *Prober) RunOnce(ctx context.Context) ([]protocol.ProbeView, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	probes, err := p.store.ListProbes()
	if err != nil {
		return nil, err
	}
	var wg sync.WaitGroup
	sem := make(chan struct{}, 6)
	for _, cfg := range probes {
		if !cfg.Enabled {
			continue
		}
		wg.Add(1)
		go func(c protocol.ProbeConfig) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			res := p.checkOne(ctx, c)
			_ = p.store.InsertProbeResult(res)
		}(cfg)
	}
	wg.Wait()

	views, err := p.store.ListProbeViews()
	if err == nil && p.onDone != nil {
		p.onDone(views)
	}
	return views, err
}

func tlsVersionName(v uint16) string {
	switch v {
	case tls.VersionTLS13:
		return "TLS 1.3"
	case tls.VersionTLS12:
		return "TLS 1.2"
	case tls.VersionTLS11:
		return "TLS 1.1"
	default:
		return "TLS"
	}
}

func (p *Prober) checkOne(ctx context.Context, cfg protocol.ProbeConfig) protocol.ProbeResult {
	now := time.Now()
	res := protocol.ProbeResult{
		ProbeID: cfg.ID,
		TS:      now.Unix(),
	}
	reqCtx, cancel := context.WithTimeout(ctx, 11*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, cfg.URL, nil)
	if err != nil {
		res.Error = err.Error()
		return res
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux aarch64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36 OCI-MonitorAnything/1.0")
	req.Header.Set("Accept", "text/html,application/json,*/*;q=0.8")

	resp, err := p.client.Do(req)
	res.TTFBMs = time.Since(now).Milliseconds()
	if err != nil {
		res.Error = fmt.Sprintf("%v", err)
		return res
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))

	res.StatusCode = resp.StatusCode
	// Consider 2xx, 3xx, 401 (auth-protected), and 404 on webhook-only endpoints healthy
	res.OK = (resp.StatusCode >= 200 && resp.StatusCode < 400) ||
		resp.StatusCode == 401 ||
		(cfg.Category == "webhook" && resp.StatusCode == 404)
	if !res.OK {
		res.Error = fmt.Sprintf("HTTP %d", resp.StatusCode)
	}

	if resp.TLS != nil {
		res.TLSVersion = tlsVersionName(resp.TLS.Version)
		if len(resp.TLS.PeerCertificates) > 0 {
			cert := resp.TLS.PeerCertificates[0]
			days := int(time.Until(cert.NotAfter).Hours() / 24)
			res.SSLDaysLeft = &days
			if cert.Issuer.CommonName != "" {
				res.SSLIssuer = cert.Issuer.CommonName
			} else if len(cert.Issuer.Organization) > 0 {
				res.SSLIssuer = cert.Issuer.Organization[0]
			}
		}
	}
	return res
}
