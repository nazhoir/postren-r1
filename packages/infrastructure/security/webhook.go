package security

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"time"
)

var (
	// ErrInvalidWebhookURL indicates a webhook URL failed HTTPS or anti-SSRF checks.
	ErrInvalidWebhookURL = errors.New("security: invalid or disallowed webhook URL")
	// ErrWebhookRedirectBlocked is returned when a webhook target responds with a redirect.
	ErrWebhookRedirectBlocked = errors.New("security: webhook HTTP redirects are forbidden")
)

var blockedCIDRs = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),       // "this" network
	netip.MustParsePrefix("100.64.0.0/10"),   // CGNAT (RFC 6598)
	netip.MustParsePrefix("169.254.0.0/16"),  // IPv4 link-local & cloud metadata
	netip.MustParsePrefix("192.0.0.0/24"),    // IETF protocol assignments
	netip.MustParsePrefix("192.0.2.0/24"),    // TEST-NET-1
	netip.MustParsePrefix("198.18.0.0/15"),   // benchmarking
	netip.MustParsePrefix("198.51.100.0/24"), // TEST-NET-2
	netip.MustParsePrefix("203.0.113.0/24"),  // TEST-NET-3
	netip.MustParsePrefix("240.0.0.0/4"),     // reserved / broadcast
	netip.MustParsePrefix("64:ff9b::/96"),    // NAT64
	netip.MustParsePrefix("100::/64"),        // IPv6 discard
	netip.MustParsePrefix("fd00:ec2::254/128"),
}

// isBlockedAddr reports whether addr targets loopback, private, link-local,
// CGNAT, multicast, unspecified, or cloud metadata address space.
func isBlockedAddr(addr netip.Addr) bool {
	if !addr.IsValid() {
		return true
	}
	addr = addr.Unmap()
	if addr.IsLoopback() ||
		addr.IsPrivate() ||
		addr.IsLinkLocalUnicast() ||
		addr.IsLinkLocalMulticast() ||
		addr.IsInterfaceLocalMulticast() ||
		addr.IsMulticast() ||
		addr.IsUnspecified() {
		return true
	}
	for _, prefix := range blockedCIDRs {
		if prefix.Contains(addr) {
			return true
		}
	}
	return false
}

func isDisallowedHost(host string) bool {
	h := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(host), "."))
	if h == "" {
		return true
	}
	if h == "localhost" ||
		strings.HasSuffix(h, ".localhost") ||
		strings.HasSuffix(h, ".local") ||
		strings.HasSuffix(h, ".internal") {
		return true
	}
	return false
}

// ValidateWebhookURL enforces HTTPS-only public webhook destinations,
// rejecting credentials in URLs, localhost/internal names, and all non-public IP literals.
func ValidateWebhookURL(rawURL string) error {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return fmt.Errorf("%w: URL is required", ErrInvalidWebhookURL)
	}
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidWebhookURL, err)
	}
	if !strings.EqualFold(parsed.Scheme, "https") {
		return fmt.Errorf("%w: scheme must be https", ErrInvalidWebhookURL)
	}
	if parsed.User != nil {
		return fmt.Errorf("%w: credentials in URL are forbidden", ErrInvalidWebhookURL)
	}
	host := parsed.Hostname()
	if isDisallowedHost(host) {
		return fmt.Errorf("%w: host %q is disallowed", ErrInvalidWebhookURL, host)
	}
	if addr, err := netip.ParseAddr(host); err == nil {
		if isBlockedAddr(addr) {
			return fmt.Errorf("%w: IP address %s is not public", ErrInvalidWebhookURL, addr)
		}
	}
	return nil
}

// ValidateWebhookURLWithLookup runs ValidateWebhookURL and additionally resolves
// DNS via lookup, rejecting any target that resolves to a non-public IP.
func ValidateWebhookURLWithLookup(ctx context.Context, rawURL string, lookup func(ctx context.Context, network, host string) ([]netip.Addr, error)) error {
	if err := ValidateWebhookURL(rawURL); err != nil {
		return err
	}
	parsed, _ := url.Parse(strings.TrimSpace(rawURL))
	host := parsed.Hostname()
	if _, err := netip.ParseAddr(host); err == nil {
		return nil
	}
	if lookup == nil {
		lookup = net.DefaultResolver.LookupNetIP
	}
	addrs, err := lookup(ctx, "ip", host)
	if err != nil || len(addrs) == 0 {
		return fmt.Errorf("%w: DNS lookup failed for %q", ErrInvalidWebhookURL, host)
	}
	for _, addr := range addrs {
		if isBlockedAddr(addr) {
			return fmt.Errorf("%w: host %q resolved to non-public IP %s", ErrInvalidWebhookURL, host, addr)
		}
	}
	return nil
}

