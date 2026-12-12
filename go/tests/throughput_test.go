//go:build integration

package test_go_pointers

import (
	"archive/zip"
	"encoding/csv"
	"fmt"
	"io"
	"net/http"
	"os"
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

			domain := strings.TrimSpace(record[1])

			if domain == "" {
				continue
			}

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

func TestThroughputTest(t *testing.T) {
	// Load 50,000 domains from the Cisco Umbrella dataset.
	domains, err := FetchUmbrellaDomains(100)
	if err != nil {
		t.Fatalf("failed to load domain list: %v", err)
	}

	if len(domains) == 0 {
		t.Fatal("no domains loaded")
	}

	emails := make([]string, 0, len(domains)*2)

	// Candidate emails using real-world domains.
	for i, domain := range domains {
		emails = append(emails,
			fmt.Sprintf("test%d@%s", i, domain),
		)
	}

	// Deliberately invalid domains.
	for i := range domains {
		emails = append(emails,
			fmt.Sprintf("test%d@nonexistent-%d.invalid", i, i),
		)
	}

	t.Logf("Loaded %d domains; testing %d emails", len(domains), len(emails))

	start := time.Now()

	results := recordchecker.VerifyBatch(emails)

	elapsed := time.Since(start)

	validCount := 0
	invalidCount := 0

	for _, valid := range results {
		if valid {
			validCount++
		} else {
			invalidCount++
		}
	}

	t.Logf("Total emails: %d", len(emails))
	t.Logf("Valid: %d", validCount)
	t.Logf("Invalid: %d", invalidCount)
	t.Logf("Time taken: %v", elapsed)
	t.Logf("Throughput: %.2f emails/sec",
		float64(len(emails))/elapsed.Seconds(),
	)
}
