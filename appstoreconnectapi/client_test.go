package appstoreconnectapi_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	asc "github.com/tmc/apple/appstoreconnectapi"
)

func TestListApps(t *testing.T) {
	for _, tt := range []struct {
		name   string
		status int
		body   string
	}{
		{"success", 200, `{"data":[{"type":"apps","id":"123","attributes":{"name":"Example"}}]}`},
		{"unauthorized", 401, `{"errors":[{"status":"401","code":"NOT_AUTHORIZED","title":"Unauthorized"}]}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "GET" || r.URL.Path != "/v1/apps" || r.URL.Query().Get("limit") != "5" {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.status)
				fmt.Fprint(w, tt.body)
			}))
			defer server.Close()
			client := asc.NewClient(server.Client())
			client.SetBaseURL(server.URL)
			limit := 5
			resp, err := client.ListApps(context.Background(), &asc.ListAppsParams{Limit: &limit})
			if tt.status != 200 {
				var apiErr *asc.APIError
				if !errors.As(err, &apiErr) || !apiErr.IsUnauthorized() {
					t.Fatalf("got %v, want unauthorized API error", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if len(resp.Data) != 1 || resp.Data[0].ID != "123" {
				t.Fatalf("unexpected apps: %+v", resp.Data)
			}
		})
	}
}

func ExampleNewClient() {
	client := asc.NewClient(http.DefaultClient)
	fmt.Printf("%T\n", client)
	// Output: *appstoreconnectapi.Client
}
