package spamfilter

import (
	"strings"
	"time"

	"github.com/saveduser/emailverifier/go/httpclient"
)

type SpamFilter struct {
	httpClient  *httpclient.HttpClient
	localOnly   bool
	spamDomains []string
}

func NewSpamFilter(hc *httpclient.HttpClient, localOnly bool, spamDomains ...string) *SpamFilter {
	if hc == nil {
		hc = httpclient.NewHttpClient(5 * time.Second)
	}
	//check against external source if not local only
	if !localOnly {
		// Example: Fetch from an external source (this is a placeholder)
		// In a real implementation, you would fetch the list of spammy domains from a reliable source.
		resp, err := hc.Get("https://github.com/fabriziosalmi/blacklists/releases/download/latest/blacklist.txt")
		if err == nil {
			// Assume resp is txt containing a list of spammy domains
			var externalSpamDomains []string

			externalSpamDomains = strings.Split(resp, "\n")
			spamDomains = append(spamDomains, externalSpamDomains...)

		}
	}
	return &SpamFilter{
		httpClient:  hc,
		localOnly:   localOnly,
		spamDomains: spamDomains,
	}
}

func (sf *SpamFilter) IsSpammyDomain(domain string) bool {
	for _, spamDomain := range sf.spamDomains {
		if spamDomain == domain {
			return true
		}
	}

	return false
}
