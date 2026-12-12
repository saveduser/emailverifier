//go:build integration

package test_go_pointers

import (
	"archive/zip"
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/saveduser/emailverifier/go/recordchecker"
)

const datasetURL = "https://s3-us-west-1.amazonaws.com/umbrella-static/top-1m.csv.zip"

func FetchUmbrellaDomains(limit int) ([]string, error) {
	resp, err := http.Get(datasetURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download failed: %s", resp.Status)
	}

	zipData, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	tmpFile, err := os.CreateTemp("", "umbrella-*.zip")
	if err != nil {
		return nil, err
	}
	defer os.Remove(tmpFile.Name())
	defer tmpFile.Close()

	if _, err := tmpFile.Write(zipData); err != nil {
		return nil, err
	}

	if err := tmpFile.Close(); err != nil {
		return nil, err
	}

	reader, err := zip.OpenReader(tmpFile.Name())
	if err != nil {
		return nil, err
	}
	defer reader.Close()

	var domains []string
	seen := make(map[string]struct{})

	for _, file := range reader.File {
		if !strings.HasSuffix(file.Name, ".csv") {
			continue
		}

		rc, err := file.Open()
		if err != nil {
			return nil, err
		}

		csvReader := csv.NewReader(rc)

		for {
			record, err := csvReader.Read()
			if err == io.EOF {
				break
			}
			if err != nil {
				rc.Close()
				return nil, err
			}

			if len(record) < 2 {
				continue
			}

			domain := strings.ToLower(strings.TrimSpace(record[1]))

			if domain == "" {
				continue
			}
			if _, exists := seen[domain]; exists {
				continue
			}
			seen[domain] = struct{}{}

			domains = append(domains, domain)

			if limit > 0 && len(domains) >= limit {
				break
			}
		}

		rc.Close()
		break
	}

	return domains, nil
}

func envPositiveInt(key string, fallback int) int {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	val, err := strconv.Atoi(raw)
	if err != nil || val < 1 {
		return fallback
	}
	return val
}

// throughputScale mirrors the Python/Node benchmarks: 10,000 emails across 100
// unique domains by default. Override with THROUGHPUT_EMAILS / THROUGHPUT_DOMAINS.
func throughputScale() (emailCount, uniqueDomains int) {
	emailCount = envPositiveInt("THROUGHPUT_EMAILS", 0)
	if emailCount == 0 {
		emailCount = envPositiveInt("THROUGHPUT_LIMIT", 10000)
	}
	uniqueDomains = envPositiveInt("THROUGHPUT_DOMAINS", 100)
	return emailCount, uniqueDomains
}

func TestThroughputTest(t *testing.T) {
	// Load domains from the Cisco Umbrella dataset and cycle email addresses
	// across a fixed pool of unique domains (half real, half .invalid), matching
	// the Python/Node benchmarks.
	emailCount, uniqueDomains := throughputScale()
	realCount := 1
	if uniqueDomains > 1 {
		realCount = uniqueDomains / 2
		if realCount < 1 {
			realCount = 1
		}
	}
	invalidCount := uniqueDomains - realCount

	realDomains, err := FetchUmbrellaDomains(realCount)
	if err != nil {
		t.Fatalf("failed to load domain list: %v", err)
	}

	if len(realDomains) == 0 {
		t.Fatal("no domains loaded")
	}

	domainPool := make([]string, 0, len(realDomains)+invalidCount)
	domainPool = append(domainPool, realDomains...)
	for i := 0; i < invalidCount; i++ {
		domainPool = append(domainPool, fmt.Sprintf("nonexistent-%d.invalid", i))
	}

	emails := make([]string, emailCount)
	for i := 0; i < emailCount; i++ {
		emails[i] = fmt.Sprintf("test%d@%s", i, domainPool[i%len(domainPool)])
	}

	t.Logf("Loaded %d unique domains (%d real, %d invalid); testing %d emails",
		len(domainPool), len(realDomains), invalidCount, len(emails))

	start := time.Now()

	results, err := recordchecker.VerifyBatchContext(
		context.Background(),
		emails,
		recordchecker.DefaultOptions(),
	)
	if err != nil {
		t.Fatalf("batch verification failed: %v", err)
	}

	elapsed := time.Since(start)

	validCount := 0
	statusCounts := make(map[recordchecker.Status]int)
	errorSamples := make([]string, 0, 3)

	for _, res := range results {
		if res.IsValid {
			validCount++
		}
		statusCounts[res.Status]++
		if res.Error != "" && len(errorSamples) < 3 {
			errorSamples = append(errorSamples, res.Email+": "+res.Error)
		}
	}

	invalidResultCount := len(results) - validCount

	t.Logf("Total emails: %d", len(emails))
	t.Logf("Valid: %d", validCount)
	t.Logf("Invalid: %d", invalidResultCount)
	t.Logf("Status breakdown:")
	for _, status := range []recordchecker.Status{
		recordchecker.StatusValid,
		recordchecker.StatusInvalidSyntax,
		recordchecker.StatusDomainNotFound,
		recordchecker.StatusNoMX,
		recordchecker.StatusDNSFailure,
		recordchecker.StatusTimeout,
		recordchecker.StatusCancelled,
	} {
		if statusCounts[status] > 0 {
			t.Logf("  %-16s %d", status, statusCounts[status])
		}
	}
	if len(errorSamples) > 0 {
		t.Logf("Error samples:")
		for _, sample := range errorSamples {
			t.Logf("  %s", sample)
		}
	}
	t.Logf("Time taken: %v", elapsed)
	t.Logf("Throughput: %.2f emails/sec",
		float64(len(emails))/elapsed.Seconds(),
	)
}
