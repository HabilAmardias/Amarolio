package shortenurls

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestGetUserLinksDecodesAmaryCursor(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/api/v1/me/url" {
			t.Errorf("path = %s, want /api/v1/me/url", r.URL.Path)
		}
		if got := r.Header.Get("x-user-id"); got != "user-1" {
			t.Errorf("x-user-id = %q, want user-1", got)
		}
		if got := r.URL.Query().Get("limit"); got != "6" {
			t.Errorf("limit = %q, want 6 (page size + 1 lookahead)", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"success": true,
			"data": {
				"entries": [{
					"id": 11,
					"user_id": "user-1",
					"short_url": "https://amary.id/abc",
					"code": "abc",
					"url": "https://example.com",
					"created_at": "2026-01-01T00:00:00Z",
					"expired_at": null
				}],
				"page_info": {"next_last_id": 11, "limit": 6}
			}
		}`))
	}))
	defer srv.Close()

	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatalf("parse test server url: %v", err)
	}
	svc := NewShortenURLService(u.Scheme+"://"+u.Hostname(), u.Port())

	entries, nextLastID, limit, err := svc.GetUserLinks("user-1", nil, 6)
	if err != nil {
		t.Fatalf("GetUserLinks: %v", err)
	}
	if len(entries) != 1 || entries[0].ID != 11 {
		t.Fatalf("entries = %+v", entries)
	}
	if nextLastID != 11 {
		t.Errorf("next_last_id = %d, want 11", nextLastID)
	}
	if limit != 6 {
		t.Errorf("limit = %d, want 6", limit)
	}
}
