package core

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/thisnick/agent-gm/internal/gm"
	"github.com/thisnick/agent-gm/internal/store"
)

// Reconcile is the reconciliation sweep of spec section 5.4, for ONE account.
//
// The live event stream is not a complete record. The library's dedup
// abandons every remaining part of a batch on a hit (section 3.4,
// event_handler.go:263-266,272-275), so messages can be LOST, not merely
// duplicated, and no amount of local dedup recovers what never arrived. This
// is the only thing that does.
//
//  1. ListConversations(active) and, if backfill.include_archive,
//     ListConversations(archived).
//  2. For each conversation whose last_activity_ms is newer than `since`, or
//     whose latest_message_id is not a row we hold:
//     FetchMessages(convID, page_size, cursor=nil), walking back until a
//     message older than `since` is reached.
//  3. Upsert everything through the same path as section 5.3. Unchanged rows
//     write nothing (content_hash).
//  4. Record accounts.last_sweep_at_ms for this account.
//
// It is idempotent by construction, because every write goes through the same
// upsert functions the live stream uses. Running it more often costs
// bandwidth and nothing else.
//
// `since` is supplied by the trigger, from the column section 5.4's table
// names -- last_event_at_ms for every event-driven trigger, last_sweep_at_ms
// for the timer, the epoch for a whole-server re-backfill. It is not the
// current time: a sweep that walked back only as far as "now" would re-list
// the conversations and then decline to fetch the very messages it exists to
// recover.
func Reconcile(ctx context.Context, a *Account, since time.Time) error {
	return a.Reconcile(ctx, since)
}

// Reconcile is the method form of the package-level Reconcile.
func (a *Account) Reconcile(ctx context.Context, since time.Time) error {
	if a.Freshness != nil {
		return a.Freshness.refresh(ctx, a, "conversations", true, &since)
	}
	return a.reconcile(ctx, since)
}

func (a *Account) reconcile(ctx context.Context, since time.Time) error {
	sinceMS := since.UnixMilli()
	if since.IsZero() {
		sinceMS = 0
	}
	in := a.Ingest()

	stats, _ := ctx.Value(sweepStatsKey{}).(*sweepStats)
	if stats == nil {
		stats = &sweepStats{}
	}
	listing := time.Now()

	// 1.
	convs, err := a.Backend.ListConversations(ctx, gm.FolderInbox, a.Config.ConversationPageSize)
	if err != nil {
		return fmt.Errorf("sweep: listing inbox conversations: %w", err)
	}
	if a.Config.IncludeArchive {
		arch, err := a.Backend.ListConversations(ctx, gm.FolderArchive, a.Config.ConversationPageSize)
		if err != nil {
			return fmt.Errorf("sweep: listing archived conversations: %w", err)
		}
		convs = append(convs, arch...)
	}
	stats.list = time.Since(listing)

	for _, c := range convs {
		// 2. The decision is made against what is STORED, before the
		// conversation upsert below overwrites it: after the upsert, a
		// conversation whose newest message we lost looks identical to one we
		// are up to date with.
		need, boundMS, err := a.needsFetch(ctx, c, sinceMS)
		if err != nil {
			return err
		}
		if _, err := in.IngestConversation(ctx, c); err != nil {
			return err
		}
		if !need {
			continue
		}
		stats.threads++
		if err := a.sweepConversation(ctx, c, boundMS); err != nil {
			return err
		}
		// Fetched all the way back and still not held: the phone does not
		// return it, or ingest drops its status. Asking again every sweep
		// would cost a round trip each time and learn nothing.
		held, err := a.holdsLatest(ctx, c)
		if err != nil {
			return err
		}
		if !held && !c.LastActivity.IsZero() && boundMS <= c.LastActivity.UnixMilli() {
			a.Freshness.setLatestAbsent(a, store.ConversationID(a.ID, c.SourceID), c.LatestMessageID)
		}
	}

	// 4. THIS account's row.
	if err := a.setLastSweep(ctx, a.now()); err != nil {
		return err
	}
	a.sweeps.Add(1)
	return nil
}

