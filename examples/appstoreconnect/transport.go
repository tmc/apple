package main

import (
	"fmt"
	"net/http"

	"golang.org/x/time/rate"
)

// tokenTransport adds Bearer token auth to requests.
type tokenTransport struct {
	tokenGen *TokenGenerator
	base     http.RoundTripper
}

func (t *tokenTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	token, err := t.tokenGen.Token()
	if err != nil {
		return nil, fmt.Errorf("get token: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	return t.base.RoundTrip(req)
}

// rateLimitTransport applies client-side rate limiting.
type rateLimitTransport struct {
	limiter *rate.Limiter
	base    http.RoundTripper
}

func (t *rateLimitTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if err := t.limiter.Wait(req.Context()); err != nil {
		return nil, fmt.Errorf("rate limit: %w", err)
	}
	return t.base.RoundTrip(req)
}

// debugTransport logs request/response details.
type debugTransport struct {
	base http.RoundTripper
}

func (t *debugTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	fmt.Printf(">>> %s %s\n", req.Method, req.URL)
	resp, err := t.base.RoundTrip(req)
	if err != nil {
		return nil, err
	}
	fmt.Printf("<<< Status: %d\n", resp.StatusCode)
	return resp, nil
}
