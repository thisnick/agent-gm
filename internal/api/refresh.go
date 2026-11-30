package api

import (
	"fmt"
	"strings"
	"time"

	"github.com/thisnick/agent-gm/internal/core"
	"github.com/thisnick/agent-gm/internal/store"
)

// How long a read waits for a live refresh before it answers from what is
// stored, with a warning. A single thread waits longer: somebody about to
// reply needs it current, and it is one fetch rather than a sweep.
const (
	listRefreshWait   = 3 * time.Second
	threadRefreshWait = 10 * time.Second
)

func (d *HandlerDeps) refreshWait(scope string) time.Duration {
	if d.RefreshWait > 0 {
		return d.RefreshWait
	}
	if strings.HasPrefix(scope, store.PrefixConversation) {
		return threadRefreshWait
	}
	return listRefreshWait
}

func (d *HandlerDeps) refreshRead(r *Request, accountID, scope string) error {
	if d.Freshness == nil {
		return nil
	}
	refs, err := d.accountRefs(r.Ctx)
	if err != nil {
		return err
	}
	for _, ref := range refs {
		if accountID != "" && ref.ID != accountID {
			continue
		}
		// Signed-out history remains readable by contract. It has no live source.
		if ref.State == string(store.StateSignedOut) || ref.State == string(store.StatePairing) {
			continue
		}
		a, err := d.engine(ref.ID, r.Source)
		if err != nil {
			return err
		}
		staleSince, err := d.Freshness.RefreshWithin(r.Ctx, a, scope, d.refreshWait(scope))
		if err != nil {
			return err
		}
		if !staleSince.IsZero() {
			r.Warn(fmt.Sprintf("stale_data: account %s is still refreshing from the phone; the last full refresh was at %s. Messages received since then are included where they have already arrived. Call again shortly for current results.",
				ref.ID, staleSince.Format(time.RFC3339)))
		}
	}
	return nil
}

func (d *HandlerDeps) refreshMessages(r *Request, accountID, conversationID string) error {
	if d.Freshness == nil {
		return nil
	}
	if conversationID == "" {
		return d.refreshRead(r, accountID, "conversations")
	}
	c, err := d.Store.Conversation(r.Ctx, conversationID)
	if err != nil {
		return err
	}
	if err = core.CheckObjectAccount("conversation_id", c.ID, c.AccountID, accountID); err != nil {
		return err
	}
	return d.refreshRead(r, c.AccountID, c.ID)
}
