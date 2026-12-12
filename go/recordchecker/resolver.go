package recordchecker

import (
	"context"
	"errors"
	"net"
)

// Resolver performs the DNS lookups needed for verification. Implementations
// must honor context cancellation and deadlines.
//
// netResolver uses the system resolver by default. Tests and advanced users can
// inject their own implementation through Options.Resolver.
type Resolver interface {
	LookupMX(ctx context.Context, name string) ([]*net.MX, error)
	LookupIP(ctx context.Context, network, host string) ([]net.IP, error)
}

type netResolver struct{}

func (netResolver) LookupMX(ctx context.Context, name string) ([]*net.MX, error) {
	return net.DefaultResolver.LookupMX(ctx, name)
}

func (netResolver) LookupIP(ctx context.Context, network, host string) ([]net.IP, error) {
	return net.DefaultResolver.LookupIP(ctx, network, host)
}

type dnsErrorKind int

const (
	dnsPermanent dnsErrorKind = iota
	dnsTemporary
	dnsTimeout
	dnsNotFound
)

// classifyDNSError maps a lookup error to a retry/classification bucket.
// Only temporary failures and timeouts should be retried.
func classifyDNSError(err error) dnsErrorKind {
	if err == nil {
		return dnsPermanent
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return dnsTimeout
	}

	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		switch {
		case dnsErr.IsNotFound:
			return dnsNotFound
		case dnsErr.IsTimeout:
			return dnsTimeout
		case dnsErr.IsTemporary:
			return dnsTemporary
		}
	}

	// net.Error covers resolvers that do not return *net.DNSError.
	var netErr net.Error
	if errors.As(err, &netErr) {
		switch {
		case netErr.Timeout():
			return dnsTimeout
		case netErr.Temporary():
			return dnsTemporary
		}
	}

	return dnsPermanent
}

func isRetryable(kind dnsErrorKind) bool {
	return kind == dnsTemporary || kind == dnsTimeout
}
