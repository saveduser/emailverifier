package recordchecker

import (
	"context"
	"fmt"
	"net"
	"strings"
	"testing"
)

func benchResolver() Resolver {
	return &stubResolver{
		mxFn: func(_ context.Context, name string) ([]*net.MX, error) {
			return mxRecords("mx." + name + "."), nil
		},
	}
}

func benchEmails(n int, mode string) []string {
	emails := make([]string, n)
	var b strings.Builder

	for i := 0; i < n; i++ {
		b.Reset()
		b.WriteString("user")
		fmt.Fprint(&b, i)
		b.WriteString("@")

		switch mode {
		case "same-domain":
			b.WriteString("example.com")
		case "unique-domains":
			fmt.Fprintf(&b, "d%d.example.com", i)
		case "mixed-valid-invalid":
			if i%2 == 0 {
				fmt.Fprintf(&b, "d%d.example.com", i)
			} else {
				b.WriteString("not-an-email")
			}
		default:
			b.WriteString("example.com")
		}

		emails[i] = b.String()
	}
	return emails
}

// BenchmarkVerifyBatch measures batch throughput with a zero-latency mock
// resolver. These numbers isolate concurrency, deduplication and allocation
// costs; they do not reflect real DNS latency or resolver caching.
func BenchmarkVerifyBatch(b *testing.B) {
	sizes := []int{100, 1000, 5000, 10000}
	modes := []string{"same-domain", "unique-domains", "mixed-valid-invalid"}

	for _, mode := range modes {
		for _, size := range sizes {
			name := fmt.Sprintf("%s/%d", mode, size)
			b.Run(name, func(b *testing.B) {
				emails := benchEmails(size, mode)

				opts := DefaultOptions()
				opts.Resolver = benchResolver()

				b.ReportAllocs()
				b.ResetTimer()

				for i := 0; i < b.N; i++ {
					results, err := VerifyBatchContext(context.Background(), emails, opts)
					if err != nil {
						b.Fatalf("unexpected error: %v", err)
					}
					if len(results) != len(emails) {
						b.Fatalf("got %d results, want %d", len(results), len(emails))
					}
				}
			})
		}
	}
}
