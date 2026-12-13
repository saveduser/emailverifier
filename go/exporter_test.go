package main

import (
	"context"
	"encoding/json"
	"net"
	"testing"

	"github.com/saveduser/emailverifier/go/recordchecker"
)

type exportStub struct {
	mxFn func(context.Context, string) ([]*net.MX, error)
	ipFn func(context.Context, string) ([]net.IP, error)
}

func (s exportStub) LookupMX(ctx context.Context, name string) ([]*net.MX, error) {
	if s.mxFn != nil {
		return s.mxFn(ctx, name)
	}
	return nil, nil
}

func (s exportStub) LookupIP(ctx context.Context, _ string, host string) ([]net.IP, error) {
	if s.ipFn != nil {
		return s.ipFn(ctx, host)
	}
	return nil, nil
}

// useExportResolver installs a deterministic resolver and removes retry waits.
func useExportResolver(t *testing.T, r recordchecker.Resolver) {
	t.Helper()

	oldResolver := exportResolver
	oldOptions := exportOptionsFn

	exportResolver = r
	exportOptionsFn = func() recordchecker.Options {
		opts := recordchecker.DefaultOptions()
		opts.MaxRetries = 0
		opts.RetryDelay = 0
		return opts
	}

	t.Cleanup(func() {
		exportResolver = oldResolver
		exportOptionsFn = oldOptions
	})
}

func TestVerifyCodeValid(t *testing.T) {
	useExportResolver(t, exportStub{mxFn: func(context.Context, string) ([]*net.MX, error) {
		return []*net.MX{{Host: "mx.example.com.", Pref: 10}}, nil
	}})

	if got := verifyCode(context.Background(), "user@example.com"); got != 1 {
		t.Fatalf("verifyCode = %d, want 1", got)
	}
}

func TestVerifyCodeInvalidSyntax(t *testing.T) {
	useExportResolver(t, exportStub{})

	if got := verifyCode(context.Background(), "not-an-email"); got != 0 {
		t.Fatalf("verifyCode = %d, want 0", got)
	}
}

func TestVerifyCodeDNSFailure(t *testing.T) {
	useExportResolver(t, exportStub{mxFn: func(_ context.Context, name string) ([]*net.MX, error) {
		return nil, &net.DNSError{Err: "query refused", Name: name}
	}})

	if got := verifyCode(context.Background(), "user@example.com"); got != -1 {
		t.Fatalf("verifyCode = %d, want -1", got)
	}
}

func TestVerifyCodeTimeout(t *testing.T) {
	useExportResolver(t, exportStub{mxFn: func(context.Context, string) ([]*net.MX, error) {
		return nil, context.DeadlineExceeded
	}})

	if got := verifyCode(context.Background(), "user@example.com"); got != -1 {
		t.Fatalf("verifyCode = %d, want -1 for timeout", got)
	}
}

func TestVerifyCodeNilContext(t *testing.T) {
	useExportResolver(t, exportStub{mxFn: func(context.Context, string) ([]*net.MX, error) {
		return []*net.MX{{Host: "mx.example.com.", Pref: 10}}, nil
	}})

	//nolint:staticcheck // explicitly testing nil context handling
	if got := verifyCode(nil, "user@example.com"); got != 1 {
		t.Fatalf("verifyCode(nil) = %d, want 1", got)
	}
}

func TestVerifyBatchJSONStructured(t *testing.T) {
	useExportResolver(t, exportStub{
		mxFn: func(_ context.Context, name string) ([]*net.MX, error) {
			if name == "missing.com" {
				return nil, &net.DNSError{Err: "no such host", Name: name, IsNotFound: true}
			}
			return []*net.MX{{Host: "mx." + name + ".", Pref: 10}}, nil
		},
	})

	raw := verifyBatchJSON(context.Background(), `["a@good.com","bad","b@missing.com"]`)

	var results []recordchecker.Result
	if err := json.Unmarshal([]byte(raw), &results); err != nil {
		t.Fatalf("invalid JSON %q: %v", raw, err)
	}
	if len(results) != 3 {
		t.Fatalf("got %d results, want 3", len(results))
	}

	wantEmails := []string{"a@good.com", "bad", "b@missing.com"}
	for i, want := range wantEmails {
		if results[i].Email != want {
			t.Fatalf("result %d email = %q, want %q", i, results[i].Email, want)
		}
	}
	if results[0].Status != recordchecker.StatusValid || !results[0].IsValid {
		t.Fatalf("result 0 = %+v, want valid", results[0])
	}
	if results[1].Status != recordchecker.StatusInvalidSyntax {
		t.Fatalf("result 1 = %+v, want invalid_syntax", results[1])
	}
	if results[2].Status != recordchecker.StatusDomainNotFound {
		t.Fatalf("result 2 = %+v, want domain_not_found", results[2])
	}
}

