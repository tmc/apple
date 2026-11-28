package main

import (
	"net/http"
	"time"

	asc "github.com/tmc/apple/appstoreconnectapi"
	"golang.org/x/time/rate"
)

// newAPIClient creates a new API client with auth, rate limiting, and optional debug logging.
func newAPIClient(tokenGen *TokenGenerator, debug bool) *asc.Client {
	base := http.RoundTripper(http.DefaultTransport)
	if debug {
		base = &debugTransport{base: base}
	}
	base = &rateLimitTransport{
		limiter: rate.NewLimiter(rate.Limit(10), 1),
		base:    base,
	}
	base = &tokenTransport{
		tokenGen: tokenGen,
		base:     base,
	}
	httpClient := &http.Client{
		Transport: base,
		Timeout:   30 * time.Second,
	}
	return asc.NewClient(httpClient)
}
