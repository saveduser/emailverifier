package recordchecker

// Status describes the outcome of a verification attempt.
//
// Statuses are domain-level: they describe whether the domain advertises mail
// routing, not whether a specific mailbox exists.
type Status string

const (
	// StatusValid means the domain either advertises MX records or has usable
	// A/AAAA records (SMTP implicit MX fallback).
	StatusValid Status = "valid"
	// StatusInvalidSyntax means the address could not be parsed as an email.
	StatusInvalidSyntax Status = "invalid_syntax"
	// StatusDomainNotFound means the domain definitively does not exist (NXDOMAIN).
	StatusDomainNotFound Status = "domain_not_found"
	// StatusNoMX means the domain exists but advertises neither MX nor usable
	// A/AAAA records, so it cannot receive mail.
	StatusNoMX Status = "no_mx"
	// StatusDNSFailure means DNS resolution failed with a temporary or permanent
	// error, so the result is inconclusive.
	StatusDNSFailure Status = "dns_failure"
	// StatusTimeout means DNS resolution did not finish before the deadline, so
	// the result is inconclusive.
	StatusTimeout Status = "timeout"
	// StatusCancelled means the caller's context was cancelled before the
	// domain could be resolved. It is used for partial batch results.
	StatusCancelled Status = "cancelled"
)

// Result holds the details of a verification attempt.
//
// IsValid only reports domain-level mail routing. It never proves that an
// individual mailbox exists.
type Result struct {
	Email             string `json:"email"`
	IsSyntaxValid     bool   `json:"isSyntaxValid"`
	DomainExists      bool   `json:"domainExists"`
	HasMXRecords      bool   `json:"hasMXRecords"`
	HasAddressRecords bool   `json:"hasAddressRecords,omitempty"`
	IsValid           bool   `json:"isValid"`
	Status            Status `json:"status"`
	Error             string `json:"error,omitempty"`

	// IsDisposable is kept for backward compatibility with VerifyWithSpamFilter.
	IsDisposable bool `json:"isDisposable,omitempty"`
}

// String implements fmt.Stringer for convenient logging in tests.
func (s Status) String() string { return string(s) }
