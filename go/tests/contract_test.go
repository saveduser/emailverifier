package test_go_pointers

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/saveduser/emailverifier/go/recordchecker"
)

type contractVectors struct {
	SingleInvalidSyntax []string `json:"singleInvalidSyntax"`
	InvalidSyntaxBatch  []string `json:"invalidSyntaxBatch"`
}

func TestSharedContractVectors(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "contract_tests", "vectors.json"))
	if err != nil {
		t.Fatalf("failed to read contract vectors: %v", err)
	}

	var vectors contractVectors
	if err := json.Unmarshal(raw, &vectors); err != nil {
		t.Fatalf("failed to unmarshal contract vectors: %v", err)
	}

	opts := recordchecker.DefaultOptions()

	for _, invalid := range vectors.SingleInvalidSyntax {
		res, err := recordchecker.VerifyContext(context.Background(), invalid, opts)
		if err != nil {
			t.Fatalf("VerifyContext(%q) returned unexpected error: %v", invalid, err)
		}
		if res.IsValid || res.Status != recordchecker.StatusInvalidSyntax {
			t.Fatalf("VerifyContext(%q) = %+v, want invalid_syntax", invalid, res)
		}
	}

	empty, err := recordchecker.VerifyBatchContext(context.Background(), nil, opts)
	if err != nil {
		t.Fatalf("empty VerifyBatchContext failed: %v", err)
	}
	if len(empty) != 0 {
		t.Fatalf("empty batch length = %d, want 0", len(empty))
	}

	results, err := recordchecker.VerifyBatchContext(context.Background(), vectors.InvalidSyntaxBatch, opts)
	if err != nil {
		t.Fatalf("VerifyBatchContext failed: %v", err)
	}
	if len(results) != len(vectors.InvalidSyntaxBatch) {
		t.Fatalf("got %d results, want %d", len(results), len(vectors.InvalidSyntaxBatch))
	}
	for i, res := range results {
		if res.Email != vectors.InvalidSyntaxBatch[i] {
			t.Fatalf("result %d email = %q, want %q", i, res.Email, vectors.InvalidSyntaxBatch[i])
		}
		if res.IsSyntaxValid || res.DomainExists || res.HasMXRecords || res.IsValid || res.Status != recordchecker.StatusInvalidSyntax {
			t.Fatalf("result %d = %+v, want invalid_syntax", i, res)
		}
	}
}
