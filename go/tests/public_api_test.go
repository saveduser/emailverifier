package test_go_pointers

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/saveduser/emailverifier/go/recordchecker"
)

// apiResolver is a deterministic resolver used to exercise the exported API
// from outside the recordchecker package.
type apiResolver struct {
	mx []*net.MX
}

func (r apiResolver) LookupMX(context.Context, string) ([]*net.MX, error) {
	return r.mx, nil
}

func (r apiResolver) LookupIP(context.Context, string, string) ([]net.IP, error) {
	return nil, nil
}

func TestPublicContextAPI(t *testing.T) {
	opts := recordchecker.DefaultOptions()
	opts.Resolver = apiResolver{mx: []*net.MX{{Host: "mx.example.com.", Pref: 10}}}
	opts.Timeout = time.Second
	opts.MaxRetries = 0

	res, err := recordchecker.VerifyContext(context.Background(), "user@example.com", opts)
	if err != nil {
		t.Fatalf("VerifyContext error: %v", err)
	}
	if res.Status != recordchecker.StatusValid || !res.IsValid {
		t.Fatalf("unexpected result: %+v", res)
	}

	results, err := recordchecker.VerifyBatchContext(
		context.Background(),
		[]string{"a@example.com", "bad", "b@example.com"},
		opts,
	)
	if err != nil {
		t.Fatalf("VerifyBatchContext error: %v", err)
	}
	if len(results) != 3 {
		t.Fatalf("got %d results, want 3", len(results))
	}
	if results[0].Status != recordchecker.StatusValid || results[2].Status != recordchecker.StatusValid {
		t.Fatalf("expected valid results: %+v", results)
	}
	if results[1].Status != recordchecker.StatusInvalidSyntax {
		t.Fatalf("expected invalid_syntax: %+v", results[1])
	}
}
