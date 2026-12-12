//go:build integration

package test_go_pointers

import (
	"testing"

	"github.com/saveduser/emailverifier/go/recordchecker"
	"github.com/saveduser/emailverifier/go/spamfilter"
)

func TestEmailSpamFilter(t *testing.T) {
	goodEmail := "jayadityagaikwad@gmail.com"
	badEmail := "jayadityagaikwad@hacker.com"

	sf := spamfilter.NewSpamFilter(false, "hacker.com")
	result, err := recordchecker.VerifyWithSpamFilter(goodEmail, sf)

	if err != nil {
		t.Errorf("Unexpected error: %v", err)
		return
	}
	// log result
	t.Logf("Result for %s: %+v", goodEmail, result)
	if result.IsDisposable {
		t.Errorf("Expected disposable =false email, got disposable")
		return
	}
	if !result.HasMXRecords {
		t.Errorf("Expected MX records, got none")
		return
	}

	result, err = recordchecker.VerifyWithSpamFilter(badEmail, sf)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
		return
	}
	// log result
	t.Logf("Result for %s: %+v", badEmail, result)
	if !result.IsDisposable {
		t.Errorf("Expected disposable email, got %+v", result)
	}

}
