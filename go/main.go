package main

/*
#include <stdlib.h>
*/
import "C"

import (
	"context"
	"encoding/json"
	"time"
	"unsafe"

	"github.com/saveduser/emailverifier/go/recordchecker"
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

// verifyBatchJSON is the pure-Go implementation behind the C VerifyBatch
// export. Malformed input and serialization failures yield "[]" so callers
// always receive valid JSON.
func verifyBatchJSON(parent context.Context, payload string) string {
	if parent == nil {
		parent = context.Background()
	}

	var emails []string
	if err := json.Unmarshal([]byte(payload), &emails); err != nil {
		return "[]"
	}

	opts := exporterOptions()
	ctx, cancel := context.WithTimeout(parent, opts.BatchTimeout)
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
