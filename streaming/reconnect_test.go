package streaming

import (
	"context"
	"testing"
	"time"
)

func TestFixedBackoff(t *testing.T) {
	b := FixedBackoff{Delay: 10 * time.Second}
	for _, attempt := range []int{1, 2, 5, 100} {
		if got := b.NextDelay(attempt); got != 10*time.Second {
			t.Errorf("FixedBackoff attempt=%d: got %v, want 10s", attempt, got)
		}
	}
}

func TestExponentialBackoff(t *testing.T) {
	b := ExponentialBackoff{Base: time.Second, Factor: 2.0, Max: 10 * time.Second}
	cases := map[int]time.Duration{
		1: 1 * time.Second,  // base
		2: 2 * time.Second,  // base*2
		3: 4 * time.Second,  // base*4
		4: 8 * time.Second,  // base*8
		5: 10 * time.Second, // capped at Max (would be 16s)
		6: 10 * time.Second, // still capped
	}
	for attempt, want := range cases {
		if got := b.NextDelay(attempt); got != want {
			t.Errorf("ExponentialBackoff attempt=%d: got %v, want %v", attempt, got, want)
		}
	}
}

func TestExponentialBackoffNoCap(t *testing.T) {
	b := ExponentialBackoff{Base: time.Second, Factor: 2.0, Max: 0}
	if got := b.NextDelay(5); got != 16*time.Second {
		t.Errorf("uncapped attempt=5: got %v, want 16s", got)
	}
	// attempt < 1 is clamped to 1.
	if got := b.NextDelay(0); got != time.Second {
		t.Errorf("attempt=0 should clamp to base: got %v, want 1s", got)
	}
}

func TestSubscriptionStore_AddMergesSymbols(t *testing.T) {
	s := newSubscriptionStore()
	s.addGroup(subscription{SessionID: "sess", Symbols: []string{"AAPL"}, Category: "US_STOCK", SubTypes: []string{"snapshot"}})
	s.addGroup(subscription{SessionID: "sess", Symbols: []string{"TSLA", "AAPL"}, Category: "US_STOCK", SubTypes: []string{"snapshot"}})

	groups := s.snapshotGroups()
	if len(groups) != 1 {
		t.Fatalf("expected 1 merged group, got %d", len(groups))
	}
	if len(groups[0].Symbols) != 2 {
		t.Errorf("expected 2 unique symbols (AAPL,TSLA), got %v", groups[0].Symbols)
	}
}

func TestSubscriptionStore_DistinctGroupsBySubType(t *testing.T) {
	s := newSubscriptionStore()
	s.addGroup(subscription{SessionID: "sess", Symbols: []string{"AAPL"}, Category: "US_STOCK", SubTypes: []string{"snapshot"}})
	s.addGroup(subscription{SessionID: "sess", Symbols: []string{"AAPL"}, Category: "US_STOCK", SubTypes: []string{"tick"}})

	if got := len(s.snapshotGroups()); got != 2 {
		t.Errorf("snapshot and tick should be distinct groups, got %d", got)
	}
}

func TestSubscriptionStore_SubTypeOrderIndependent(t *testing.T) {
	s := newSubscriptionStore()
	s.addGroup(subscription{SessionID: "sess", Symbols: []string{"AAPL"}, Category: "US_STOCK", SubTypes: []string{"snapshot", "tick"}})
	s.addGroup(subscription{SessionID: "sess", Symbols: []string{"TSLA"}, Category: "US_STOCK", SubTypes: []string{"tick", "snapshot"}})

	if got := len(s.snapshotGroups()); got != 1 {
		t.Errorf("subType order should not create distinct groups, got %d", got)
	}
}

func TestSubscriptionStore_RemoveSymbols(t *testing.T) {
	s := newSubscriptionStore()
	s.addGroup(subscription{SessionID: "sess", Symbols: []string{"AAPL", "TSLA"}, Category: "US_STOCK", SubTypes: []string{"snapshot"}})

	s.removeGroup("sess", []string{"AAPL"}, "US_STOCK", []string{"snapshot"}, false)
	groups := s.snapshotGroups()
	if len(groups) != 1 || len(groups[0].Symbols) != 1 || groups[0].Symbols[0] != "TSLA" {
		t.Fatalf("expected only TSLA left, got %+v", groups)
	}

	// Removing the last symbol drops the group entirely.
	s.removeGroup("sess", []string{"TSLA"}, "US_STOCK", []string{"snapshot"}, false)
	if got := len(s.snapshotGroups()); got != 0 {
		t.Errorf("expected group removed when empty, got %d", got)
	}
}

func TestSubscriptionStore_UnsubscribeAll(t *testing.T) {
	s := newSubscriptionStore()
	s.addGroup(subscription{SessionID: "sess", Symbols: []string{"AAPL"}, Category: "US_STOCK", SubTypes: []string{"snapshot"}})
	s.addGroup(subscription{SessionID: "sess", Symbols: []string{"TSLA"}, Category: "US_STOCK", SubTypes: []string{"tick"}})
	s.addGroup(subscription{SessionID: "other", Symbols: []string{"NVDA"}, Category: "US_STOCK", SubTypes: []string{"snapshot"}})

	s.removeGroup("sess", nil, "", nil, true)
	groups := s.snapshotGroups()
	if len(groups) != 1 || groups[0].SessionID != "other" {
		t.Errorf("unsubscribeAll should only drop matching session, got %+v", groups)
	}
}

func TestSubscriptionStore_Topics(t *testing.T) {
	s := newSubscriptionStore()
	s.addTopic("topic/a", 1)
	s.addTopic("topic/b", 0)
	s.addTopic("", 1) // ignored

	topics := s.snapshotTopics()
	if len(topics) != 2 {
		t.Fatalf("expected 2 topics, got %d", len(topics))
	}
	if topics["topic/a"] != 1 || topics["topic/b"] != 0 {
		t.Errorf("topic QoS mismatch: %+v", topics)
	}
}

func TestSleepCtx(t *testing.T) {
	// Completes normally when delay elapses.
	if !sleepCtx(context.Background(), 5*time.Millisecond) {
		t.Error("sleepCtx should return true after delay elapses")
	}
	// Returns false immediately when ctx already canceled.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if sleepCtx(ctx, time.Hour) {
		t.Error("sleepCtx should return false when ctx canceled")
	}
}
