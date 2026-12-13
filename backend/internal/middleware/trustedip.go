package middleware

import (
	"fmt"
	"net"
	"net/http"
	"strings"

	kitmw "github.com/nayanjaiswal1/kit/middleware"
)

func TrustedClientIPHeader(header string, trustedCIDRs []string) (func(http.Handler) http.Handler, error) {
	header = strings.TrimSpace(header)
	if header == "" {
		return func(next http.Handler) http.Handler { return next }, nil
	}
	trusted := make([]*net.IPNet, 0, len(trustedCIDRs))
	for _, c := range trustedCIDRs {
		_, n, err := net.ParseCIDR(strings.TrimSpace(c))
		if err != nil {
			return nil, fmt.Errorf("middleware: trusted proxy CIDR %q: %w", c, err)
		}
		trusted = append(trusted, n)
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if peer := net.ParseIP(kitmw.ClientIP(r)); peer != nil && containsIP(trusted, peer) {
				if ip := net.ParseIP(strings.TrimSpace(r.Header.Get(header))); ip != nil {
					r.RemoteAddr = ip.String()
				}
			}
			next.ServeHTTP(w, r)
		})
	}, nil
}

func containsIP(nets []*net.IPNet, ip net.IP) bool {
	for _, n := range nets {
		if n.Contains(ip) {
			return true
		}
	}
	return false
}
