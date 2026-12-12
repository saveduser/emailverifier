package recordchecker

import (
	"context"
	"net"
	"sync/atomic"
)

// stubResolver is a deterministic Resolver used by tests.
type stubResolver struct {
	mxFn func(context.Context, string) ([]*net.MX, error)
	ipFn func(context.Context, string) ([]net.IP, error)

	mxCalls atomic.Int64
	ipCalls atomic.Int64
}

func (s *stubResolver) LookupMX(ctx context.Context, name string) ([]*net.MX, error) {
	s.mxCalls.Add(1)
	if s.mxFn != nil {
		return s.mxFn(ctx, name)
	}
	return nil, nil
}

func (s *stubResolver) LookupIP(ctx context.Context, _ string, host string) ([]net.IP, error) {
	s.ipCalls.Add(1)
	if s.ipFn != nil {
		return s.ipFn(ctx, host)
	}
	return nil, nil
}

func (s *stubResolver) calls() (mx, ip int) {
	return int(s.mxCalls.Load()), int(s.ipCalls.Load())
}

func mxRecords(hosts ...string) []*net.MX {
	records := make([]*net.MX, 0, len(hosts))
	for i, host := range hosts {
		records = append(records, &net.MX{Host: host, Pref: uint16(i)})
	}
	return records
}

func notFoundErr(name string) error {
	return &net.DNSError{Err: "no such host", Name: name, IsNotFound: true}
}

func temporaryErr(name string) error {
	return &net.DNSError{Err: "server misbehaving", Name: name, IsTemporary: true}
}

func timeoutErr(name string) error {
	return &net.DNSError{Err: "i/o timeout", Name: name, IsTimeout: true}
}

func permanentErr(name string) error {
	return &net.DNSError{Err: "query refused", Name: name}
}

// concurrencyTracker records the maximum number of simultaneous lookups.
type concurrencyTracker struct {
	current atomic.Int64
	max     atomic.Int64
}

func (c *concurrencyTracker) enter() {
	n := c.current.Add(1)
	for {
		old := c.max.Load()
		if n <= old || c.max.CompareAndSwap(old, n) {
			return
		}
	}
}

func (c *concurrencyTracker) leave() {
	c.current.Add(-1)
}
