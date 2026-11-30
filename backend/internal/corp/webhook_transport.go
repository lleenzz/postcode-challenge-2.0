package corp

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"strings"
)

var blockedWebhookNetworks = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("192.88.99.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("2001::/23"),
	netip.MustParsePrefix("2001:db8::/32"),
	netip.MustParsePrefix("2002::/16"),
	netip.MustParsePrefix("3fff::/20"),
}

var globalWebhookIPv6 = netip.MustParsePrefix("2000::/3")

func publicWebhookIP(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsGlobalUnicast() || ip.IsPrivate() || (ip.Is6() && !globalWebhookIPv6.Contains(ip)) {
		return false
	}
	for _, prefix := range blockedWebhookNetworks {
		if prefix.Contains(ip) {
			return false
		}
	}
	return true
}

func webhookDialer(allowedHost string, resolve func(context.Context, string, string) ([]netip.Addr, error), dial func(context.Context, string, string) (net.Conn, error)) func(context.Context, string, string) (net.Conn, error) {
	return func(ctx context.Context, network, address string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(address)
		if err != nil || allowedHost == "" || !strings.EqualFold(host, allowedHost) {
			return nil, errors.New("webhook destination is not allowed")
		}
		addresses, err := resolve(ctx, "ip", host)
		if err != nil {
			return nil, err
		}
		for _, ip := range addresses {
			if !publicWebhookIP(ip) {
				return nil, errors.New("webhook destination resolved to a non-public address")
			}
		}
		var lastErr error = errors.New("webhook destination has no usable address")
		for _, ip := range addresses {
			// Dial the validated address directly. HTTP still performs TLS verification for the URL hostname.
			conn, err := dial(ctx, network, net.JoinHostPort(ip.Unmap().String(), port))
			if err == nil {
				return conn, nil
			}
			lastErr = err
		}
		return nil, lastErr
	}
}
