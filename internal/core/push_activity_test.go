package core_test

import (
	"testing"
	"time"

	"github.com/thisnick/agent-gm/internal/gm"
)

// In push mode every message arrives in the backlog of a freshly opened
// listener, so libgm flags it IsOld. It is still the newest thing in its
// thread, and the thread list has to say so without waiting for a sweep.
func TestBacklogMessageMovesItsThread(t *testing.T) {
	h := newHarness(t)
	h.seedConversation(convA, false)
	now := h.Clock.Now().Add(time.Minute)
	in := message(convA, 1, now)
	in.StatusRaw = 100 // an incoming message
	if err := h.Account.HandleEvent(h.ctx(), &gm.EventMessage{Message: in, IsOld: true}); err != nil {
		t.Fatal(err)
	}
	c := h.conversation(convA)
	if c.LastActivityMS != now.UnixMilli() || !c.Unread {
		t.Fatalf("activity %d want %d, unread %v want true", c.LastActivityMS, now.UnixMilli(), c.Unread)
	}
	// Read on the phone, then the same backlog is replayed: not unread again.
	conv := h.seedConversation(convA, false)
	conv.Unread = false
	if _, err := h.Account.Ingest().IngestConversation(h.ctx(), conv); err != nil {
		t.Fatal(err)
	}
	if err := h.Account.HandleEvent(h.ctx(), &gm.EventMessage{Message: in, IsOld: true}); err != nil {
		t.Fatal(err)
	}
	if c := h.conversation(convA); c.Unread {
		t.Fatal("replay marked a read thread unread")
	}
}

// The owner's own message moves the thread but does not make it unread, and an
// older incoming one does neither.
func TestOwnAndOlderMessagesDoNotMarkUnread(t *testing.T) {
	h := newHarness(t)
	h.seedConversation(convA, false)
	base := h.Clock.Now().Add(time.Hour)
	own := message(convA, 2, base)
	own.StatusRaw = 1 // outgoing
	older := message(convA, 1, base.Add(-30*time.Minute))
	older.StatusRaw = 100
	for _, m := range []gm.Message{own, older} {
		if err := h.Account.HandleEvent(h.ctx(), &gm.EventMessage{Message: m, IsOld: true}); err != nil {
			t.Fatal(err)
		}
	}
	if c := h.conversation(convA); c.LastActivityMS != base.UnixMilli() || c.Unread {
		t.Fatalf("activity %d want %d, unread %v want false", c.LastActivityMS, base.UnixMilli(), c.Unread)
	}
}
