package server_test

import (
	"net/http"
	"reflect"
	"testing"
)

// TestUserKeyboard: the extra keyboard belongs to the user alone, every role has one, the last document that is sent wins, a document of the
// wrong shape is refused whole, and the user who is deleted takes it along.
func TestUserKeyboard(t *testing.T) {
	base, db := startAccountsServer(t)
	admin := mustLogin(t, base, "admin", "a-long-test-password")
	type block struct {
		ID   string   `json:"id"`
		Name string   `json:"name"`
		Keys []string `json:"keys"`
	}
	type doc struct {
		Blocks []block  `json:"blocks"`
		Slots  []string `json:"slots"`
	}
	var got doc
	if code := admin.do("GET", "/api/keyboard", nil, &got); code != 200 || got.Blocks == nil || len(got.Blocks) != 0 || got.Slots == nil || len(got.Slots) != 0 {
		t.Fatalf("a new user has an empty set (lists, not null): %d %+v", code, got)
	}

	want := doc{Blocks: []block{{ID: "u1", Name: "Vim", Keys: []string{"esc", ":", "/", "cc"}}}, Slots: []string{"u1", "arr", "nav"}}
	if code := admin.do("PUT", "/api/keyboard", want, &got); code != 200 || !reflect.DeepEqual(got, want) {
		t.Fatalf("save: %d %+v", code, got)
	}
	var again doc
	if code := admin.do("GET", "/api/keyboard", nil, &again); code != 200 || !reflect.DeepEqual(again, want) {
		t.Fatalf("read back: %d %+v", code, again)
	}
	// the last one wins, whole
	next := doc{Blocks: []block{}, Slots: []string{"ctl", "nav", "con"}}
	if code := admin.do("PUT", "/api/keyboard", next, nil); code != 200 {
		t.Fatalf("replace: %d", code)
	}
	if code := admin.do("GET", "/api/keyboard", nil, &again); code != 200 || len(again.Blocks) != 0 || !reflect.DeepEqual(again.Slots, next.Slots) {
		t.Fatalf("replaced whole: %d %+v", code, again)
	}

	// a document of the earlier build (two blocks on the bar) is still taken
	if code := admin.do("PUT", "/api/keyboard", doc{Blocks: []block{}, Slots: []string{"ctl", "arr"}}, nil); code != 200 {
		t.Fatalf("two places of the earlier build: %d", code)
	}
	if code := admin.do("PUT", "/api/keyboard", next, nil); code != 200 {
		t.Fatalf("back to three: %d", code)
	}

	// a document of the wrong shape changes nothing
	bad := []doc{
		{Blocks: []block{{ID: "u1", Name: "Three", Keys: []string{"a", "b", "c"}}}},
		{Blocks: []block{{ID: "u1", Name: "", Keys: []string{"a", "b", "c", "d"}}}},
		{Blocks: []block{{ID: "U 1", Name: "Id", Keys: []string{"a", "b", "c", "d"}}}},
		{Blocks: []block{{ID: "u1", Name: "A", Keys: []string{"a", "b", "c", "d"}}, {ID: "u1", Name: "B", Keys: []string{"a", "b", "c", "d"}}}},
		{Slots: []string{"ctl"}},
		{Slots: []string{"ctl", "ctl"}},
		{Slots: []string{"ctl", "arr", "ctl"}},
		{Slots: []string{"ctl", "arr", "nav", "con"}},
	}
	for i, d := range bad {
		if code := admin.do("PUT", "/api/keyboard", d, nil); code != http.StatusUnprocessableEntity {
			t.Fatalf("bad document %d: %d", i, code)
		}
	}
	if code := admin.do("GET", "/api/keyboard", nil, &again); code != 200 || !reflect.DeepEqual(again.Slots, next.Slots) {
		t.Fatalf("a refused document changes nothing: %d %+v", code, again)
	}

	// another user has a set of the own, and an auditor may keep one too
	if code := admin.do("POST", "/api/users", map[string]any{"login": "aud", "password": "aud-long-password", "role": "auditor", "servers": []string{}, "modules": []string{}}, nil); code != 200 {
		t.Fatalf("create auditor: %d", code)
	}
	aud := mustLogin(t, base, "aud", "aud-long-password")
	if code := aud.do("GET", "/api/keyboard", nil, &again); code != 200 || len(again.Slots) != 0 {
		t.Fatalf("the set of the administrator is not the auditor's: %d %+v", code, again)
	}
	if code := aud.do("PUT", "/api/keyboard", want, nil); code != 200 {
		t.Fatalf("auditor saves: %d", code)
	}
	var n int
	if err := db.Pool.QueryRow(t.Context(), `SELECT count(*) FROM user_keyboard`).Scan(&n); err != nil || n != 2 {
		t.Fatalf("two sets are kept: %d %v", n, err)
	}
	if _, err := db.Pool.Exec(t.Context(), `DELETE FROM users WHERE login='aud'`); err != nil {
		t.Fatal(err)
	}
	if err := db.Pool.QueryRow(t.Context(), `SELECT count(*) FROM user_keyboard`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("the set goes with the user: %d %v", n, err)
	}
}
