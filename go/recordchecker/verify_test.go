package recordchecker

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"

	"github.com/saveduser/emailverifier/go/spamfilter"
)

func testOptions(r Resolver, maxRetries int) Options {
	opts := DefaultOptions()
	opts.Resolver = r
	opts.Workers = 4
	opts.Timeout = 50 * time.Millisecond
	opts.RetryDelay = time.Millisecond
	opts.MaxRetries = maxRetries
	return opts
}

func TestVerifyContextSyntaxInvalid(t *testing.T) {
	resolver := &stubResolver{}
	res, err := VerifyContext(context.Background(), "not-an-email", testOptions(resolver, 0))

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Status != StatusInvalidSyntax {
		t.Fatalf("status = %q, want %q", res.Status, StatusInvalidSyntax)
	}
	if res.IsSyntaxValid || res.IsValid {
		t.Fatalf("expected invalid syntax, got %+v", res)
	}
	if mx, _ := resolver.calls(); mx != 0 {
		t.Fatalf("resolver called %d times for invalid syntax", mx)
	}
}

func TestVerifyContextDNS(t *testing.T) {
	tests := []struct {
		name             string
		mxFn             func(context.Context, string) ([]*net.MX, error)
		ipFn             func(context.Context, string) ([]net.IP, error)
		wantStatus       Status
		wantValid        bool
		wantDomainExists bool
		wantMX           bool
		wantAddress      bool
		wantErr          bool
		wantMXCalls      int
	}{
		{
			name: "mx records",
			mxFn: func(context.Context, string) ([]*net.MX, error) {
				return mxRecords("mx.example.com."), nil
			},
			wantStatus: StatusValid, wantValid: true, wantDomainExists: true, wantMX: true, wantMXCalls: 1,
		},
		{
			name: "a record fallback",
			mxFn: func(context.Context, string) ([]*net.MX, error) { return nil, nil },
			ipFn: func(context.Context, string) ([]net.IP, error) {
				return []net.IP{net.ParseIP("192.0.2.1")}, nil
			},
			wantStatus: StatusValid, wantValid: true, wantDomainExists: true, wantAddress: true, wantMXCalls: 1,
		},
		{
			name:       "no mx and no address",
			mxFn:       func(context.Context, string) ([]*net.MX, error) { return nil, nil },
			ipFn:       func(context.Context, string) ([]net.IP, error) { return nil, nil },
			wantStatus: StatusNoMX, wantDomainExists: true, wantMXCalls: 1,
		},
		{
			name: "nxdomain",
			mxFn: func(_ context.Context, name string) ([]*net.MX, error) {
				return nil, notFoundErr(name)
			},
			wantStatus: StatusDomainNotFound, wantMXCalls: 1,
		},
		{
			name: "timeout",
			mxFn: func(_ context.Context, name string) ([]*net.MX, error) {
				return nil, timeoutErr(name)
			},
			wantStatus: StatusTimeout, wantErr: true, wantMXCalls: 3,
		},
		{
			name: "temporary servfail",
			mxFn: func(_ context.Context, name string) ([]*net.MX, error) {
				return nil, temporaryErr(name)
			},
			wantStatus: StatusDNSFailure, wantErr: true, wantMXCalls: 3,
		},
		{
			name: "permanent error",
			mxFn: func(_ context.Context, name string) ([]*net.MX, error) {
				return nil, permanentErr(name)
			},
			wantStatus: StatusDNSFailure, wantErr: true, wantMXCalls: 1,
		},
		{
			name: "deadline exceeded",
			mxFn: func(context.Context, string) ([]*net.MX, error) {
				return nil, context.DeadlineExceeded
			},
			wantStatus: StatusTimeout, wantErr: true, wantMXCalls: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resolver := &stubResolver{mxFn: tt.mxFn, ipFn: tt.ipFn}
			res, err := VerifyContext(context.Background(), "user@example.com", testOptions(resolver, 2))

			if tt.wantErr != (err != nil) {
				t.Fatalf("error = %v, wantErr %v", err, tt.wantErr)
			}
			if res.Status != tt.wantStatus {
				t.Fatalf("status = %q, want %q (%+v)", res.Status, tt.wantStatus, res)
			}
			if res.IsValid != tt.wantValid {
				t.Fatalf("IsValid = %v, want %v", res.IsValid, tt.wantValid)
			}
			if res.DomainExists != tt.wantDomainExists {
				t.Fatalf("DomainExists = %v, want %v", res.DomainExists, tt.wantDomainExists)
			}
			if res.HasMXRecords != tt.wantMX {
				t.Fatalf("HasMXRecords = %v, want %v", res.HasMXRecords, tt.wantMX)
			}
			if res.HasAddressRecords != tt.wantAddress {
				t.Fatalf("HasAddressRecords = %v, want %v", res.HasAddressRecords, tt.wantAddress)
			}
			if !res.IsSyntaxValid {
				t.Fatalf("expected valid syntax")
			}
			if mx, _ := resolver.calls(); mx != tt.wantMXCalls {
				t.Fatalf("MX calls = %d, want %d", mx, tt.wantMXCalls)
			}
		})
	}
}

func TestVerifyContextNilContext(t *testing.T) {
	resolver := &stubResolver{mxFn: func(context.Context, string) ([]*net.MX, error) {
		return mxRecords("mx.example.com."), nil
	}}
	res, err := VerifyContext(nil, "user@example.com", testOptions(resolver, 0))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Status != StatusValid {
		t.Fatalf("status = %q, want valid", res.Status)
	}
}

func TestVerifyContextAlreadyCancelled(t *testing.T) {
	resolver := &stubResolver{mxFn: func(context.Context, string) ([]*net.MX, error) {
		return mxRecords("mx.example.com."), nil
	}}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	res, err := VerifyContext(ctx, "user@example.com", testOptions(resolver, 0))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
	if res.Status != StatusCancelled {
		t.Fatalf("status = %q, want %q", res.Status, StatusCancelled)
	}
}

func TestVerifyContextAndBatchCheckDisposable(t *testing.T) {
	resolver := &stubResolver{mxFn: func(context.Context, string) ([]*net.MX, error) {
		return mxRecords("mx.example.com."), nil
	}}

	opts := testOptions(resolver, 0)
	opts.CheckDisposable = true
	opts.SpamFilter = spamfilter.NewSpamFilter(false, "Custom-Temp.org")

	// Built-in disposable domain
	res, err := VerifyContext(context.Background(), "user@mailinator.com", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !res.IsDisposable || !res.IsValid {
		t.Fatalf("expected valid+disposable for mailinator.com, got %+v", res)
	}

	// Custom disposable domain (case-insensitive)
	batchRes, err := VerifyBatchContext(context.Background(), []string{
		"a@custom-temp.org",
		"b@example.com",
	}, opts)
	if err != nil {
		t.Fatalf("unexpected batch error: %v", err)
	}
	if len(batchRes) != 2 {
		t.Fatalf("len = %d, want 2", len(batchRes))
	}
	if !batchRes[0].IsDisposable || batchRes[1].IsDisposable {
		t.Fatalf("unexpected disposable flags: %+v", batchRes)
	}

	// Default options leave CheckDisposable disabled
	defaultRes, err := VerifyContext(context.Background(), "user@mailinator.com", testOptions(resolver, 0))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if defaultRes.IsDisposable {
		t.Fatalf("expected IsDisposable=false when CheckDisposable is false")
	}
}
