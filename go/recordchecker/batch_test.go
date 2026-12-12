package recordchecker

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"
)

func batchOptions(r Resolver) Options {
	opts := testOptions(r, 0)
	opts.Workers = 4
	return opts
}

func TestVerifyBatchContextEmpty(t *testing.T) {
	resolver := &stubResolver{}
	results, err := VerifyBatchContext(context.Background(), nil, batchOptions(resolver))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 0 {
		t.Fatalf("got %d results, want 0", len(results))
	}
	if mx, _ := resolver.calls(); mx != 0 {
		t.Fatalf("resolver called %d times for empty input", mx)
	}
}

func TestVerifyBatchContextSingle(t *testing.T) {
	resolver := &stubResolver{mxFn: func(context.Context, string) ([]*net.MX, error) {
		return mxRecords("mx.example.com."), nil
	}}

	results, err := VerifyBatchContext(context.Background(), []string{"user@example.com"}, batchOptions(resolver))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 1 || !results[0].IsValid || results[0].Status != StatusValid {
		t.Fatalf("unexpected results: %+v", results)
	}
}

func TestVerifyBatchContextSharedDomainDeduped(t *testing.T) {
	resolver := &stubResolver{mxFn: func(context.Context, string) ([]*net.MX, error) {
		return mxRecords("mx.example.com."), nil
	}}

	emails := []string{"a@example.com", "b@example.com", "c@example.com"}
	results, err := VerifyBatchContext(context.Background(), emails, batchOptions(resolver))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 3 {
		t.Fatalf("got %d results, want 3", len(results))
	}
	for i, res := range results {
		if res.Email != emails[i] {
			t.Fatalf("result %d email = %q, want %q", i, res.Email, emails[i])
		}
		if !res.IsValid {
			t.Fatalf("result %d invalid: %+v", i, res)
		}
	}
	if mx, _ := resolver.calls(); mx != 1 {
		t.Fatalf("MX calls = %d, want 1 (deduplicated)", mx)
	}
}

func TestVerifyBatchContextUniqueDomains(t *testing.T) {
	resolver := &stubResolver{mxFn: func(context.Context, string) ([]*net.MX, error) {
		return mxRecords("mx.example.com."), nil
	}}

	emails := []string{"a@one.com", "b@two.com", "c@three.com"}
	results, err := VerifyBatchContext(context.Background(), emails, batchOptions(resolver))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != len(emails) {
		t.Fatalf("got %d results, want %d", len(results), len(emails))
	}
	if mx, _ := resolver.calls(); mx != 3 {
		t.Fatalf("MX calls = %d, want 3", mx)
	}
}

func TestVerifyBatchContextInvalidSyntax(t *testing.T) {
	resolver := &stubResolver{mxFn: func(context.Context, string) ([]*net.MX, error) {
		return mxRecords("mx.example.com."), nil
	}}

	emails := []string{"bad", "good@example.com", "also-bad"}
	results, err := VerifyBatchContext(context.Background(), emails, batchOptions(resolver))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if results[0].Status != StatusInvalidSyntax || results[2].Status != StatusInvalidSyntax {
		t.Fatalf("expected invalid_syntax results, got %+v", results)
	}
	if results[1].Status != StatusValid {
		t.Fatalf("expected valid result, got %+v", results[1])
	}
	if mx, _ := resolver.calls(); mx != 1 {
		t.Fatalf("MX calls = %d, want 1", mx)
	}
}

func TestVerifyBatchContextPreservesOrderingAndFillsEverySlot(t *testing.T) {
	resolver := &stubResolver{
		mxFn: func(_ context.Context, name string) ([]*net.MX, error) {
			if name == "missing.com" {
				return nil, notFoundErr(name)
			}
			return mxRecords("mx." + name + "."), nil
		},
	}

	emails := []string{"a@ok.com", "bad", "b@missing.com", "c@ok.com"}
	results, err := VerifyBatchContext(context.Background(), emails, batchOptions(resolver))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != len(emails) {
		t.Fatalf("got %d results, want %d", len(results), len(emails))
	}
	for i, res := range results {
		if res.Email != emails[i] {
			t.Fatalf("result %d email = %q, want %q", i, res.Email, emails[i])
		}
		if res.Status == "" {
			t.Fatalf("result %d has empty status", i)
		}
	}
	if results[2].Status != StatusDomainNotFound {
		t.Fatalf("result 2 status = %q, want domain_not_found", results[2].Status)
	}
}

func TestVerifyBatchContextWorkerLimit(t *testing.T) {
	tests := []struct {
		name    string
		workers int
		wantMax int64
	}{
		{name: "single worker", workers: 1, wantMax: 1},
		{name: "three workers", workers: 3, wantMax: 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tracker := &concurrencyTracker{}
			resolver := &slowResolver{tracker: tracker, delay: 5 * time.Millisecond}

			emails := make([]string, 10)
			for i := range emails {
				emails[i] = "user@" + string(rune('a'+i)) + ".com"
			}

			opts := batchOptions(resolver)
			opts.Workers = tt.workers

			if _, err := VerifyBatchContext(context.Background(), emails, opts); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got := tracker.max.Load(); got > tt.wantMax {
				t.Fatalf("max concurrency = %d, want <= %d", got, tt.wantMax)
			}
		})
	}
}

func TestVerifyBatchContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	started := make(chan struct{})

	resolver := &stubResolver{
		mxFn: func(ctx context.Context, name string) ([]*net.MX, error) {
			if name == "good.com" {
				return mxRecords("mx.good.com."), nil
			}
			close(started)
			<-ctx.Done()
			return nil, ctx.Err()
		},
	}

	go func() {
		<-started
		cancel()
	}()

	emails := []string{"a@good.com", "b@slow.com", "c@never.com"}
	opts := batchOptions(resolver)
	opts.Workers = 1

	results, err := VerifyBatchContext(ctx, emails, opts)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
	if len(results) != len(emails) {
		t.Fatalf("got %d results, want %d", len(results), len(emails))
	}
	if !results[0].IsValid {
		t.Fatalf("first result should have completed: %+v", results[0])
	}
	if results[1].Status != StatusCancelled {
		t.Fatalf("second status = %q, want cancelled", results[1].Status)
	}
	if results[2].Status != StatusCancelled {
		t.Fatalf("third status = %q, want cancelled", results[2].Status)
	}
	for i, res := range results {
		if res.Status == StatusNoMX {
			t.Fatalf("result %d was silently classified as no_mx after cancellation", i)
		}
	}
}

func TestVerifyBatchContextNoDataRace(t *testing.T) {
	resolver := &stubResolver{mxFn: func(_ context.Context, name string) ([]*net.MX, error) {
		if name == "skip.com" {
			return nil, notFoundErr(name)
		}
		return mxRecords("mx." + name + "."), nil
	}}

	emails := make([]string, 500)
	for i := range emails {
		emails[i] = "user" + string(rune('a'+i%26)) + "@" + string(rune('a'+i%10)) + ".com"
	}

	results, err := VerifyBatchContext(context.Background(), emails, batchOptions(resolver))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != len(emails) {
		t.Fatalf("got %d results, want %d", len(results), len(emails))
	}
}

type slowResolver struct {
	tracker *concurrencyTracker
	delay   time.Duration
}

func (r *slowResolver) LookupMX(ctx context.Context, name string) ([]*net.MX, error) {
	r.tracker.enter()
	defer r.tracker.leave()

	select {
	case <-time.After(r.delay):
		return mxRecords("mx." + name + "."), nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (r *slowResolver) LookupIP(context.Context, string, string) ([]net.IP, error) {
	return nil, nil
}
