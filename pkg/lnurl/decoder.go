package lnurl

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"strings"

	"github.com/fiatjaf/go-lnurl"
)

// DecodedLNURL represents a decoded LNURL with its components
type DecodedLNURL struct {
	Original string `json:"original"`
	URL      string `json:"url"`
	Domain   string `json:"domain"`
	Path     string `json:"path"`
	Query    string `json:"query,omitempty"`
	Hash     string `json:"hash"`
}

// Decode decodes an LNURL using the go-lnurl library and returns its components
func Decode(lnurlStr string) (*DecodedLNURL, error) {
	// Remove any whitespace
	lnurlStr = strings.TrimSpace(lnurlStr)

	// Use go-lnurl library to decode
	decodedURL, err := lnurl.LNURLDecode(lnurlStr)
	if err != nil {
		return nil, fmt.Errorf("failed to decode LNURL: %w", err)
	}

	// Parse the decoded URL for additional information
	parsedURL, err := url.Parse(decodedURL)
	if err != nil {
		return nil, fmt.Errorf("invalid decoded URL: %w", err)
	}

	// Generate hash of the original LNURL for identification
	hash := sha256.Sum256([]byte(lnurlStr))

	return &DecodedLNURL{
		Original: lnurlStr,
		URL:      decodedURL,
		Domain:   parsedURL.Host,
		Path:     parsedURL.Path,
		Query:    parsedURL.RawQuery,
		Hash:     hex.EncodeToString(hash[:8]), // First 8 bytes as hex
	}, nil
}

// IsValidLNURL performs basic validation on an LNURL string
func IsValidLNURL(lnurlStr string) bool {
	_, err := Decode(lnurlStr)
	return err == nil
}

// Encode creates an LNURL from a URL string using the go-lnurl library
func Encode(urlStr string) (string, error) {
	// Validate the URL first
	parsedURL, err := url.Parse(urlStr)
	if err != nil {
		return "", fmt.Errorf("invalid URL: %w", err)
	}

	// Ensure it's HTTPS
	if parsedURL.Scheme != "https" {
		return "", fmt.Errorf("URL must use HTTPS scheme, got: %s", parsedURL.Scheme)
	}

	// Use go-lnurl library to encode
	encoded, err := lnurl.LNURLEncode(urlStr)
	if err != nil {
		return "", fmt.Errorf("failed to encode LNURL: %w", err)
	}

	return encoded, nil
}
