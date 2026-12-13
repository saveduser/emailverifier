package spamfilter

import (
	"strings"
	"time"

	"github.com/saveduser/emailverifier/go/httpclient"
)

var builtInDisposableDomains = map[string]struct{}{
	"10minutemail.com":  {},
	"10minutemail.net":  {},
	"burnermail.io":     {},
	"dispostable.com":   {},
	"dropmail.me":       {},
	"emailondeck.com":   {},
	"fakeinbox.com":     {},
	"getairmail.com":    {},
	"getnada.com":       {},
	"guerrillamail.com": {},
	"guerrillamail.net": {},
	"guerrillamail.org": {},
	"harakirimail.com":  {},
	"incognitomail.org": {},
	"mailcatch.com":     {},
	"maildrop.cc":       {},
	"mailinator.com":    {},
	"mailnesia.com":     {},
	"mintemail.com":     {},
	"mohmal.com":        {},
	"mytemp.email":      {},
	"sharklasers.com":   {},
	"spamgourmet.com":   {},
	"temp-mail.io":      {},
	"temp-mail.org":     {},
	"tempail.com":       {},
	"tempmail.com":      {},
	"tempmail.net":      {},
	"tempmailo.com":     {},
	"throwawaymail.com": {},
	"trashmail.com":     {},
	"trashmail.net":     {},
	"yopmail.com":       {},
	"yopmail.fr":        {},
	"yopmail.net":       {},
}

// IsBuiltInDisposable reports whether a domain is in the built-in disposable
// domain set.
func IsBuiltInDisposable(domain string) bool {
	normalized := strings.ToLower(strings.TrimSpace(domain))
	_, exists := builtInDisposableDomains[normalized]
	return exists
}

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
			externalSpamDomains := strings.Split(resp, "\n")
			localSpamDomains = append(localSpamDomains, externalSpamDomains...)
		}
	}
	spamDomainSet := make(map[string]struct{}, len(localSpamDomains))
	for _, domain := range localSpamDomains {
		cleaned := strings.ToLower(strings.TrimSpace(domain))
		if cleaned == "" || strings.HasPrefix(cleaned, "#") {
			continue
		}
		spamDomainSet[cleaned] = struct{}{}
	}
	return &SpamFilter{
		httpClient:           hc,
		checkOnlineSpamLists: checkOnlineSpamLists,
		spamDomains:          spamDomainSet,
	}
}

func (sf *SpamFilter) IsSpammyDomain(domain string) bool {
	if sf == nil {
		return false
	}
	_, exists := sf.spamDomains[strings.ToLower(strings.TrimSpace(domain))]
	return exists
}
