package api

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/nx-panel/addon-kit/panel"

	"github.com/nx-panel/notif/internal/model"
	"github.com/nx-panel/notif/internal/users"
)

// onePanel answers every read with one account, or with an error.
type onePanel struct {
	body string
	err  error
}

func (p onePanel) Get(_ context.Context, _ string, out any) error {
	if p.err != nil {
		return p.err
	}
	return json.Unmarshal([]byte(p.body), out)
}

// TestTheAccountAsThePanelHasIt: what the outbox asks before it tells of a
// coming deletion — the panel's own state, which the copy takes; a deleted
// account comes back marked gone; no answer is an error, not a deletion.
func TestTheAccountAsThePanelHasIt(t *testing.T) {
	s, gdb, _ := newServer(t)
	gdb.Create(&model.User{ID: 7, Name: "ana", Expiry: 100, UpdatedAt: 1})
	p := onePanel{body: `{"id":7,"name":"ana","expiry":900,"updatedAt":2}`}
	s.users.Panel = func() users.Getter { return p }
	if u, err := s.outbox.Account(t.Context(), 7); err != nil || u.Expiry != 900 {
		t.Fatalf("renewed: %+v, %v", u, err)
	}
	p.err = &panel.Error{Status: 502, Message: "the panel did not answer"}
	if _, err := s.outbox.Account(t.Context(), 7); err == nil {
		t.Fatal("a panel that did not answer was taken at its word")
	}
	p.err = &panel.Error{Status: 404, Message: "no such user"}
	if u, err := s.outbox.Account(t.Context(), 7); err != nil || u.GoneAt == 0 {
		t.Fatalf("deleted: %+v, %v", u, err)
	}
}
