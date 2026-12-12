package recordchecker

import (
	"context"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/saveduser/emailverifier/go/spamfilter"
)

// Result holds the details of the verification
type Result struct {
	Email        string
	IsValid      bool
	HasMXRecords bool
	IsDisposable bool
}

// Check syntax and MX records
func Verify(email string) (*Result, error) {
	res := &Result{Email: email}

	// 1. Basic Syntax & Split Check
	parts := strings.Split(email, "@")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		res.IsValid = false
		return res, nil // Fail fast if syntax is obviously wrong
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	domain := parts[1]
	mx, err := net.DefaultResolver.LookupMX(ctx, domain)

	if err != nil {
		res.HasMXRecords = false
		res.IsValid = false
		return res, err
	}

	if len(mx) > 0 {
		res.HasMXRecords = true
		res.IsValid = true
	}
	return res, nil
}

func VerifyBatch(emails []string) []bool {
	results := make([]bool, len(emails))
	var wg sync.WaitGroup

	for i, email := range emails {
		wg.Add(1)
		go func(index int, e string) {
			defer wg.Done()
			res, _ := Verify(e) // Your existing Verify function
			results[index] = res.IsValid
		}(i, email)
	}

	wg.Wait()
	return results
}

func VerifyWithSpamFilter(email string, sf *spamfilter.SpamFilter) (*Result, error) {
	isDisposable := false

	parts := strings.Split(email, "@")
	if len(parts) == 2 {
		domain := parts[1]
		if sf.IsSpammyDomain(domain) {
			isDisposable = true
		}
	}
	res, err := Verify(email)
	if err != nil {
		res.IsDisposable = isDisposable
		return res, err
	}

	return res, nil
}
