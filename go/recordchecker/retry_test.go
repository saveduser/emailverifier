package recordchecker

import (
	"context"
	"errors"
	"net"
	"sync/atomic"
	"testing"
	"time"
)

func TestRetryTemporaryThenSuccess(t *testing.T) {
	var calls atomic.Int64
	resolver := &stubResolver{
		mxFn: func(context.Context, string) ([]*net.MX, error) {
			if calls.Add(1) == 1 {
				return nil, temporaryErr("example.com")
			}
			return mxRecords("mx.example.com."), nil
		},
	}

	opts := testOptions(resolver, 2)
	opts.RetryDelay = time.Millisecond

	res, err := VerifyContext(context.Background(), "user@example.com", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Status != StatusValid {
		t.Fatalf("status = %q, want valid", res.Status)
	}
	if got := calls.Load(); got != 2 {
		t.Fatalf("lookup calls = %d, want 2", got)
	}
}

func TestRetryLimitRespected(t *testing.T) {
	var calls atomic.Int64
	resolver := &stubResolver{
		mxFn: func(context.Context, string) ([]*net.MX, error) {
			calls.Add(1)
			return nil, temporaryErr("example.com")
		},
	}

	opts := testOptions(resolver, 2)
	opts.RetryDelay = time.Millisecond

	res, err := VerifyContext(context.Background(), "user@example.com", opts)
	if err == nil {
		t.Fatalf("expected an error after exhausting retries")
	}
	if res.Status != StatusDNSFailure {
		t.Fatalf("status = %q, want dns_failure", res.Status)
	}
	if got := calls.Load(); got != 3 {
		t.Fatalf("lookup calls = %d, want 3", got)
	}
}

func TestRetryNXDOMAINDoesNotRetry(t *testing.T) {
	var calls atomic.Int64
	resolver := &stubResolver{
		mxFn: func(_ context.Context, name string) ([]*net.MX, error) {
			calls.Add(1)
			return nil, notFoundErr(name)
		},
	}

	res, err := VerifyContext(context.Background(), "user@example.com", testOptions(resolver, 5))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Status != StatusDomainNotFound {
		t.Fatalf("status = %q, want domain_not_found", res.Status)
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("lookup calls = %d, want 1 (NXDOMAIN must not retry)", got)
	}
}

func TestRetryCancelledDuringDelay(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	var calls atomic.Int64

	resolver := &stubResolver{
		mxFn: func(context.Context, string) ([]*net.MX, error) {
			if calls.Add(1) == 1 {
				go func() {
					time.Sleep(10 * time.Millisecond)
					cancel()
				}()
			}
			return nil, temporaryErr("example.com")
		},
	}

	opts := testOptions(resolver, 3)
	opts.RetryDelay = time.Hour // would hang if cancellation were ignored

	start := time.Now()
	_, err := VerifyContext(ctx, "user@example.com", opts)
	elapsed := time.Since(start)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
	if elapsed > 2*time.Second {
		t.Fatalf("cancellation took too long: %v", elapsed)
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("lookup calls = %d, want 1", got)
	}
}

func TestRetryCancelledDuringLookup(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	started := make(chan struct{})

	resolver := &stubResolver{
		mxFn: func(ctx context.Context, _ string) ([]*net.MX, error) {
			close(started)
			<-ctx.Done()
			return nil, ctx.Err()
		},
	}

	go func() {
		<-started
		cancel()
	}()

	opts := testOptions(resolver, 3)
	opts.Timeout = time.Minute

	res, err := VerifyContext(ctx, "user@example.com", opts)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
	if res.Status != StatusCancelled {
		t.Fatalf("status = %q, want cancelled", res.Status)
	}
}

func TestRetryParentDeadlineDuringLookup(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()

	resolver := &stubResolver{
		mxFn: func(ctx context.Context, _ string) ([]*net.MX, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		},
	}

	opts := testOptions(resolver, 3)
	opts.Timeout = time.Minute

	res, err := VerifyContext(ctx, "user@example.com", opts)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("error = %v, want context.DeadlineExceeded", err)
	}
	if res.Status != StatusTimeout {
		t.Fatalf("status = %q, want timeout", res.Status)
	}
}
