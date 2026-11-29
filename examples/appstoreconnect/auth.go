package main

import (
	"crypto/ecdsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	tokenAudience   = "appstoreconnect-v1"
	tokenExpiration = 20 * time.Minute
)

// TokenGenerator generates and caches JWT tokens for App Store Connect API.
type TokenGenerator struct {
	keyID      string
	issuerID   string
	privateKey *ecdsa.PrivateKey

	mu          sync.Mutex
	cachedToken string
	expiresAt   time.Time
}

// NewTokenGenerator creates a token generator from a config profile.
func NewTokenGenerator(profile *ConfigProfile) (*TokenGenerator, error) {
	keyData, err := profile.GetPrivateKey()
	if err != nil {
		return nil, err
	}

	privateKey, err := parsePrivateKey(keyData)
	if err != nil {
		return nil, err
	}

	return &TokenGenerator{
		keyID:      profile.KeyID,
		issuerID:   profile.IssuerID,
		privateKey: privateKey,
	}, nil
}

// Token returns a valid JWT token, generating a new one if necessary.
func (g *TokenGenerator) Token() (string, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	// Return cached token if still valid (with 1 minute buffer)
	if g.cachedToken != "" && time.Now().Add(time.Minute).Before(g.expiresAt) {
		return g.cachedToken, nil
	}

	// Generate new token
	now := time.Now()
	exp := now.Add(tokenExpiration)

	token := jwt.NewWithClaims(jwt.SigningMethodES256, jwt.MapClaims{
		"iss": g.issuerID,
		"iat": now.Unix(),
		"exp": exp.Unix(),
		"aud": tokenAudience,
	})
	token.Header["kid"] = g.keyID

	signedToken, err := token.SignedString(g.privateKey)
	if err != nil {
		return "", fmt.Errorf("sign token: %w", err)
	}

	g.cachedToken = signedToken
	g.expiresAt = exp

	return signedToken, nil
}

// parsePrivateKey parses a PEM-encoded ECDSA private key (.p8 file).
func parsePrivateKey(data []byte) (*ecdsa.PrivateKey, error) {
	block, _ := pem.Decode(data)
	if block == nil {
		return nil, fmt.Errorf("failed to decode PEM block")
	}

	// Try PKCS8 first (Apple's format)
	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err == nil {
		if ecKey, ok := key.(*ecdsa.PrivateKey); ok {
			return ecKey, nil
		}
		return nil, fmt.Errorf("key is not ECDSA")
	}

	// Fall back to SEC1 format
	ecKey, err := x509.ParseECPrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("parse private key: %w", err)
	}

	return ecKey, nil
}
