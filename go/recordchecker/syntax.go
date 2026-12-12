package recordchecker

import (
	"net/mail"
	"strings"

	"golang.org/x/net/idna"
)

// parsedEmail is the result of splitting and validating an address.
type parsedEmail struct {
	Original string
	Local    string
	Domain   string // lower-case ASCII / punycode, safe to pass to DNS
}

// parseEmail validates an address and extracts its local part and domain.
//
// It intentionally does not use strings.Split: quoted local parts may contain
// "@". Domain names are validated and normalized to ASCII (punycode) so
// internationalized domains can be resolved.
func parseEmail(email string) (parsedEmail, bool) {
	if email == "" || email != strings.TrimSpace(email) {
		return parsedEmail{}, false
	}
	if len(email) > 254 {
		return parsedEmail{}, false
	}

	// mail.ParseAddress performs a substantially more thorough check than a
	// split on "@", including quoted local parts and display names.
	addr, err := mail.ParseAddress(email)
	if err != nil {
		return parsedEmail{}, false
	}
	// Reject display names and angle-bracket forms: we only accept a bare
	// address so the value we return matches what the caller supplied.
	if addr.Name != "" || addr.Address != email {
		return parsedEmail{}, false
	}

	at := strings.LastIndex(email, "@")
	if at <= 0 || at >= len(email)-1 {
		return parsedEmail{}, false
	}

	local := email[:at]
	domain := email[at+1:]

	if len(local) > 64 {
		return parsedEmail{}, false
	}
	for _, r := range local {
		if r <= ' ' || r == 0x7f {
			return parsedEmail{}, false
		}
	}

	domain = strings.TrimSuffix(domain, ".")
	if domain == "" {
		return parsedEmail{}, false
	}

	ascii, err := idna.Lookup.ToASCII(strings.ToLower(domain))
	if err != nil || ascii == "" {
		return parsedEmail{}, false
	}
	if !validDomain(ascii) {
		return parsedEmail{}, false
	}

	return parsedEmail{Original: email, Local: local, Domain: ascii}, true
}

// validDomain checks the LDH (letters, digits, hyphen) rules for each label.
// Internal domains without a dot are accepted; they are still resolvable.
func validDomain(domain string) bool {
	if domain == "" || len(domain) > 253 {
		return false
	}

	for _, label := range strings.Split(domain, ".") {
		if label == "" || len(label) > 63 {
			return false
		}
		if label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for i := 0; i < len(label); i++ {
			c := label[i]
			if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-' {
				continue
			}
			return false
		}
	}
	return true
}
