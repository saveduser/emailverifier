package spamfilter

import (
	"strings"
	"time"

	"github.com/saveduser/emailverifier/go/httpclient"
)

type SpamFilter struct {
	httpClient           *httpclient.HttpClient
	checkOnlineSpamLists bool
	spamDomains          map[string]struct{}
}

// NewSpamFilter creates a new SpamFilter instance.
// checks against external source if not local only
// currenltly using https://github.com/fabriziosalmi/blacklists/releases/download/latest/blacklist.txt
func NewSpamFilter(checkOnlineSpamLists bool, localSpamDomains ...string) *SpamFilter {
	hc := httpclient.NewHttpClient(5 * time.Second)

	//check against external source if not local only
	if checkOnlineSpamLists {
		// Example: Fetch from an external source (this is a placeholder)
		// In a real implementation, you would fetch the list of spammy domains from a reliable source.
		resp, err := hc.Get("https://github.com/fabriziosalmi/blacklists/releases/download/latest/blacklist.txt")
		if err == nil {
			// Assume resp is txt containing a list of spammy domains
			var externalSpamDomains []string

			externalSpamDomains = strings.Split(resp, "\n")
			localSpamDomains = append(localSpamDomains, externalSpamDomains...)

		}
	}
	spamDomainSet := make(map[string]struct{})
	for _, domain := range localSpamDomains {
		spamDomainSet[domain] = struct{}{}
	}
	return &SpamFilter{
		httpClient:           hc,
		checkOnlineSpamLists: checkOnlineSpamLists,
		spamDomains:          spamDomainSet,
	}
}

func (sf *SpamFilter) IsSpammyDomain(domain string) bool {
	_, exists := sf.spamDomains[domain]
	return exists
}
