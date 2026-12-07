package webhook

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"
)

var ErrInvalidWebhookURL = errors.New("invalid_webhook_url")

var nonPublicWebhookPrefixes = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("192.88.99.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("64:ff9b::/96"),
	netip.MustParsePrefix("64:ff9b:1::/48"),
	netip.MustParsePrefix("100::/64"),
	netip.MustParsePrefix("2001::/23"),
	netip.MustParsePrefix("2001:db8::/32"),
	netip.MustParsePrefix("2002::/16"),
}

type webhookIPResolver interface {
	LookupNetIP(context.Context, string, string) ([]netip.Addr, error)
}

func validateWebhookURL(raw string) error {
	parsed, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidWebhookURL, err)
	}
	if parsed.Scheme != "https" {
		return fmt.Errorf("%w: scheme must be https", ErrInvalidWebhookURL)
	}
	if parsed.Hostname() == "" || parsed.User != nil || parsed.Fragment != "" {
		return fmt.Errorf("%w: URL must have a host and cannot contain credentials or a fragment", ErrInvalidWebhookURL)
	}
	host := strings.TrimSuffix(strings.ToLower(parsed.Hostname()), ".")
	if strings.TrimSpace(host) != host ||
		host == "localhost" ||
		strings.HasSuffix(host, ".localhost") ||
		strings.HasSuffix(host, ".local") ||
		strings.HasSuffix(host, ".internal") ||
		strings.HasSuffix(host, ".lan") {
		return fmt.Errorf("%w: host is not publicly routable", ErrInvalidWebhookURL)
	}
	if address, err := netip.ParseAddr(host); err == nil && !isPublicWebhookIP(address) {
		return fmt.Errorf("%w: URL cannot target a non-public IP address", ErrInvalidWebhookURL)
	}
	return nil
}

func isPublicWebhookIP(address netip.Addr) bool {
	if !address.IsValid() {
		return false
	}
	address = address.Unmap()
	if address.Zone() != "" ||
		!address.IsGlobalUnicast() ||
		address.IsPrivate() ||
		address.IsLoopback() ||
		address.IsLinkLocalUnicast() ||
		address.IsLinkLocalMulticast() ||
		address.IsMulticast() ||
		address.IsUnspecified() {
		return false
	}
	for _, prefix := range nonPublicWebhookPrefixes {
		if prefix.Contains(address) {
			return false
		}
	}
	return true
}

func resolvePublicWebhookHost(ctx context.Context, host string, resolver webhookIPResolver) ([]netip.Addr, error) {
	if address, err := netip.ParseAddr(host); err == nil {
		if !isPublicWebhookIP(address) {
			return nil, fmt.Errorf("webhook destination is not public")
		}
		return []netip.Addr{address.Unmap()}, nil
	}

	addresses, err := resolver.LookupNetIP(ctx, "ip", host)
	if err != nil {
		return nil, fmt.Errorf("resolving webhook host: %w", err)
	}
	if len(addresses) == 0 {
		return nil, fmt.Errorf("webhook host resolved to no addresses")
	}
	for _, address := range addresses {
		if !isPublicWebhookIP(address) {
			return nil, fmt.Errorf("webhook host resolved to a non-public address")
		}
	}
	publicAddresses := make([]netip.Addr, 0, len(addresses))
	for _, address := range addresses {
		publicAddresses = append(publicAddresses, address.Unmap())
	}
	return publicAddresses, nil
}

func dialPublicWebhook(ctx context.Context, network, address string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return nil, fmt.Errorf("invalid webhook destination: %w", err)
	}
	addresses, err := resolvePublicWebhookHost(ctx, host, net.DefaultResolver)
	if err != nil {
		return nil, err
	}

	dialer := &net.Dialer{Timeout: 10 * time.Second}
	var lastErr error
	for _, resolved := range addresses {
		conn, dialErr := dialer.DialContext(ctx, network, net.JoinHostPort(resolved.String(), port))
		if dialErr == nil {
			return conn, nil
		}
		lastErr = dialErr
	}
	return nil, fmt.Errorf("connecting to webhook host: %w", lastErr)
}

func newWebhookHTTPClient() *http.Client {
	return &http.Client{
		Timeout: 10 * time.Second,
		Transport: &http.Transport{
			Proxy:       nil,
			DialContext: dialPublicWebhook,
		},
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}
