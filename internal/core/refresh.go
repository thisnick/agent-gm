package core

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/thisnick/agent-gm/internal/apierr"
	"github.com/thisnick/agent-gm/internal/gm"
	"github.com/thisnick/agent-gm/internal/store"
)

const RefreshTTL = time.Minute

// Freshener is shared by request engines and scheduled workers. Account locks
// coalesce stale reads and prevent a slower refresh overwriting newer results.
type Freshener struct {
	mu    sync.Mutex
	gates map[string]chan struct{}
	// flights holds the read refreshes in progress, by account and scope, so
	// concurrent reads join one instead of each starting their own.
	flights map[string]*flight
	// absent remembers, per conversation, a latest-message ID the phone named
	// but a completed fetch did not yield (an ignored status, say). It is
	// in memory on purpose: a restart simply checks each thread once more.
	absent map[string]absentLatest
}

type flight struct {
	done chan struct{}
	err  error
}

type absentLatest struct {
	messageID string
	at        time.Time
}

// absentTTL bounds how long a thread's unobtainable latest message is trusted
// to stay unobtainable.
const absentTTL = 24 * time.Hour

// readRefreshTimeout bounds a refresh a read started and stopped waiting for.
const readRefreshTimeout = 3 * time.Minute

func (f *Freshener) latestKnownAbsent(a *Account, conversationID, messageID string) bool {
	if f == nil {
		return false
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	e, ok := f.absent[conversationID]
	return ok && e.messageID == messageID && a.now().Sub(e.at) < absentTTL
}

func (f *Freshener) setLatestAbsent(a *Account, conversationID, messageID string) {
	if f == nil {
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.absent == nil {
		f.absent = make(map[string]absentLatest)
	}
	f.absent[conversationID] = absentLatest{messageID: messageID, at: a.now()}
}

// RefreshWithin is Refresh for a read that should not outwait its caller. It
// waits at most wait; if the refresh is still running then, and this scope has
// been refreshed before, it reports the time of that earlier refresh in
// staleSince and leaves the refresh to finish for the next read. A scope that
// has never been refreshed has nothing to fall back on, so it is waited for.
// A refresh that fails within the wait is an error, as it is for Refresh.
func (f *Freshener) RefreshWithin(ctx context.Context, a *Account, scope string, wait time.Duration) (staleSince time.Time, err error) {
	last, err := a.Store.LastRefresh(ctx, a.ID, scope)
	if err != nil {
		return time.Time{}, err
	}
	if last == 0 {
		return time.Time{}, f.Refresh(ctx, a, scope, false)
	}
	fl := f.startFlight(ctx, a, scope)
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case <-fl.done:
		return time.Time{}, fl.err
	case <-ctx.Done():
		return time.Time{}, ctx.Err()
	case <-timer.C:
		return time.UnixMilli(last).UTC(), nil
	}
}

func (f *Freshener) startFlight(ctx context.Context, a *Account, scope string) *flight {
	key := a.ID + "/" + scope
	f.mu.Lock()
	defer f.mu.Unlock()
	if fl := f.flights[key]; fl != nil {
		return fl
	}
	if f.flights == nil {
		f.flights = make(map[string]*flight)
	}
	fl := &flight{done: make(chan struct{})}
	f.flights[key] = fl
	// Detached: the caller leaving must not cancel a refresh others joined.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), readRefreshTimeout)
	go func() {
		defer func() {
			if p := recover(); p != nil {
				fl.err = fmt.Errorf("refresh %s panicked: %v", scope, p)
			}
			cancel()
			f.mu.Lock()
			delete(f.flights, key)
			f.mu.Unlock()
			close(fl.done)
		}()
		fl.err = f.Refresh(ctx, a, scope, false)
	}()
	return fl
}

func (f *Freshener) locked(ctx context.Context, id string, fn func() error) error {
	f.mu.Lock()
	if f.gates == nil {
		f.gates = make(map[string]chan struct{})
	}
	gate := f.gates[id]
	if gate == nil {
		gate = make(chan struct{}, 1)
		f.gates[id] = gate
	}
	f.mu.Unlock()
	select {
	case gate <- struct{}{}:
	case <-ctx.Done():
		return ctx.Err()
	}
	defer func() { <-gate }()
	return fn()
}

type sweepStatsKey struct{}

// sweepStats is what one refresh reports about itself. One goroutine writes it.
type sweepStats struct {
	list    time.Duration
	threads int
}

func withSession(ctx context.Context, a *Account, fn func(context.Context) error) error {
	if b, ok := a.Backend.(interface {
		WithSession(context.Context, func(context.Context) error) error
	}); ok {
		return b.WithSession(ctx, fn)
	}
	return fn(ctx)
}

// Refresh records both timestamps after the whole fetch and session drain succeed.
// The start is the catch-up cutoff; completion starts the cache TTL. No push or
// partial page advances this checkpoint.
func (f *Freshener) Refresh(ctx context.Context, a *Account, scope string, force bool) error {
	return f.refresh(ctx, a, scope, force, nil)
}

func (f *Freshener) refresh(ctx context.Context, a *Account, scope string, force bool, requestedSince *time.Time) error {
	return f.locked(ctx, a.ID, func() error {
		last, err := a.Store.LastRefresh(ctx, a.ID, scope)
		if err != nil {
			return err
		}
		cutoff, err := a.Store.RefreshSince(ctx, a.ID, scope)
		if err != nil {
			return err
		}
		started := a.now()
		if !force && last > 0 && started.UnixMilli() >= last && started.Sub(time.UnixMilli(last)) < RefreshTTL {
			return nil
		}
		if a.Log != nil {
			a.Log.Info("refresh started", "account_id", a.ID, "scope", scope)
		}
		// Where the time went: opening the session, the work itself, and the
		// drain that closes it. Wall time, because the clock may be a fake.
		begin := time.Now()
		var opened, worked time.Time
		stats := &sweepStats{}
		err = withSession(ctx, a, func(ctx context.Context) error {
			opened = time.Now()
			defer func() { worked = time.Now() }()
			ctx = context.WithValue(ctx, sweepStatsKey{}, stats)
			switch scope {
			case "conversations":
				since, e := a.SweepSince(ctx)
				if e != nil {
					return e
				}
				if cutoff > 0 {
					since = time.UnixMilli(cutoff)
				}
				if requestedSince != nil && requestedSince.Before(since) {
					since = *requestedSince
				}
				return a.reconcile(ctx, since)
			case "contacts":
				return a.backfillContacts(ctx)
			default:
				c, e := a.Store.Conversation(ctx, scope)
				if e != nil {
					return e
				}
				if c.AccountID != a.ID {
					return apierr.NotFound("conversation")
				}
				fresh, e := refreshMetadata(ctx, a, c)
				if e != nil {
					return e
				}
				if cutoff == 0 {
					row, e := a.Store.Account(ctx, a.ID)
					if e != nil {
						return e
					}
					cutoff = row.LastSweepAtMS
				}
				return a.sweepConversation(ctx, *fresh, cutoff)
			}
		})
		if err == nil {
			err = a.Store.SetLastRefresh(ctx, a.ID, scope, started.UnixMilli(), a.now().UnixMilli())
		}
		if a.Log != nil {
			fields := []any{"account_id", a.ID, "scope", scope, "total_ms", time.Since(begin).Milliseconds()}
			if !opened.IsZero() {
				fields = append(fields,
					"open_ms", opened.Sub(begin).Milliseconds(),
					"work_ms", worked.Sub(opened).Milliseconds(),
					"drain_ms", time.Since(worked).Milliseconds(),
					"list_ms", stats.list.Milliseconds(),
					"threads_fetched", stats.threads)
			}
			if err != nil {
				// The code only: an upstream error string can carry a URL.
				a.Log.Warn("refresh failed", append(fields, "code", string(apierr.From(err).Code))...)
			} else {
				a.Log.Info("refresh completed", fields...)
			}
		}
		if err != nil {
			return fmt.Errorf("refresh %s failed: %w", scope, err)
		}
		return nil
	})
}

func refreshMetadata(ctx context.Context, a *Account, c store.Conversation) (*gm.Conversation, error) {
	fresh, err := a.Backend.GetConversation(ctx, c.SourceID)
	if err != nil {
		return nil, err
	}
	if fresh == nil || fresh.SourceID != c.SourceID {
		return nil, apierr.NotFound("conversation")
	}
	if _, err = a.Ingest().IngestConversation(ctx, *fresh); err != nil {
		return nil, err
	}
	return fresh, nil
}

func (a *Account) freshSend(ctx context.Context, id string, send func(context.Context) (Result, error)) (Result, error) {
	var result Result
	err := a.Freshness.locked(ctx, a.ID, func() error {
		// Preserve local authorization/state checks before attempting network I/O.
		c, err := a.Store.Conversation(ctx, id)
		if err != nil {
			return err
		}
		if c.AccountID != a.ID {
			return apierr.NotFound("conversation")
		}
		row, err := a.Store.Account(ctx, a.ID)
		if err != nil {
			return err
		}
		if err = CheckAccountWritable(AccountRef{ID: row.ID, State: string(row.State), GoogleAccount: row.GoogleAccount}); err != nil {
			return err
		}
		return withSession(ctx, a, func(ctx context.Context) error {
			if _, err := refreshMetadata(ctx, a, c); err != nil {
				return err
			}
			var err error
			result, err = send(ctx)
			return err
		})
	})
	return result, err
}
