package security

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"
	"time"
)

type URLGuard struct {
	blockPrivateNetworks bool
}

func NewURLGuard(blockPrivateNetworks bool) *URLGuard {
	return &URLGuard{blockPrivateNetworks: blockPrivateNetworks}
}

func (g *URLGuard) Validate(rawURL string) (*url.URL, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, errors.New("invalid url")
	}

	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return nil, errors.New("only http and https are allowed")
	}

	if u.Hostname() == "" {
		return nil, errors.New("url must include a hostname")
	}

	if !g.blockPrivateNetworks {
		return u, nil
	}

	if ip := net.ParseIP(u.Hostname()); ip != nil {
		if isPrivateOrLocalIP(ip) {
			return nil, fmt.Errorf("blocked url host: %s", u.Hostname())
		}
		return u, nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	addrs, err := net.DefaultResolver.LookupIPAddr(ctx, u.Hostname())
	if err != nil {
		return nil, errors.New("failed to resolve hostname")
	}
	if len(addrs) == 0 {
		return nil, errors.New("hostname did not resolve")
	}

	for _, addr := range addrs {
		if isPrivateOrLocalIP(addr.IP) {
			return nil, fmt.Errorf("blocked url host: %s", u.Hostname())
		}
	}

	return u, nil
}

func isPrivateOrLocalIP(ip net.IP) bool {
	if ip == nil {
		return true
	}
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified() {
		return true
	}
	if v4 := ip.To4(); v4 != nil {
		if v4[0] == 169 && v4[1] == 254 {
			return true
		}
	}
	return false
}
