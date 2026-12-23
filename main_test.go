package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFetch(t *testing.T) {
	const result = `{"cloud":"aws","role":"onboarding-user","source":{"url":"https://example.com/public-doc","fetched":"2026-10-09"},"count":0,"lists":{"permissions":[]}}`
	for _, tc := range []struct {
		name       string
		status     int
		body, want string
	}{
		{"valid", 200, result, ""},
		{"wrong target", 200, strings.Replace(result, "onboarding-user", "other", 1), "does not match"},
		{"missing", 200, `{"cloud":"aws","role":"onboarding-user"}`, "missing expected"},
		{"invalid JSON", 200, "{", "unexpected end"},
		{"rate limit", 429, "read later", "HTTP 429"},
		{"redirect", 301, "", "HTTP 301"},
		{"oversized", 200, strings.Repeat("x", 1<<20+1), "exceeded"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/v1/nc2/permissions/aws/onboarding-user" || r.Method != http.MethodGet {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL)
				}
				w.WriteHeader(tc.status)
				fmt.Fprint(w, tc.body)
			}))
			defer s.Close()
			_, err := fetch(context.Background(), s.URL, s.Client(), "aws", "onboarding-user")
			if tc.want == "" && err != nil {
				t.Fatal(err)
			}
			if tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
				t.Fatalf("want %q, got %v", tc.want, err)
			}
		})
	}
}
func TestUnsupportedCombination(t *testing.T) {
	if _, err := fetch(context.Background(), "", nil, "gcp", "onboarding-user"); err == nil {
		t.Fatal("invalid combination accepted")
	}
}
