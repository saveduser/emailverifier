package recordchecker

import (
	"testing"
	"time"
)

func TestNormalizeOptions(t *testing.T) {
	o := Options{}.normalized()

	if o.Workers != DefaultOptions().Workers {
		t.Fatalf("Workers = %d, want default", o.Workers)
	}
	if o.Timeout != DefaultOptions().Timeout {
		t.Fatalf("Timeout = %v, want default", o.Timeout)
	}
	if o.RetryDelay != DefaultOptions().RetryDelay {
		t.Fatalf("RetryDelay = %v, want default", o.RetryDelay)
	}
	if o.BatchTimeout != DefaultOptions().BatchTimeout {
		t.Fatalf("BatchTimeout = %v, want default", o.BatchTimeout)
	}
	if o.Resolver == nil {
		t.Fatal("Resolver must not be nil after normalization")
	}
	if o.MaxRetries != 0 {
		t.Fatalf("MaxRetries = %d, want 0", o.MaxRetries)
	}
}

func TestNormalizeOptionsNegativeRetries(t *testing.T) {
	o := Options{MaxRetries: -5}.normalized()
	if o.MaxRetries != 0 {
		t.Fatalf("MaxRetries = %d, want 0", o.MaxRetries)
	}
}

func TestNormalizeOptionsKeepsExplicitValues(t *testing.T) {
	custom := &stubResolver{}
	in := Options{
		Workers:      7,
		Timeout:      250 * time.Millisecond,
		MaxRetries:   9,
		RetryDelay:   5 * time.Millisecond,
		BatchTimeout: 2 * time.Second,
		Resolver:     custom,
	}
	out := in.normalized()

	if out != in {
		t.Fatalf("normalized options changed explicit values: %+v != %+v", out, in)
	}
}

func TestBackoffDelayBounds(t *testing.T) {
	base := 10 * time.Millisecond
	for attempt := 0; attempt < 12; attempt++ {
		delay := backoffDelay(base, attempt)
		if delay < 0 {
			t.Fatalf("attempt %d produced negative delay %v", attempt, delay)
		}
		if delay > maxBackoff {
			t.Fatalf("attempt %d produced delay %v above cap %v", attempt, delay, maxBackoff)
		}
	}
}
