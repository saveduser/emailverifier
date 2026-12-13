package recordchecker

import (
	"context"
	"errors"
	"sync"
)

// VerifyBatchContext verifies many addresses. Domains are validated and
// deduplicated first, then resolved by a bounded worker pool. Results preserve
// input order and every input receives a Result.
//
// Per-email DNS failures are reported in Result.Status; the returned error is
// reserved for whole-operation failures such as context cancellation. On
// cancellation, partial results are returned together with ctx.Err().
func VerifyBatchContext(ctx context.Context, emails []string, opts Options) ([]Result, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	opts = opts.normalized()

	results := make([]Result, len(emails))
	if len(emails) == 0 {
		return results, nil
	}

	// Validate syntax and group valid addresses by normalized domain.
	domainIndexes := make(map[string][]int)
	domainOrder := make([]string, 0, len(emails))
	domainSlot := make(map[string]int, len(emails))

	for i, email := range emails {
		results[i] = Result{Email: email, Status: StatusInvalidSyntax}

		parsed, ok := parseEmail(email)
		if !ok {
			continue
		}
		results[i].IsSyntaxValid = true

		domain := parsed.Domain
		slot, exists := domainSlot[domain]
		if !exists {
			slot = len(domainOrder)
			domainSlot[domain] = slot
			domainOrder = append(domainOrder, domain)
		}
		domainIndexes[domain] = append(domainIndexes[domain], i)
	}

	if len(domainOrder) == 0 {
		return results, nil
	}

	// One slot per unique domain, written by exactly one worker.
	type outcomeSlot struct {
		outcome domainOutcome
		done    bool
	}
	outcomes := make([]outcomeSlot, len(domainOrder))

	workers := opts.Workers
	if workers > len(domainOrder) {
		workers = len(domainOrder)
	}
	if workers < 1 {
		workers = 1
	}

	jobs := make(chan int)
	var wg sync.WaitGroup

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for slot := range jobs {
				outcome, _ := resolveDomain(ctx, domainOrder[slot], opts)
				outcomes[slot] = outcomeSlot{outcome: outcome, done: true}
			}
		}()
	}

	var dispatchErr error
dispatch:
	for slot := range domainOrder {
		select {
		case jobs <- slot:
		case <-ctx.Done():
			dispatchErr = ctx.Err()
			break dispatch
		}
	}
	close(jobs)
	wg.Wait()

	// Apply domain outcomes to every email that shares the domain. Domains that
	// never got a worker are marked cancelled, never "no MX"/invalid.
	for slot, domain := range domainOrder {
		outcome := outcomes[slot].outcome
		if !outcomes[slot].done {
			ctxErr := ctx.Err()
			switch {
			case errors.Is(ctxErr, context.DeadlineExceeded):
				outcome = domainOutcome{
					status:  StatusTimeout,
					errText: "verification timed out",
				}
			case ctxErr != nil:
				outcome = domainOutcome{
					status:  StatusCancelled,
					errText: "verification cancelled",
				}
			default:
				outcome = domainOutcome{
					status:  StatusDNSFailure,
					errText: "dns lookup failed",
				}
			}
		}

		isDisposable := isDisposableDomain(domain, opts)
		for _, emailIndex := range domainIndexes[domain] {
			applyOutcome(&results[emailIndex], outcome)
			results[emailIndex].IsDisposable = isDisposable
		}
	}

	if dispatchErr != nil {
		return results, dispatchErr
	}
	if err := ctx.Err(); err != nil {
		return results, err
	}
	return results, nil
}
