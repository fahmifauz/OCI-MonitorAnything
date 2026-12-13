package prober

import (
	"net"
	"testing"
)

func TestIsBlockedProbeIP(t *testing.T) {
	blocked := []string{"127.0.0.1", "::1", "10.0.0.5", "172.16.1.2", "192.168.1.1", "169.254.169.254", "0.0.0.0", "fd00::1"}
	for _, s := range blocked {
		if !isBlockedProbeIP(net.ParseIP(s)) {
			t.Errorf("%s must be blocked", s)
		}
	}
	allowed := []string{"1.1.1.1", "203.0.113.10", "2606:4700:4700::1111"}
	for _, s := range allowed {
		if isBlockedProbeIP(net.ParseIP(s)) {
			t.Errorf("%s must be allowed", s)
		}
	}
}
