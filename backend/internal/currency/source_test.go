package currency

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/ekamal22/Calculator/backend/internal/apperr"
)

func newTestSource(t testing.TB) (*Source, *fakeProvider, *fakeClock) {
	t.Helper()
	provider := newProvider(testQuote(t))
	clock := newClock()
	return NewSource(provider, testConfig(), clock.Now, nil), provider, clock
}

func mustGet(t *testing.T, s *Source) (Snapshot, bool) {
	t.Helper()
	snap, stale, err := s.Get(context.Background())
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	return snap, stale
}

func wantUnavailable(t *testing.T, err error) {
	t.Helper()
	e, ok := apperr.As(err)
	if !ok || e.Code != CodeRatesUnavailable || e.Kind != apperr.KindUnavailable {
		t.Fatalf("error = %v, want RATES_UNAVAILABLE (503)", err)
	}
}

func TestFreshSnapshotIsReused(t *testing.T) {
	s, p, clock := newTestSource(t)
	snap, stale := mustGet(t, s)
	if stale || snap.RateDate != "2026-12-16" || !snap.FetchedAt.Equal(t0) {
		t.Errorf("first = %+v stale=%v", snap, stale)
	}
	clock.Advance(59 * time.Minute)
	if _, stale := mustGet(t, s); stale {
		t.Error("a snapshot inside the TTL is not stale")
	}
	if p.Calls() != 1 {
		t.Errorf("provider called %d times, want 1", p.Calls())
	}
}

func TestExpiredSnapshotIsRefreshed(t *testing.T) {
	s, p, clock := newTestSource(t)
	mustGet(t, s)
	clock.Advance(time.Hour)
	next := testQuote(t)
	next.Date = "2026-12-17"
	p.SetQuote(next)
	snap, stale := mustGet(t, s)
	if stale || snap.RateDate != "2026-12-17" || !snap.FetchedAt.Equal(t0.Add(time.Hour)) {
		t.Errorf("refreshed = %+v stale=%v", snap, stale)
	}
	if p.Calls() != 2 {
		t.Errorf("provider called %d times, want 2", p.Calls())
	}
}

func TestStaleWhenARefreshFailsAndRecoveryAfterBackoff(t *testing.T) {
	s, p, clock := newTestSource(t)
	first, _ := mustGet(t, s)

	clock.Advance(2 * time.Hour) // past the TTL, far inside MaxStale
	p.SetError(errProviderDown)
	snap, stale := mustGet(t, s)
	if !stale || !snap.FetchedAt.Equal(first.FetchedAt) || snap.RateDate != first.RateDate {
		t.Errorf("stale answer = %+v stale=%v", snap, stale)
	}
	if p.Calls() != 2 {
		t.Fatalf("calls = %d, want 2", p.Calls())
	}

	// During the back-off the provider is left alone and the stale snapshot serves.
	clock.Advance(10 * time.Second)
	if _, stale := mustGet(t, s); !stale {
		t.Error("still stale during the back-off")
	}
	if p.Calls() != 2 {
		t.Errorf("the provider was called during the back-off: %d calls", p.Calls())
	}

	// After the back-off one new attempt is made; it fails again.
	clock.Advance(time.Minute)
	if _, stale := mustGet(t, s); !stale || p.Calls() != 3 {
		t.Errorf("after the back-off: stale=%v calls=%d, want stale and 3 calls", stale, p.Calls())
	}

	// The provider recovers: the next attempt (after another back-off) is fresh.
	p.SetError(nil)
	clock.Advance(time.Minute)
	snap, stale = mustGet(t, s)
	if stale || !snap.FetchedAt.Equal(clock.Now()) {
		t.Errorf("recovered = %+v stale=%v", snap, stale)
	}
}

func TestUnavailableBeyondMaxStale(t *testing.T) {
	s, p, clock := newTestSource(t)
	mustGet(t, s)
	p.SetError(errProviderDown)

	clock.Advance(168*time.Hour - time.Minute)
	if _, stale := mustGet(t, s); !stale {
		t.Error("just inside MaxStale is still served, as stale")
	}
	clock.Advance(2 * time.Minute) // now older than MaxStale
	_, _, err := s.Get(context.Background())
	wantUnavailable(t, err)
}

func TestColdStartFailureAndBackoff(t *testing.T) {
	s, p, clock := newTestSource(t)
	p.SetError(errProviderDown)

	_, _, err := s.Get(context.Background())
	wantUnavailable(t, err)
	_, _, err = s.Get(context.Background())
	wantUnavailable(t, err)
	if p.Calls() != 1 {
		t.Errorf("calls = %d, want 1: the second request is inside the back-off", p.Calls())
	}

	clock.Advance(31 * time.Second)
	p.SetError(nil)
	if _, stale := mustGet(t, s); stale || p.Calls() != 2 {
		t.Errorf("after the back-off: stale=%v calls=%d", stale, p.Calls())
	}
}