// NewSafeHTTPClient builds an HTTP client hardened against SSRF and DNS rebinding:
// it resolves DNS inside DialContext, rejects all loopback/private/link-local/
// CGNAT/metadata IPs before dialing the validated IP literal directly, and disables redirects.
func NewSafeHTTPClient(timeout time.Duration) *http.Client {
	return newSafeHTTPClientWithLookup(timeout, net.DefaultResolver.LookupNetIP)
}

func newSafeHTTPClientWithLookup(timeout time.Duration, lookup func(ctx context.Context, network, host string) ([]netip.Addr, error)) *http.Client {
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	dialer := &net.Dialer{
		Timeout:   5 * time.Second,
		KeepAlive: 30 * time.Second,
	}
	transport := &http.Transport{
		Proxy:                 nil, // never bypass DialContext SSRF checks via env proxy
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          10,
		IdleConnTimeout:       30 * time.Second,
		TLSHandshakeTimeout:   5 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(address)
			if err != nil {
				return nil, fmt.Errorf("%w: %v", ErrInvalidWebhookURL, err)
			}
			if isDisallowedHost(host) {
				return nil, fmt.Errorf("%w: host %q is disallowed", ErrInvalidWebhookURL, host)
			}
			var addrs []netip.Addr
			if ip, err := netip.ParseAddr(host); err == nil {
				addrs = []netip.Addr{ip}
			} else {
				addrs, err = lookup(ctx, "ip", host)
				if err != nil || len(addrs) == 0 {
					return nil, fmt.Errorf("%w: DNS resolution failed for %q", ErrInvalidWebhookURL, host)
				}
			}
			for _, addr := range addrs {
				if isBlockedAddr(addr) {
					return nil, fmt.Errorf("%w: blocked destination IP %s", ErrInvalidWebhookURL, addr)
				}
			}
			// Dial the validated IP literal directly to prevent DNS rebinding TOCTOU.
			var lastErr error
			for _, addr := range addrs {
				conn, err := dialer.DialContext(ctx, network, net.JoinHostPort(addr.Unmap().String(), port))
				if err == nil {
					return conn, nil
				}
				lastErr = err
			}
			return nil, lastErr
		},
	}
	return &http.Client{
		Timeout:   timeout,
		Transport: transport,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return ErrWebhookRedirectBlocked
		},
	}
}

// TenantWebhookSigner derives a distinct signing key per tenant from one
// master secret (PL-049). The master is never stored in the database.
type TenantWebhookSigner struct {
	master []byte
}

func NewTenantWebhookSigner(master string) (*TenantWebhookSigner, error) {
	if len(master) < 16 {
		return nil, errors.New("security: WEBHOOK_MASTER_SECRET must be at least 16 bytes")
	}
	return &TenantWebhookSigner{master: []byte(master)}, nil
}

// Secret returns the base64 raw-URL key for one tenant and version.
func (s *TenantWebhookSigner) Secret(foundationID string, version int) string {
	mac := hmac.New(sha256.New, s.master)
	_, _ = mac.Write([]byte(foundationID))
	_, _ = mac.Write([]byte(":"))
	_, _ = mac.Write([]byte(strconv.Itoa(version)))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func (s *TenantWebhookSigner) Sign(foundationID string, version int, body []byte, timestamp int64, nonce string) string {
	mac := hmac.New(sha256.New, []byte(s.Secret(foundationID, version)))
	_, _ = mac.Write([]byte(strconv.FormatInt(timestamp, 10)))
	_, _ = mac.Write([]byte("."))
	_, _ = mac.Write([]byte(nonce))
	_, _ = mac.Write([]byte("."))
	_, _ = mac.Write(body)
	return base64.RawStdEncoding.EncodeToString(mac.Sum(nil))
}

// Verify accepts any of the supplied versions in constant time and rejects
// timestamps outside the tolerance.
func (s *TenantWebhookSigner) Verify(foundationID string, versions []int, body []byte, timestamp int64, nonce, signature string, now time.Time, tolerance time.Duration) error {
	delta := now.Sub(time.Unix(timestamp, 0))
	if delta < -tolerance || delta > tolerance {
		return errors.New("webhook timestamp outside tolerance")
	}
	for _, version := range versions {
		want := s.Sign(foundationID, version, body, timestamp, nonce)
		if hmac.Equal([]byte(want), []byte(signature)) {
			return nil
		}
	}
	return fmt.Errorf("webhook signature mismatch")
}
