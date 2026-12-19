package transactions

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

const testUserID = "11111111-1111-1111-1111-111111111111"

func newTestService(t *testing.T, handler http.HandlerFunc) *TransactionServiceImpl {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatalf("parse test server url: %v", err)
	}
	return NewTransactionService(u.Scheme+"://"+u.Hostname(), u.Port())
}

func TestGetTransactionListForwardsRequest(t *testing.T) {
	lastID := "22222222-2222-2222-2222-222222222222"
	svc := newTestService(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/api/v1/transactions" {
			t.Errorf("path = %s, want /api/v1/transactions", r.URL.Path)
		}
		if got := r.Header.Get("x-user-id"); got != testUserID {
			t.Errorf("x-user-id = %q, want %q", got, testUserID)
		}
		if got := r.URL.Query().Get("limit"); got != "25" {
			t.Errorf("limit = %q, want 25", got)
		}
		if got := r.URL.Query().Get("last_id"); got != lastID {
			t.Errorf("last_id = %q, want %q", got, lastID)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"success": true,
			"data": {
				"entries": [{
					"id": "33333333-3333-3333-3333-333333333333",
					"amount": 150000,
					"user_id": "` + testUserID + `",
					"description": "salary",
					"transaction_category_id": null,
					"transaction_category_name": null
				}],
				"page_info": {"limit": 25, "next_last_id": "33333333-3333-3333-3333-333333333333"}
			}
		}`))
	})

	list, err := svc.GetTransactionList(testUserID, &lastID, 25)
	if err != nil {
		t.Fatalf("GetTransactionList: %v", err)
	}
	if len(list.Entries) != 1 {
		t.Fatalf("entries = %d, want 1", len(list.Entries))
	}
	if list.Entries[0].Amount != 150000 {
		t.Errorf("amount = %d, want 150000", list.Entries[0].Amount)
	}
	if list.PageInfo.NextLastID != "33333333-3333-3333-3333-333333333333" {
		t.Errorf("next_last_id = %q", list.PageInfo.NextLastID)
	}
}

func TestCreateForwardsBodyAndStatus(t *testing.T) {
	categoryID := "44444444-4444-4444-4444-444444444444"
	svc := newTestService(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("content-type = %q, want application/json", r.Header.Get("Content-Type"))
		}
		var body CreateTransactionBody
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode body: %v", err)
		}
		if body.Amount != 25000 || body.Description != "lunch" {
			t.Errorf("body = %+v", body)
		}
		if body.TransactionCategoryID == nil || *body.TransactionCategoryID != categoryID {
			t.Errorf("transaction_category_id = %v", body.TransactionCategoryID)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{
			"success": true,
			"data": {
				"id": "55555555-5555-5555-5555-555555555555",
				"amount": 25000,
				"user_id": "` + testUserID + `",
				"description": "lunch",
				"transaction_category_id": "` + categoryID + `",
				"transaction_category_name": "food"
			}
		}`))
	})

	detail, err := svc.Create(testUserID, 25000, &categoryID, "lunch")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if detail.Description != "lunch" {
		t.Errorf("description = %q, want lunch", detail.Description)
	}
	if detail.TransactionCategoryName == nil || *detail.TransactionCategoryName != "food" {
		t.Errorf("category name = %v", detail.TransactionCategoryName)
	}
}

func TestGetDashboardForwardsTimezone(t *testing.T) {
	svc := newTestService(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/transactions/dashboard" {
			t.Errorf("path = %s", r.URL.Path)
		}
		var body DashboardBody
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode body: %v", err)
		}
		if body.Timezone != "Asia/Jakarta" {
			t.Errorf("timezone = %q, want Asia/Jakarta", body.Timezone)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"success": true,
			"data": {
				"today_income": 100,
				"today_expense": 20,
				"this_week_income": 200,
				"this_week_expense": 40,
				"this_month_income": 300,
				"this_month_expense": 60,
				"today_income_grouped_by_category": [],
				"today_expense_grouped_by_category": [],
				"this_week_income_grouped_by_category": [],
				"this_week_expense_grouped_by_category": [],
				"this_month_income_grouped_by_category": [],
				"this_month_expense_grouped_by_category": []
			}
		}`))
	})

	dashboard, err := svc.GetDashboard(testUserID, "Asia/Jakarta")
	if err != nil {
		t.Fatalf("GetDashboard: %v", err)
	}
	if dashboard.TodayIncome != 100 || dashboard.ThisMonthExpense != 60 {
		t.Errorf("dashboard = %+v", dashboard)
	}
}

func TestCallPropagatesAmarfinError(t *testing.T) {
	svc := newTestService(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{
			"success": false,
			"data": {"detail": "invalid id", "error_code": 40001}
		}`))
	})

	if _, err := svc.GetDetail(testUserID, "not-a-uuid"); err == nil {
		t.Fatal("expected error, got nil")
	}
}
