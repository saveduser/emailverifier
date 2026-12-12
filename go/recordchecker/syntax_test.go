package recordchecker

import "testing"

func TestParseEmail(t *testing.T) {
	tests := []struct {
		name       string
		email      string
		wantOK     bool
		wantDomain string
	}{
		{name: "normal", email: "user@example.com", wantOK: true, wantDomain: "example.com"},
		{name: "uppercase domain", email: "User@Example.COM", wantOK: true, wantDomain: "example.com"},
		{name: "plus tag", email: "user+tag@example.com", wantOK: true, wantDomain: "example.com"},
		{name: "empty", email: "", wantOK: false},
		{name: "missing at", email: "userexample.com", wantOK: false},
		{name: "multiple at", email: "a@b@example.com", wantOK: false},
		{name: "empty local", email: "@example.com", wantOK: false},
		{name: "empty domain", email: "user@", wantOK: false},
		{name: "display name", email: "User <user@example.com>", wantOK: false},
		{name: "space in local", email: "user name@example.com", wantOK: false},
		{name: "surrounding space", email: " user@example.com", wantOK: false},
		{name: "empty label", email: "user@example..com", wantOK: false},
		{name: "leading hyphen label", email: "user@-example.com", wantOK: false},
		{name: "trailing hyphen label", email: "user@example-.com", wantOK: false},
		{name: "underscore domain", email: "user@bad_domain.com", wantOK: false},
		{name: "trailing dot domain", email: "user@example.com.", wantOK: false},
		{name: "idn domain", email: "user@bücher.de", wantOK: true, wantDomain: "xn--bcher-kva.de"},
		{name: "quoted local with at", email: `"a@b"@example.com`, wantOK: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parsed, ok := parseEmail(tt.email)
			if ok != tt.wantOK {
				t.Fatalf("parseEmail(%q) ok = %v, want %v", tt.email, ok, tt.wantOK)
			}
			if ok && parsed.Domain != tt.wantDomain {
				t.Fatalf("parseEmail(%q) domain = %q, want %q", tt.email, parsed.Domain, tt.wantDomain)
			}
		})
	}
}

func TestValidDomain(t *testing.T) {
	valid := []string{"example.com", "sub.example.com", "localhost", "xn--bcher-kva.de", "a-b.co"}
	for _, domain := range valid {
		if !validDomain(domain) {
			t.Errorf("validDomain(%q) = false, want true", domain)
		}
	}

	invalid := []string{"", ".", "example..com", "-example.com", "example-.com", "bad_domain.com", "exa mple.com"}
	for _, domain := range invalid {
		if validDomain(domain) {
			t.Errorf("validDomain(%q) = true, want false", domain)
		}
	}
}
