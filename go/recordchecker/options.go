package recordchecker

import (
	"math/rand/v2"
	"time"

	"github.com/saveduser/emailverifier/go/spamfilter"
)

// maxBackoff caps the exponential retry delay.
const maxBackoff = 5 * time.Second

// Options configures verification behavior.
//
// The zero value is safe: Normalize fills in defaults for Workers, Timeout,
// RetryDelay, BatchTimeout and Resolver. MaxRetries of 0 means "no retries";
// use DefaultOptions for the recommended retry count.
type Options struct {
	// Workers is the maximum number of concurrent domain resolutions used by
	// batch verification. Values below 1 fall back to the default.
	Workers int
	// Timeout is the deadline for a single DNS lookup attempt.
	Timeout time.Duration
	// MaxRetries is the number of retries after the first attempt.
	MaxRetries int
	// RetryDelay is the base delay for exponential backoff with jitter.
	RetryDelay time.Duration
	// BatchTimeout bounds a whole batch operation. It is primarily used by the
	// cgo exporter; callers of VerifyBatchContext normally use their own ctx.
	BatchTimeout time.Duration
	// Resolver performs DNS lookups. A nil value uses the system resolver.
	Resolver Resolver
	// CheckDisposable flags known disposable/temporary email domains in Result.IsDisposable.
	CheckDisposable bool
	// SpamFilter optionally supplies a custom SpamFilter instance for disposable checks.
	SpamFilter *spamfilter.SpamFilter
}

// DefaultOptions returns the recommended verification configuration.
func DefaultOptions() Options {
	return Options{
		Workers:      20,
		Timeout:      3 * time.Second,
		MaxRetries:   3,
		RetryDelay:   100 * time.Millisecond,
		BatchTimeout: 60 * time.Second,
	}
}

// normalized returns a copy with zero or invalid values replaced by defaults.
func (o Options) normalized() Options {
	d := DefaultOptions()

	if o.Workers < 1 {
		o.Workers = d.Workers
	}
	if o.Timeout <= 0 {
		o.Timeout = d.Timeout
	}
	if o.MaxRetries < 0 {
		o.MaxRetries = 0
	}
	if o.RetryDelay <= 0 {
		o.RetryDelay = d.RetryDelay
	}
	if o.BatchTimeout <= 0 {
		o.BatchTimeout = d.BatchTimeout
	}
	if o.Resolver == nil {
		o.Resolver = netResolver{}
	}
	return o
}

// backoffDelay returns an exponentially growing delay with jitter.
// The result is in [d/2, d], where d = base * 2^attempt capped at maxBackoff.
func backoffDelay(base time.Duration, attempt int) time.Duration {
	if base <= 0 {
		return 0
	}

	d := base
	for i := 0; i < attempt; i++ {
		if d >= maxBackoff/2 {
			d = maxBackoff
			break
		}
		d *= 2
	}
	if d > maxBackoff {
		d = maxBackoff
	}

	half := d / 2
	if half <= 0 {
		return d
	}
	return half + time.Duration(rand.Int64N(int64(half)+1))
}
