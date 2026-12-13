package main

/*
#include <stdlib.h>
*/
import "C"

import (
	"context"
	"encoding/json"
	"strings"
	"time"
	"unsafe"

	"github.com/saveduser/emailverifier/go/recordchecker"
	"github.com/saveduser/emailverifier/go/spamfilter"
)

const defaultOperationTimeout = 15 * time.Second

// exportResolver lets tests inject a deterministic resolver. Production code
// leaves it nil and uses the system resolver.
var exportResolver recordchecker.Resolver

// exportOptionsFn lets tests shrink retry budgets. Production uses defaults.
var exportOptionsFn = recordchecker.DefaultOptions

func exporterOptions() recordchecker.Options {
	opts := exportOptionsFn()
	opts.Resolver = exportResolver
	return opts
}

// verifyCode is the pure-Go implementation behind the C Verify export.
func verifyCode(parent context.Context, email string) int {
	if parent == nil {
		parent = context.Background()
	}

	ctx, cancel := context.WithTimeout(parent, defaultOperationTimeout)
	defer cancel()

	res, err := recordchecker.VerifyContext(ctx, email, exporterOptions())
	if err != nil {
		return -1 // inconclusive: DNS/network/timeout/context error
	}
	if res.Status == recordchecker.StatusValid {
		return 1
	}
	return 0
}

type batchOptionsJSON struct {
	Workers           *int     `json:"workers,omitempty"`
	TimeoutMs         *int     `json:"timeoutMs,omitempty"`
	MaxRetries        *int     `json:"maxRetries,omitempty"`
	RetryDelayMs      *int     `json:"retryDelayMs,omitempty"`
	BatchTimeoutMs    *int     `json:"batchTimeoutMs,omitempty"`
	CheckDisposable   *bool    `json:"checkDisposable,omitempty"`
	DisposableDomains []string `json:"disposableDomains,omitempty"`
}

func parseBatchOptions(raw string) (recordchecker.Options, bool) {
	opts := exporterOptions()
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed == "null" {
		return opts, true
	}

	var cfg batchOptionsJSON
	if err := json.Unmarshal([]byte(trimmed), &cfg); err != nil {
		return opts, false
	}

	if cfg.Workers != nil {
		opts.Workers = *cfg.Workers
	}
	if cfg.TimeoutMs != nil {
		opts.Timeout = time.Duration(*cfg.TimeoutMs) * time.Millisecond
	}
	if cfg.MaxRetries != nil {
		opts.MaxRetries = *cfg.MaxRetries
	}
	if cfg.RetryDelayMs != nil {
		opts.RetryDelay = time.Duration(*cfg.RetryDelayMs) * time.Millisecond
	}
	if cfg.BatchTimeoutMs != nil {
		opts.BatchTimeout = time.Duration(*cfg.BatchTimeoutMs) * time.Millisecond
	}
	if cfg.CheckDisposable != nil {
		opts.CheckDisposable = *cfg.CheckDisposable
	}
	if len(cfg.DisposableDomains) > 0 {
		opts.SpamFilter = spamfilter.NewSpamFilter(false, cfg.DisposableDomains...)
	}
	return opts, true
}

// verifyBatchJSON is the pure-Go implementation behind the C VerifyBatch
// export. Malformed input and serialization failures yield "[]" so callers
// always receive valid JSON.
func verifyBatchJSON(parent context.Context, payload string) string {
	return verifyBatchJSONWithOptions(parent, payload, "")
}

// verifyBatchJSONWithOptions is the pure-Go implementation behind
// VerifyBatchWithOptions.
func verifyBatchJSONWithOptions(parent context.Context, payload string, optionsPayload string) string {
	if parent == nil {
		parent = context.Background()
	}

	opts, ok := parseBatchOptions(optionsPayload)
	if !ok {
		return "[]"
	}

	var emails []string
	if err := json.Unmarshal([]byte(payload), &emails); err != nil {
		return "[]"
	}

	batchTimeout := opts.BatchTimeout
	if batchTimeout <= 0 {
		batchTimeout = recordchecker.DefaultOptions().BatchTimeout
	}

	ctx, cancel := context.WithTimeout(parent, batchTimeout)
	defer cancel()

	results, _ := recordchecker.VerifyBatchContext(ctx, emails, opts)
	if results == nil {
		results = []recordchecker.Result{}
	}

	output, err := json.Marshal(results)
	if err != nil {
		return "[]"
	}
	return string(output)
}

// Verify checks a single address.
//
// Return convention:
//
//	 1  DNS verification passed
//	 0  definitive verification failure (invalid syntax, NXDOMAIN, no MX)
//	-1  inconclusive: DNS/network/timeout/context error
//
//export Verify
func Verify(cEmail *C.char) C.int {
	if cEmail == nil {
		return -1
	}
	return C.int(verifyCode(context.Background(), C.GoString(cEmail)))
}

// VerifyBatch checks a JSON array of addresses and returns a JSON array of
// structured results. Malformed input yields an empty JSON array.
//
// The returned string is allocated with C.CString and must be released with
// FreeCString.
//
//export VerifyBatch
func VerifyBatch(cJsonEmails *C.char) *C.char {
	if cJsonEmails == nil {
		return C.CString("[]")
	}
	return C.CString(verifyBatchJSON(context.Background(), C.GoString(cJsonEmails)))
}

// VerifyBatchWithOptions checks a JSON array of addresses using JSON-encoded
// options (workers, timeoutMs, maxRetries, retryDelayMs, batchTimeoutMs) and
// returns a JSON array of structured results. Malformed input yields "[]".
//
// The returned string is allocated with C.CString and must be released with
// FreeCString.
//
//export VerifyBatchWithOptions
func VerifyBatchWithOptions(cJsonEmails *C.char, cJsonOptions *C.char) *C.char {
	if cJsonEmails == nil {
		return C.CString("[]")
	}
	var optionsPayload string
	if cJsonOptions != nil {
		optionsPayload = C.GoString(cJsonOptions)
	}
	return C.CString(verifyBatchJSONWithOptions(context.Background(), C.GoString(cJsonEmails), optionsPayload))
}

// FreeCString releases a string returned by VerifyBatch.
//
//export FreeCString
func FreeCString(ptr *C.char) {
	if ptr == nil {
		return
	}
	C.free(unsafe.Pointer(ptr))
}

// FreeResult is a deprecated alias for FreeCString kept for existing bindings.
//
//export FreeResult
func FreeResult(ptr unsafe.Pointer) {
	if ptr == nil {
		return
	}
	C.free(ptr)
}

// Required for c-shared build mode.
func main() {}
