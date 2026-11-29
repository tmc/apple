package main

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/golang-jwt/jwt/v5"
)

func TestAppsList(t *testing.T) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/v1/apps" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL)
		}
		token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		_, err := jwt.Parse(token, func(token *jwt.Token) (interface{}, error) {
			if token.Header["kid"] != "test-key" {
				t.Errorf("unexpected key ID: %v", token.Header["kid"])
			}
			return &key.PublicKey, nil
		}, jwt.WithValidMethods([]string{"ES256"}), jwt.WithIssuer("test-issuer"), jwt.WithAudience(tokenAudience))
		if err != nil {
			t.Errorf("invalid authorization: %v", err)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"data":[{"type":"apps","id":"123","attributes":{"name":"Example"}}]}`)
	}))
	defer server.Close()

	oldClient, oldPrinter, oldAll := apiClient, printer, flagAll
	t.Cleanup(func() { apiClient, printer, flagAll = oldClient, oldPrinter, oldAll })
	apiClient = newAPIClient(&TokenGenerator{keyID: "test-key", issuerID: "test-issuer", privateKey: key}, false)
	apiClient.SetBaseURL(server.URL)
	var output bytes.Buffer
	printer = &Printer{format: FormatJSON, writer: &output}
	flagAll = false
	if err := runAppsList(appsListCmd, nil); err != nil {
		t.Fatal(err)
	}
	var apps []struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(output.Bytes(), &apps); err != nil {
		t.Fatal(err)
	}
	if len(apps) != 1 || apps[0].ID != "123" {
		t.Fatalf("unexpected output: %s", output.Bytes())
	}
}
