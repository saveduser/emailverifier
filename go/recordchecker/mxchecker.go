package recordchecker

import (
	"context"

	"github.com/saveduser/emailverifier/go/spamfilter"
)

// Verify is the compatibility wrapper for the original single-address API.
// New code should use VerifyContext so it can control timeouts and
// cancellation.
func Verify(email string) (*Result, error) {
	res, err := VerifyContext(context.Background(), email, DefaultOptions())
	return &res, err
}

// VerifyBatch is the compatibility wrapper for the original boolean batch API.
// New code should use VerifyBatchContext for structured results.
func VerifyBatch(emails []string) []bool {
	results, _ := VerifyBatchContext(context.Background(), emails, DefaultOptions())

	valid := make([]bool, len(results))
	for i, res := range results {
		valid[i] = res.IsValid
	}
	return valid
}

// VerifyWithSpamFilter verifies an address and marks it disposable when its
// domain appears in the spam filter.
func VerifyWithSpamFilter(email string, sf *spamfilter.SpamFilter) (*Result, error) {
	res, err := Verify(email)

	if sf != nil {
		if parsed, ok := parseEmail(email); ok && sf.IsSpammyDomain(parsed.Domain) {
			res.IsDisposable = true
		}
	}

	return res, err
}
