package corp

import (
	"context"
	"net"
	"net/http"
	"net/netip"
	"testing"
)

func TestWebhookDialerPinsPublicAddress(t *testing.T) {
	for _, tc := range []struct {
		name, host string
		ips        []string
		want       string
	}{
		{"public", "receiver.example", []string{"8.8.8.8"}, "8.8.8.8:443"},
		{"IPv6", "receiver.example", []string{"2606:4700:4700::1111"}, "[2606:4700:4700::1111]:443"},
		{"foreign host", "other.example", []string{"8.8.8.8"}, ""},
		{"mixed DNS response", "receiver.example", []string{"8.8.8.8", "::ffff:127.0.0.1"}, ""},
		{"link-local metadata", "receiver.example", []string{"169.254.169.254"}, ""},
		{"shared address space", "receiver.example", []string{"100.64.0.1"}, ""},
		{"NAT64", "receiver.example", []string{"64:ff9b::a00:1"}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var actual string
			dial := webhookDialer("receiver.example", func(_ context.Context, _, _ string) ([]netip.Addr, error) {
				var ips []netip.Addr
				for _, raw := range tc.ips {
					ips = append(ips, netip.MustParseAddr(raw))
				}
				return ips, nil
			}, func(_ context.Context, _, address string) (net.Conn, error) {
				actual = address
				return nil, nil
			})
			_, err := dial(t.Context(), "tcp", net.JoinHostPort(tc.host, "443"))
			if actual != tc.want || (err == nil) != (tc.want != "") {
				t.Fatalf("dialed %q, err %v, want address %q", actual, err, tc.want)
			}
		})
	}
}

func TestWebhookDeliverySignature(t *testing.T) {
	const secret, stamp, eventID = "fixture-secret", "1234567890", "company.1.invoice.2.paid"
	body := []byte(`{"status":"paid"}`)
	first, retry := make(http.Header), make(http.Header)
	setWebhookHeaders(first, secret, stamp, eventID, body)
	setWebhookHeaders(retry, secret, stamp, eventID, body)
	nonce := first.Get("X-Webhook-Nonce")
	if nonce == "" || nonce == retry.Get("X-Webhook-Nonce") || retry.Get("X-Webhook-ID") != eventID {
		t.Fatal("deliveries must share an event ID and use distinct nonces")
	}
	if first.Get("X-Webhook-Signature-V2") != signature(secret, stamp+"."+nonce+"."+eventID, body) {
		t.Fatal("delivery signature must authenticate the timestamp, nonce, event ID and body")
	}
	if first.Get("X-Webhook-Signature") != signature(secret, stamp, body) {
		t.Fatal("legacy signature changed")
	}
}
