package dto

import (
	"encoding/json"
	"testing"
)

func TestCursorPaginationShape(t *testing.T) {
	res := PaginateRes[string, int64]{
		Entries:  []string{"a"},
		PageInfo: PageInfo[int64]{NextLastID: 7, Limit: 25},
	}
	b, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"entries":["a"],"page_info":{"next_last_id":7,"limit":25}}`
	if string(b) != want {
		t.Fatalf("got  %s\nwant %s", b, want)
	}
}

func TestOffsetPaginationShape(t *testing.T) {
	res := PaginateOffsetRes[string]{
		Entries: []string{"a"},
		PageInfo: PageInfo[string]{
			Page:     2,
			Limit:    10,
			FilterBy: []FilterBy{{Name: "search", Value: "x"}},
		},
	}
	b, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"entries":["a"],"page_info":{"page":2,"limit":10,"filter_by":[{"name":"search","value":"x"}]}}`
	if string(b) != want {
		t.Fatalf("got  %s\nwant %s", b, want)
	}
}

func TestEmptyCursorIsOmitted(t *testing.T) {
	res := PaginateRes[string, int64]{
		Entries:  []string{},
		PageInfo: PageInfo[int64]{Limit: 25},
	}
	b, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"entries":[],"page_info":{"limit":25}}`
	if string(b) != want {
		t.Fatalf("got  %s\nwant %s", b, want)
	}
}
