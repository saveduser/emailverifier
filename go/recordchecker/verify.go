package recordchecker

import (
	"context"
	"errors"
	"time"

	"github.com/saveduser/emailverifier/go/spamfilter"
)

// domainOutcome is the internal, per-domain result that is later applied to one
// or more email results.
type domainOutcome struct {
	status            Status
	domainExists      bool
	hasMXRecords      bool
	hasAddressRecords bool
	errText           string
}

// VerifyContext verifies a single address. The returned error is non-nil only
// when the outcome is inconclusive (DNS failure, timeout or cancellation);
// definitive outcomes such as invalid syntax, NXDOMAIN or no MX return a Result
// with nil error.
func VerifyContext(ctx context.Context, email string, opts Options) (Result, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	opts = opts.normalized()

	res := Result{Email: email, Status: StatusInvalidSyntax}

	parsed, ok := parseEmail(email)
	if !ok {
		return res, nil
	}
	res.IsSyntaxValid = true

	outcome, err := resolveDomain(ctx, parsed.Domain, opts)
	applyOutcome(&res, outcome)
	res.IsDisposable = isDisposableDomain(parsed.Domain, opts)
	return res, err
}

func isDisposableDomain(domain string, opts Options) bool {
	if opts.SpamFilter != nil && opts.SpamFilter.IsSpammyDomain(domain) {
		return true
	}
	return opts.CheckDisposable && spamfilter.IsBuiltInDisposable(domain)
}

// resolveDomain resolves a normalized domain to a domain-level outcome.
// It returns an error only for inconclusive results.
func resolveDomain(ctx context.Context, domain string, opts Options) (domainOutcome, error) {
	hasMX, err := lookupWithRetry(ctx, opts, func(ctx context.Context) (bool, error) {
		records, lookupErr := opts.Resolver.LookupMX(ctx, domain)
		if lookupErr != nil {
			return false, lookupErr
		}
		// No MX records with a nil error is not a DNS failure; it is a
		// definitive answer that must be checked against the A/AAAA fallback.
		return len(records) > 0, nil
	})
	if err != nil {
		return classifyOutcome(err)
	}
	if hasMX {
		return domainOutcome{
			status:       StatusValid,
			domainExists: true,
			hasMXRecords: true,
		}, nil
	}

	// SMTP implicit MX: a domain without MX records can still receive mail if
	// it has usable A/AAAA records.
	hasAddress, err := lookupWithRetry(ctx, opts, func(ctx context.Context) (bool, error) {
		ips, lookupErr := opts.Resolver.LookupIP(ctx, "ip", domain)
		if lookupErr != nil {
			return false, lookupErr
		}
		return len(ips) > 0, nil
	})
	if err != nil {
		return classifyOutcome(err)
	}
	if hasAddress {
		return domainOutcome{
			status:            StatusValid,
			domainExists:      true,
			hasAddressRecords: true,
		}, nil
	}

	return domainOutcome{
		status:       StatusNoMX,
		domainExists: true,
	}, nil
}

// lookupWithRetry runs lookup until it succeeds, hits a permanent failure, or
// exhausts opts.MaxRetries. Retry delays are context-aware and never sleep
// after cancellation.
func lookupWithRetry(
	ctx context.Context,
	opts Options,
	lookup func(context.Context) (bool, error),
) (bool, error) {
	var lastErr error

	for attempt := 0; attempt <= opts.MaxRetries; attempt++ {
		if err := ctx.Err(); err != nil {
			return false, err
		}

		attemptCtx, cancel := context.WithTimeout(ctx, opts.Timeout)
		found, err := lookup(attemptCtx)
		cancel()

		if err == nil {
			return found, nil
		}

		// If the parent context ended, report that rather than the child
		// deadline so cancellation and timeouts are distinguishable.
		if ctxErr := ctx.Err(); ctxErr != nil {
			return false, ctxErr
		}

		lastErr = err
		kind := classifyDNSError(err)
		if !isRetryable(kind) {
			return false, err
		}
		if attempt == opts.MaxRetries {
			break
		}

		delay := backoffDelay(opts.RetryDelay, attempt)
		if delay <= 0 {
			continue
		}

		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return false, ctx.Err()
		case <-timer.C:
		}
	}

	return false, lastErr
}

// classifyOutcome converts a final DNS error into a status. Temporary and
// timeout outcomes are returned with an error so callers know they are
// inconclusive; NXDOMAIN is definitive and returns a nil error.
func classifyOutcome(err error) (domainOutcome, error) {
	if errors.Is(err, context.Canceled) {
		return domainOutcome{
			status:  StatusCancelled,
			errText: "verification cancelled",
		}, err
	}

	switch classifyDNSError(err) {
	case dnsNotFound:
		return domainOutcome{status: StatusDomainNotFound}, nil
	case dnsTimeout:
		return domainOutcome{
			status:  StatusTimeout,
			errText: errorDetail("dns lookup timed out", err),
		}, err
	default:
		return domainOutcome{
			status:  StatusDNSFailure,
			errText: errorDetail("dns lookup failed", err),
		}, err
	}
}

// errorDetail appends the underlying error so batch results carry an actionable
// message instead of only a coarse status.
func errorDetail(prefix string, err error) string {
	if err == nil {
		return prefix
	}
	return prefix + ": " + err.Error()
}

func applyOutcome(res *Result, outcome domainOutcome) {
	res.Status = outcome.status
	res.DomainExists = outcome.domainExists
	res.HasMXRecords = outcome.hasMXRecords
	res.HasAddressRecords = outcome.hasAddressRecords
	res.IsValid = outcome.status == StatusValid
	res.Error = outcome.errText
}
