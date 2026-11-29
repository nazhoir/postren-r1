// Package tenant resolves the active foundation from a request host. It never
// reads request bodies: the body is untrusted and must not choose a tenant.
package tenant

import (
	"fmt"
	"net"
	"strings"
)

var reserved = map[string]bool{"www": true, "api": true, "app": true, "admin": true}

// FromHost returns the leftmost subdomain of hostport as the foundation slug.
func FromHost(hostport string) (string, error) {
	host := hostport
	if h, _, err := net.SplitHostPort(hostport); err == nil {
		host = h
	}
	host = strings.TrimSuffix(host, ".")
	parts := strings.Split(host, ".")
	// *.localhost is a common local-development host with only two labels.
	if len(parts) == 2 && parts[1] == "localhost" {
		return parts[0], nil
	}
	if len(parts) < 3 || parts[0] == "" || reserved[strings.ToLower(parts[0])] {
		return "", fmt.Errorf("host %q has no tenant subdomain", hostport)
	}
	return parts[0], nil
}