func TestAFailedRefreshKeepsThePreviousSnapshot(t *testing.T) {
	s, p, clock := newTestSource(t)
	first, _ := mustGet(t, s)
	clock.Advance(2 * time.Hour)
	bad := testQuote(t)
	bad.Date = "2099-01-01"
	p.SetQuote(bad)
	p.SetError(errProviderDown)
	snap, stale := mustGet(t, s)
	if !stale || snap.RateDate != first.RateDate {
		t.Errorf("snapshot = %s stale=%v, want the previous one", snap.RateDate, stale)
	}
}

func TestColdCacheUnderConcurrencyMakesOneUpstreamCall(t *testing.T) {
	s, p, _ := newTestSource(t)
	p.gate = make(chan struct{})
	p.started = make(chan struct{}, 100)

	const callers = 60
	var ready, done sync.WaitGroup
	snaps := make([]Snapshot, callers)
	errs := make([]error, callers)
	ready.Add(callers)
	done.Add(callers)
	for i := range callers {
		go func() {
			defer done.Done()
			ready.Done()
			snaps[i], _, errs[i] = s.Get(context.Background())
		}()
	}
	ready.Wait()
	<-p.started                       // the one refresh is running and blocked
	time.Sleep(30 * time.Millisecond) // let the other callers reach the wait
	close(p.gate)
	done.Wait()

	if p.Calls() != 1 {
		t.Errorf("provider called %d times for %d concurrent callers, want 1", p.Calls(), callers)
	}
	for i := range callers {
		if errs[i] != nil || snaps[i].RateDate != "2026-12-16" {
			t.Fatalf("caller %d: %+v, %v", i, snaps[i], errs[i])
		}
	}
}

func TestAWaiterLeavingDoesNotCancelTheRefresh(t *testing.T) {
	s, p, _ := newTestSource(t)
	p.gate = make(chan struct{})
	p.started = make(chan struct{}, 10)

	ctx, cancel := context.WithCancel(context.Background())
	first := make(chan error, 1)
	go func() {
		_, _, err := s.Get(ctx)
		first <- err
	}()
	<-p.started
	cancel() // the client that started the refresh goes away
	wantUnavailable(t, <-first)

	// A second client still gets the result of the same refresh.
	second := make(chan error, 1)
	go func() {
		_, _, err := s.Get(context.Background())
		second <- err
	}()
	time.Sleep(20 * time.Millisecond)
	close(p.gate)
	if err := <-second; err != nil {
		t.Fatalf("second caller failed: %v", err)
	}
	if p.Calls() != 1 {
		t.Errorf("calls = %d, want 1", p.Calls())
	}
}

func TestARefreshIsBoundedByItsOwnTimeout(t *testing.T) {
	provider := newProvider(testQuote(t))
	provider.gate = make(chan struct{}) // never released
	cfg := testConfig()
	cfg.Timeout = 10 * time.Millisecond
	s := NewSource(provider, cfg, newClock().Now, nil)

	start := time.Now()
	_, _, err := s.Get(context.Background())
	wantUnavailable(t, err)
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Errorf("a hung provider held the request for %s", elapsed)
	}
}

func TestWarmPopulatesTheCache(t *testing.T) {
	s, p, _ := newTestSource(t)
	s.Warm(context.Background())
	mustGet(t, s)
	if p.Calls() != 1 {
		t.Errorf("calls = %d, want 1", p.Calls())
	}

	failing, fp, _ := newTestSource(t)
	fp.SetError(errProviderDown)
	failing.Warm(context.Background()) // a failed warm-up is ignored
}

// Run with -race: many readers while the clock moves and the provider flaps.
func TestConcurrentReadersWhileRefreshing(t *testing.T) {
	s, p, clock := newTestSource(t)
	var wg sync.WaitGroup
	for i := range 40 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range 50 {
				if (i+j)%7 == 0 {
					clock.Advance(20 * time.Minute)
				}
				if (i+j)%11 == 0 {
					p.SetError(errProviderDown)
				} else if (i+j)%13 == 0 {
					p.SetError(nil)
				}
				_, _, _ = s.Get(context.Background())
			}
		}()
	}
	wg.Wait()
}

func TestSnapshotListsCurrenciesSortedWithNameFallback(t *testing.T) {
	q := testQuote(t)
	delete(q.Names, "GBP")
	snap := newSnapshot(q, t0)
	list := snap.Currencies()
	var codes []string
	for _, c := range list {
		codes = append(codes, c.Code)
	}
	want := []string{"EUR", "GBP", "JPY", "KWD", "USD"}
	if len(codes) != len(want) {
		t.Fatalf("codes = %v", codes)
	}
	for i := range want {
		if codes[i] != want[i] {
			t.Fatalf("codes = %v, want %v", codes, want)
		}
	}
	if list[0].Name != "Euro" || list[1].Name != "GBP" {
		t.Errorf("names = %q, %q (a missing name falls back to the code)", list[0].Name, list[1].Name)
	}
	if !snap.Has("EUR") || !snap.Has("USD") || snap.Has("XYZ") {
		t.Error("Has is wrong")
	}
}