func (a *Account) needsFetch(ctx context.Context, c gm.Conversation, sinceMS int64) (need bool, boundMS int64, err error) {
	stored, err := a.Store.Conversation(ctx, store.ConversationID(a.ID, c.SourceID))
	if errors.Is(err, sql.ErrNoRows) {
		// A conversation we have never seen: everything in it is missing.
		return true, boundToLatest(c, sinceMS), nil
	}
	if err != nil {
		return false, 0, fmt.Errorf("sweep: reading conversation: %w", err)
	}
	// The half of the rule that catches real loss: the thread's newest
	// message, as Google reports it, is not a row we hold. That message may be
	// older than `since`, so the walk has to reach it rather than stop there.
	held, err := a.holdsLatest(ctx, c)
	if err != nil {
		return false, 0, err
	}
	if !held && !a.Freshness.latestKnownAbsent(a, stored.ID, c.LatestMessageID) {
		bound := boundToLatest(c, sinceMS)
		newest, err := a.Store.NewestMessageMS(ctx, stored.ID)
		if err != nil {
			return false, 0, fmt.Errorf("sweep: reading newest message: %w", err)
		}
		if newest > 0 && newest < bound {
			bound = newest
		}
		return true, bound, nil
	}
	activity := stored.LastActivityMS
	if !c.LastActivity.IsZero() && c.LastActivity.UnixMilli() > activity {
		activity = c.LastActivity.UnixMilli()
	}
	return activity > sinceMS, sinceMS, nil
}

// boundToLatest is `since`, or the thread's own last activity when that is
// older, so a walk reaches the thread's newest message either way.
func boundToLatest(c gm.Conversation, sinceMS int64) int64 {
	if !c.LastActivity.IsZero() && c.LastActivity.UnixMilli() < sinceMS {
		return c.LastActivity.UnixMilli()
	}
	return sinceMS
}

// holdsLatest reports whether the message Google names as the thread's newest
// is a row this account holds. A thread that names none is not missing one.
func (a *Account) holdsLatest(ctx context.Context, c gm.Conversation) (bool, error) {
	if c.LatestMessageID == "" {
		return true, nil
	}
	_, err := a.Store.Message(ctx, store.MessageID(a.ID, c.SourceID, c.LatestMessageID))
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("sweep: checking latest message: %w", err)
	}
	return true, nil
}

// sweepConversation walks one thread back until a message older than `since`
// is reached. Pages are newest-first, so the first message below the bound
// ends the walk: everything beyond it is older still and was already ingested
// by whatever produced `since`.
func (a *Account) sweepConversation(ctx context.Context, c gm.Conversation, sinceMS int64) error {
	in := a.Ingest()
	isDM := !c.IsGroup
	var cursor *gm.Cursor
	for {
		page, next, err := a.Backend.ListMessages(ctx, c.SourceID, a.Config.MessagePageSize, cursor)
		if err != nil {
			return fmt.Errorf("sweep: fetching messages: %w", err)
		}
		if len(page) == 0 {
			return nil
		}
		for _, m := range page {
			if !m.Timestamp.IsZero() && m.Timestamp.UnixMilli() < sinceMS {
				return nil
			}
			m.ConversationID = c.SourceID
			// 3. The same upsert path as the live stream. An unchanged row
			// writes nothing at all, which is what makes running this more
			// often free of side effects.
			if _, err := in.IngestMessage(ctx, m, isDM, false); err != nil {
				return err
			}
		}
		if next == nil {
			return nil
		}
		cursor = next
	}
}

// SweepSince returns the `since` the timer trigger uses: THIS account's
// last_sweep_at_ms (spec section 5.4's table). Every other trigger uses
// last_event_at_ms, which is LastEventAt.
func (a *Account) SweepSince(ctx context.Context) (time.Time, error) {
	row, err := a.Store.Account(ctx, a.ID)
	if err != nil {
		return time.Time{}, err
	}
	return time.UnixMilli(row.LastSweepAtMS).UTC(), nil
}

// SweepOnTimer is the per-account timer trigger, every
// settings.ingest.sweep_interval, with that account's last_sweep_at_ms as
// `since`.
func (a *Account) SweepOnTimer(ctx context.Context) error {
	since, err := a.SweepSince(ctx)
	if err != nil {
		return err
	}
	return a.Reconcile(ctx, since)
}

// SweepOnEvent is every event-driven trigger of section 5.4's table --
// BROWSER_ACTIVE with a changed session ID, MOBILE_DATABASE_SYNC_COMPLETE,
// events.NoDataReceived, events.ListenRecovered and every successful Connect,
// and POST /v1/admin/backfill naming this account -- all of which hand it
// last_event_at_ms.
func (a *Account) SweepOnEvent(ctx context.Context) error {
	since, err := a.LastEventAt(ctx)
	if err != nil {
		return err
	}
	return a.Reconcile(ctx, since)
}

// SweepFromEpoch is POST /v1/admin/backfill with no body: a full re-backfill
// of this account, `since` the epoch. It is the most expensive operation
// Agent GM offers, which is why the route requires {"confirm": true}.
func (a *Account) SweepFromEpoch(ctx context.Context) error {
	return a.Reconcile(ctx, time.UnixMilli(0).UTC())
}
