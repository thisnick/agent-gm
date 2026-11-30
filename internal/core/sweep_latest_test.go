package core_test

import (
	"testing"
	"time"

	"github.com/thisnick/agent-gm/internal/core"
	"github.com/thisnick/agent-gm/internal/gm"
	"github.com/thisnick/agent-gm/internal/store"
)

// A lost latest message is older than the cutoff as soon as one sweep has run
// since it arrived. The sweep must still reach it.
func TestSweepRecoversLatestMessageOlderThanCutoff(t *testing.T) {
	h := newHarness(t)
	h.Account.Freshness = &core.Freshener{}
	c := h.seedConversation(convA, false)
	if err := h.Account.Reconcile(h.ctx(), h.Clock.Now()); err != nil { // sets the cutoff
		t.Fatal(err)
	}
	lost := message(convA, 1, h.Clock.Now().Add(-2*time.Hour))
	h.Backend.SeedMessage(lost)
	c.LatestMessageID, c.LastActivity = lost.SourceID, lost.Timestamp
	h.Backend.SeedConversation(c)
	if err := h.Account.Reconcile(h.ctx(), h.Clock.Now()); err != nil {
		t.Fatal(err)
	}
	if got := h.countMessages(store.ConversationID(h.Account.ID, c.SourceID)); got != 1 {
		t.Fatalf("lost latest message not recovered: %d messages", got)
	}
}

// A latest message ingest drops is checked once, not on every sweep -- and a
// different latest message is checked again.
func TestSweepDoesNotRefetchUnobtainableLatest(t *testing.T) {
	h := newHarness(t)
	h.Account.Freshness = &core.Freshener{}
	c := h.seedConversation(convA, false)
	notice := message(convA, 1, h.Clock.Now().Add(-2*time.Hour))
	notice.StatusRaw = 245 // ignored in every thread
	h.Backend.SeedMessage(notice)
	c.LatestMessageID, c.LastActivity = notice.SourceID, notice.Timestamp
	h.Backend.SeedConversation(c)
	if !gm.ShouldIgnoreStatus(notice.StatusRaw, true) {
		t.Fatal("fixture is not an ignored status")
	}
	for range 3 {
		if err := h.Account.Reconcile(h.ctx(), h.Clock.Now()); err != nil {
			t.Fatal(err)
		}
	}
	if got := h.Backend.CallCount("ListMessages"); got != 1 {
		t.Fatalf("fetched %d times, want 1", got)
	}
	next := message(convA, 2, h.Clock.Now().Add(-time.Hour))
	h.Backend.SeedMessage(next)
	c.LatestMessageID, c.LastActivity = next.SourceID, next.Timestamp
	h.Backend.SeedConversation(c)
	if err := h.Account.Reconcile(h.ctx(), h.Clock.Now()); err != nil {
		t.Fatal(err)
	}
	if got := h.countMessages(store.ConversationID(h.Account.ID, c.SourceID)); got != 1 {
		t.Fatalf("new latest message not fetched: %d messages", got)
	}
}

// A thread first seen by a sweep, whose only message predates the cutoff, is
// not written off as unobtainable before anything walked back to it.
func TestSweepReachesLatestOfNewlySeenThread(t *testing.T) {
	h := newHarness(t)
	h.Account.Freshness = &core.Freshener{}
	if err := h.Account.Reconcile(h.ctx(), h.Clock.Now()); err != nil {
		t.Fatal(err)
	}
	first := message(convA, 1, h.Clock.Now().Add(-2*time.Hour))
	h.Backend.SeedMessage(first)
	c := gm.Conversation{SourceID: convA, Name: "New", Type: gm.ConversationTypeRCS, Folder: gm.FolderInbox,
		LatestMessageID: first.SourceID, LastActivity: first.Timestamp}
	h.Backend.SeedConversation(c)
	if err := h.Account.Reconcile(h.ctx(), h.Clock.Now()); err != nil {
		t.Fatal(err)
	}
	if got := h.countMessages(store.ConversationID(h.Account.ID, convA)); got != 1 {
		t.Fatalf("new thread's latest message not reached: %d messages", got)
	}
}
