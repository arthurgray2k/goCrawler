package urlutil

import (
	"net/url"
	"strings"
)

// Normalize parses and normalizes a raw URL string relative to a base URL.
// It resolves relative paths, removes fragments, and ignores non-http/https schemes.
// Returns an empty string if the scheme is not http or https.
func Normalize(rawURL, baseURL string) (string, error) {
	base, err := url.Parse(baseURL)
	if err != nil {
		return "", err
	}

	u, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}

	// Resolve reference if it's a relative URL
	u = base.ResolveReference(u)

	// Ignore non-http/https schemes (e.g., mailto:, javascript:)
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", nil
	}

	// Ignore fragments
	u.Fragment = ""

	return u.String(), nil
}

// IsSameDomain checks if the target URL shares the same host as the base URL.
func IsSameDomain(targetURL, baseURL string) bool {
	base, err := url.Parse(baseURL)
	if err != nil {
		return false
	}

	target, err := url.Parse(targetURL)
	if err != nil {
		return false
	}

	return strings.EqualFold(base.Hostname(), target.Hostname())
}
