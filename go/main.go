package main

/*
#include <stdlib.h>
*/
import "C"
import (
	"encoding/json"
	"net"
	"unsafe"

	"github.com/saveduser/emailverifier/go/recordchecker"
)

//export Verify
func Verify(cEmail *C.char) C.int {
	// 1. Convert C string to Go string
	goEmail := C.GoString(cEmail)

	res, err := recordchecker.Verify(goEmail)

	// 2. Call your existing package logic
	if err != nil {
		// Detect if it's a network/timeout error
		if netErr, ok := err.(net.Error); ok && (netErr.Timeout() || netErr.Temporary()) {
			return -1 // Network/Offline status
		}
		return 0 // Other errors treated as invalid
	}

	if res.IsValid {
		return 1
	}

	return 0
}

//export VerifyBatch
func VerifyBatch(cJsonEmails *C.char) *C.char {
	var emails []string
	json.Unmarshal([]byte(C.GoString(cJsonEmails)), &emails)

	results := recordchecker.VerifyBatch(emails)

	output, _ := json.Marshal(results)
	return C.CString(string(output))
}

//export FreeResult
func FreeResult(ptr unsafe.Pointer) {
	C.free(ptr)
}

// Required for c-shared build mode
func main() {}
