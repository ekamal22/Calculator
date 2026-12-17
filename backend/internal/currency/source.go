package currency

import (
	"context"
	"log/slog"
	"sync"
	"time"
)

// Source serves the current rate snapshot from memory (decision D46).
//
//   - Lazy: nothing is fetched until a request needs rates, plus one warm-up.
//   - Coalesced: when the snapshot is missing or older than the TTL, exactly one
//     refresh runs and every concurrent caller waits for it.
//   - Independent of callers: the refresh runs in its own goroutine under its
//     own timeout, so one client disconnecting cannot fail it for the others.
//     A waiter honours only its own context.
//   - Stale-if-error: if a refresh fails, the last snapshot is served, marked
//     stale, while it is younger than MaxStale. Ages count from the time the
//     service fetched the snapshot, not from the ECB date.
//   - Polite: after a failure the provider is left alone for Backoff.
type Source struct {
	provider Provider
	cfg      Config
	now      func() time.Time
	logger   *slog.Logger

	mu         sync.Mutex
	snap       *Snapshot
	flight     *flight
	retryAfter time.Time
}

// flight is one refresh in progress. done is closed when it has finished and
// its outcome has been recorded in the Source.
type flight struct {
	done chan struct{}
}

// NewSource returns a Source. now is the clock (time.Now in production, a fake
// in tests); a nil logger discards log output.
func NewSource(p Provider, cfg Config, now func() time.Time, logger *slog.Logger) *Source {
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	return &Source{provider: p, cfg: cfg, now: now, logger: logger}
}

// Get returns the current snapshot and whether it is stale. It fails with
// RATES_UNAVAILABLE when no snapshot young enough exists.
func (s *Source) Get(ctx context.Context) (Snapshot, bool, error) {
	s.mu.Lock()
	now := s.now()
	if s.fresh(now) {
		snap := *s.snap
		s.mu.Unlock()
		return snap, false, nil
	}
	f := s.flight
	if f == nil {
		if now.Before(s.retryAfter) {
			defer s.mu.Unlock()
			return s.fallback(now)
		}
		f = s.startRefresh()
	}
	s.mu.Unlock()

	select {
	case <-f.done:
	case <-ctx.Done():
		return Snapshot{}, false, ratesUnavailable()
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	now = s.now()
	if s.fresh(now) {
		return *s.snap, false, nil
	}
	return s.fallback(now)
}

// Warm fetches the rates once so the first request is fast. A failure is
// logged by the refresh and otherwise ignored.
func (s *Source) Warm(ctx context.Context) {
	_, _, _ = s.Get(ctx)
}

// fresh reports whether the snapshot is younger than the TTL. s.mu must be held.
func (s *Source) fresh(now time.Time) bool {
	return s.snap != nil && now.Sub(s.snap.FetchedAt) < s.cfg.TTL
}

// fallback serves the last snapshot as stale while it is young enough, or fails.
// s.mu must be held.
func (s *Source) fallback(now time.Time) (Snapshot, bool, error) {
	if s.snap != nil && now.Sub(s.snap.FetchedAt) < s.cfg.MaxStale {
		return *s.snap, true, nil
	}
	return Snapshot{}, false, ratesUnavailable()
}

// startRefresh begins the single refresh. s.mu must be held.
func (s *Source) startRefresh() *flight {
	f := &flight{done: make(chan struct{})}
	s.flight = f
	go s.refresh(f)
	return f
}

func (s *Source) refresh(f *flight) {
	// The provider makes two calls, each bounded by Timeout.
	ctx, cancel := context.WithTimeout(context.Background(), 2*s.cfg.Timeout)
	defer cancel()
	quote, err := s.provider.Fetch(ctx)

	s.mu.Lock()
	if err != nil {
		s.retryAfter = s.now().Add(s.cfg.Backoff)
		s.logger.Warn("exchange rate refresh failed", "error", err, "retry_after", s.cfg.Backoff.String())
	} else {
		snap := newSnapshot(quote, s.now())
		s.snap = &snap
		s.retryAfter = time.Time{}
		s.logger.Info("exchange rates refreshed", "rate_date", snap.RateDate, "currencies", len(snap.rates))
	}
	s.flight = nil
	s.mu.Unlock()
	close(f.done)
}
