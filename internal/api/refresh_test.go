package api_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/thisnick/agent-gm/internal/core"
	"github.com/thisnick/agent-gm/internal/gm"
)

func TestReadRoutesRefreshGoogleDataBeforeAnswering(t *testing.T) {
	s := newServer(t)
	account := s.addAccount(addressA)
	s.Deps.Freshness = &core.Freshener{}
	// Exists only on the phone; no push was delivered to the server.
	c := gm.Conversation{SourceID: "phone-only", Name: "New contact", Type: gm.ConversationTypeRCS, Folder: gm.FolderInbox, LastActivity: s.Clock.Now(), Participants: []gm.Participant{{SourceID: "peer", PhoneE164: fictionalA, DisplayName: "New contact"}}}
	s.backend(account).SeedConversation(c)
	e := s.call("GET", "/v1/conversations?participant="+fictionalA[1:], nil)
	if e.Error != nil || len(e.items()) != 1 {
		t.Fatalf("read did not discover phone conversation: %+v", e)
	}
	id := e.items()[0].(map[string]any)["id"].(string)
	s.backend(account).SeedMessage(gm.Message{SourceID: "phone-message", ConversationID: c.SourceID, Text: "fresh message", Timestamp: s.Clock.Now(), StatusRaw: 100})
	e = s.call("GET", "/v1/conversations/"+id+"/messages", nil)
	if e.Error != nil || len(e.items()) != 1 {
		t.Fatalf("thread read did not refresh: %+v", e)
	}
	s.Clock.Advance(61 * time.Second)
	s.backend(account).ScriptErrors(errors.New("refresh unavailable"))
	e = s.call("GET", "/v1/conversations", nil)
	if e.Error == nil {
		t.Fatal("silently returned stale data after refresh failure")
	}
}

// A read does not outwait a slow refresh: it answers from what is stored and
// says so, and the refresh finishes for the next read.
func TestSlowRefreshAnswersFromStoreWithWarning(t *testing.T) {
	s := newServer(t)
	account := s.addAccount(addressA)
	s.Deps.Freshness = &core.Freshener{}
	s.Deps.RefreshWait = 20 * time.Millisecond
	backend := s.backend(account)
	c := gm.Conversation{SourceID: "stored", Name: "Stored", Type: gm.ConversationTypeRCS, Folder: gm.FolderInbox, LastActivity: s.Clock.Now()}
	backend.SeedConversation(c)
	// The first read has nothing to fall back on and waits.
	if e := s.call("GET", "/v1/conversations", nil); e.Error != nil || len(e.items()) != 1 || len(e.Warnings) != 0 {
		t.Fatalf("first read: %+v", e)
	}
	s.Clock.Advance(61 * time.Second)
	blocked := backend.BlockOn("ListConversations")
	e := s.call("GET", "/v1/conversations", nil)
	if e.Error != nil || len(e.items()) != 1 {
		t.Fatalf("slow read: %+v", e)
	}
	if len(e.Warnings) != 1 || !strings.HasPrefix(e.Warnings[0], "stale_data:") {
		t.Fatalf("stale answer did not say so: %v", e.Warnings)
	}
	c.SourceID, c.Name = "arrived", "Arrived"
	backend.SeedConversation(c)
	blocked.Release()
	deadline := time.Now().Add(5 * time.Second)
	for {
		e = s.call("GET", "/v1/conversations", nil)
		if e.Error == nil && len(e.items()) == 2 && len(e.Warnings) == 0 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("refresh did not finish in the background: %+v", e)
		}
		time.Sleep(5 * time.Millisecond)
	}
}
