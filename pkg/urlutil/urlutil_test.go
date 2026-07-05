package urlutil

import (
	"testing"
)

func TestNormalize(t *testing.T) {
	baseURL := "https://example.com/path/to/page"

	tests := []struct {
		name    string
		rawURL  string
		want    string
		wantErr bool
	}{
		{"absolute URL", "https://example.com/other", "https://example.com/other", false},
		{"relative URL", "/contact", "https://example.com/contact", false},
		{"relative URL without slash", "about", "https://example.com/path/to/about", false},
		{"with fragment", "https://example.com/page#section", "https://example.com/page", false},
		{"mailto scheme", "mailto:test@example.com", "", false},
		{"javascript scheme", "javascript:void(0)", "", false},
		{"invalid URL", "http://a b.com", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Normalize(tt.rawURL, baseURL)
			if (err != nil) != tt.wantErr {
				t.Errorf("Normalize() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("Normalize() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsSameDomain(t *testing.T) {
	baseURL := "https://example.com/page"

	tests := []struct {
		name      string
		targetURL string
		want      bool
	}{
		{"same domain, different path", "https://example.com/other", true},
		{"same domain, http scheme", "http://example.com/other", true},
		{"subdomain", "https://sub.example.com", false},
		{"different domain", "https://google.com", false},
		{"invalid target URL", "http://a b.com", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsSameDomain(tt.targetURL, baseURL); got != tt.want {
				t.Errorf("IsSameDomain() = %v, want %v", got, tt.want)
			}
		})
	}
}
