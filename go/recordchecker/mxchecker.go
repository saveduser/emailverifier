package recordchecker

import (
	"context"
	"errors"
	"log"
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

func lookupMXWithRetry(domain string, maxRetries int) (bool, error) {
	var lastErr error

	for attempt := 0; attempt <= maxRetries; attempt++ {
		ctx, cancel := context.WithTimeout(
			context.Background(),
			3*time.Second,
		)

		mx, err := net.DefaultResolver.LookupMX(ctx, domain)
		cancel()

		if err == nil {
			return len(mx) > 0, nil
		}

		lastErr = err

		if attempt == maxRetries {
			break
		}

		delay := time.Second * time.Duration(1<<attempt)
		var dnsErr *net.DNSError
		if errors.As(err, &dnsErr) && dnsErr.IsNotFound {
			return false, err
		}
		log.Printf(
			"DNS lookup failed for %s (attempt %d/%d): %v. Retrying in %v",
			domain,
			attempt+1,
			maxRetries+1,
			err,
			delay,
		)

		time.Sleep(delay)
	}

	return false, lastErr
}

func VerifyBatch(emails []string) []bool {
	results := make([]bool, len(emails))

	// Collect unique domains.
	domainIndexes := make(map[string][]int)

	for i, email := range emails {
		parts := strings.Split(email, "@")

		if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
			continue
		}

		domain := strings.ToLower(parts[1])
		domainIndexes[domain] = append(domainIndexes[domain], i)
	}

	// Prepare unique domain jobs.
	domains := make([]string, 0, len(domainIndexes))

	for domain := range domainIndexes {
		domains = append(domains, domain)
	}

	const workers = 80

	type Job struct {
		Index  int
		Domain string
	}

	jobs := make(chan Job)
	mxResults := make([]bool, len(domains))

	var wg sync.WaitGroup

	// Start workers.
	for w := 0; w < workers; w++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for job := range jobs {
				hasMX, err := lookupMXWithRetry(job.Domain, 3)

				if err != nil {
					log.Printf(
						"DNS verification failed for %s: %v",
						job.Domain,
						err,
					)
					continue
				}

				mxResults[job.Index] = hasMX
			}
		}()
	}

	// Dispatch unique domains.
	for i, domain := range domains {
		jobs <- Job{
			Index:  i,
			Domain: domain,
		}
	}

	close(jobs)
	wg.Wait()

	// Apply domain results to individual emails.
	for i, domain := range domains {
		indexes := domainIndexes[domain]

		for _, emailIndex := range indexes {
			results[emailIndex] = mxResults[i]
		}
	}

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
