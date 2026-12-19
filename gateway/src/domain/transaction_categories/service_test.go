package transactioncategories

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

const testUserID = "11111111-1111-1111-1111-111111111111"

func newTestService(t *testing.T, handler http.HandlerFunc) *TransactionCategoryServiceImpl {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatalf("parse test server url: %v", err)
	}
	return NewTransactionCategoryService(u.Scheme+"://"+u.Hostname(), u.Port())
}

func TestGetListForwardsQuery(t *testing.T) {
	svc := newTestService(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v1/categories" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("x-user-id"); got != testUserID {
			t.Errorf("x-user-id = %q, want %q", got, testUserID)
		}
		if got := r.URL.Query().Get("page"); got != "2" {
			t.Errorf("page = %q, want 2", got)
		}
		if got := r.URL.Query().Get("limit"); got != "10" {
			t.Errorf("limit = %q, want 10", got)
		}
		if got := r.URL.Query().Get("category_name"); got != "food & drink" {
			t.Errorf("category_name = %q, want %q", got, "food & drink")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"success": true,
			"data": {
				"entries": [{"id": "66666666-6666-6666-6666-666666666666", "category_name": "food_drink"}],
				"page_info": {"page": 2, "limit": 10, "filter_by": [{"name": "search", "value": "food & drink"}]}
			}
		}`))
	})

	name := "food & drink"
	list, err := svc.GetList(testUserID, &name, 2, 10)
	if err != nil {
		t.Fatalf("GetList: %v", err)
	}
	if len(list.Entries) != 1 || list.Entries[0].CategoryName != "food_drink" {
		t.Errorf("entries = %+v", list.Entries)
	}
	if list.PageInfo.Page != 2 || list.PageInfo.Limit != 10 {
		t.Errorf("page_info = %+v", list.PageInfo)
	}
	if len(list.PageInfo.FilterBy) != 1 || list.PageInfo.FilterBy[0].Name != "search" {
		t.Errorf("filter_by = %+v", list.PageInfo.FilterBy)
	}
}
