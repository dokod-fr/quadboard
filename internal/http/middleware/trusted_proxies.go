package middleware

import (
	"fmt"
	"net/netip"
	"strings"
)

// TrustedProxies lists the reverse proxies allowed to send identity headers.
// The zero value trusts nobody.
type TrustedProxies []netip.Prefix

// ParseTrustedProxies accepts IP addresses ("10.0.0.2") and CIDRs ("10.0.0.0/24").
func ParseTrustedProxies(entries []string) (TrustedProxies, error) {
	proxies := make(TrustedProxies, 0, len(entries))

	for _, entry := range entries {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}

		if strings.Contains(entry, "/") {
			prefix, err := netip.ParsePrefix(entry)
			if err != nil {
				return nil, fmt.Errorf("invalid trusted proxy %q: %w", entry, err)
			}
			proxies = append(proxies, prefix.Masked())
			continue
		}

		addr, err := netip.ParseAddr(entry)
		if err != nil {
			return nil, fmt.Errorf("invalid trusted proxy %q: %w", entry, err)
		}
		addr = addr.Unmap()
		proxies = append(proxies, netip.PrefixFrom(addr, addr.BitLen()))
	}

	return proxies, nil
}

// Contains reports whether remoteAddr ("ip:port", as in http.Request.RemoteAddr)
// belongs to a trusted proxy. Forwarded headers are deliberately not considered:
// only the direct peer of the TCP connection counts.
func (t TrustedProxies) Contains(remoteAddr string) bool {
	if len(t) == 0 {
		return false
	}

	addrPort, err := netip.ParseAddrPort(remoteAddr)
	if err != nil {
		return false
	}
	addr := addrPort.Addr().Unmap()

	for _, prefix := range t {
		if prefix.Contains(addr) {
			return true
		}
	}

	return false
}