func TestVerifyBatchJSONMalformed(t *testing.T) {
	useExportResolver(t, exportStub{})

	if got := verifyBatchJSON(context.Background(), "not json"); got != "[]" {
		t.Fatalf("got %q, want []", got)
	}
}

func TestVerifyBatchJSONEmptyArray(t *testing.T) {
	useExportResolver(t, exportStub{})

	if got := verifyBatchJSON(context.Background(), "[]"); got != "[]" {
		t.Fatalf("got %q, want []", got)
	}
}

func TestVerifyBatchJSONNilContext(t *testing.T) {
	useExportResolver(t, exportStub{mxFn: func(context.Context, string) ([]*net.MX, error) {
		return []*net.MX{{Host: "mx.example.com.", Pref: 10}}, nil
	}})

	//nolint:staticcheck // explicitly testing nil context handling
	if got := verifyBatchJSON(nil, `["user@example.com"]`); got == "" {
		t.Fatal("expected JSON output")
	}
}

func TestVerifyBatchJSONWithOptions(t *testing.T) {
	attempts := 0
	useExportResolver(t, exportStub{mxFn: func(_ context.Context, name string) ([]*net.MX, error) {
		attempts++
		if attempts == 1 {
			return nil, &net.DNSError{Err: "temporary error", Name: name, IsTemporary: true}
		}
		return []*net.MX{{Host: "mx.example.com.", Pref: 10}}, nil
	}})

	// With maxRetries=0, the first transient failure is not retried.
	rawNoRetry := verifyBatchJSONWithOptions(context.Background(), `["a@example.com"]`, `{"maxRetries":0,"workers":2}`)
	var noRetry []recordchecker.Result
	if err := json.Unmarshal([]byte(rawNoRetry), &noRetry); err != nil {
		t.Fatalf("invalid JSON %q: %v", rawNoRetry, err)
	}
	if len(noRetry) != 1 || noRetry[0].Status != recordchecker.StatusDNSFailure {
		t.Fatalf("expected dns_failure with maxRetries=0, got %+v", noRetry)
	}

	// With maxRetries=1, the second attempt succeeds.
	attempts = 0
	rawWithRetry := verifyBatchJSONWithOptions(context.Background(), `["a@example.com"]`, `{"maxRetries":1,"retryDelayMs":1}`)
	var withRetry []recordchecker.Result
	if err := json.Unmarshal([]byte(rawWithRetry), &withRetry); err != nil {
		t.Fatalf("invalid JSON %q: %v", rawWithRetry, err)
	}
	if len(withRetry) != 1 || withRetry[0].Status != recordchecker.StatusValid {
		t.Fatalf("expected valid with maxRetries=1, got %+v", withRetry)
	}
}

func TestVerifyBatchJSONWithOptionsMalformed(t *testing.T) {
	useExportResolver(t, exportStub{})

	if got := verifyBatchJSONWithOptions(context.Background(), `["a@example.com"]`, "not json"); got != "[]" {
		t.Fatalf("got %q, want []", got)
	}
	if got := verifyBatchJSONWithOptions(context.Background(), `[]`, `null`); got != "[]" {
		t.Fatalf("got %q, want []", got)
	}
}

func TestVerifyBatchJSONWithOptionsDisposable(t *testing.T) {
	useExportResolver(t, exportStub{mxFn: func(context.Context, string) ([]*net.MX, error) {
		return []*net.MX{{Host: "mx.example.com.", Pref: 10}}, nil
	}})

	raw := verifyBatchJSONWithOptions(
		context.Background(),
		`["a@mailinator.com","b@custom-burner.test","c@example.com"]`,
		`{"checkDisposable":true,"disposableDomains":["custom-burner.test"]}`,
	)

	var results []recordchecker.Result
	if err := json.Unmarshal([]byte(raw), &results); err != nil {
		t.Fatalf("invalid JSON %q: %v", raw, err)
	}
	if len(results) != 3 {
		t.Fatalf("got %d results, want 3", len(results))
	}
	if !results[0].IsDisposable || !results[1].IsDisposable || results[2].IsDisposable {
		t.Fatalf("unexpected disposable flags: %+v", results)
	}
}
