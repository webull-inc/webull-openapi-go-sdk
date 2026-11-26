package streaming

import (
	"context"
	"sync"
	"time"

	"github.com/webull-inc/webull-openapi-go-sdk/webull"
)

// BackoffStrategy computes the delay before the next MQTT reconnect attempt.
//
// The default is a fixed delay; supply an exponential (or any custom)
// strategy via WithMQTTBackoff. attempt is 1-based (1 for the first retry).
type BackoffStrategy interface {
	// NextDelay returns how long to wait before the given (1-based) attempt.
	NextDelay(attempt int) time.Duration
}

// FixedBackoff waits a constant delay between every reconnect attempt
// (default: 10 seconds).
type FixedBackoff struct {
	Delay time.Duration
}

// NextDelay returns the fixed delay regardless of attempt number.
func (b FixedBackoff) NextDelay(int) time.Duration { return b.Delay }

// ExponentialBackoff grows the delay geometrically and caps it at Max.
//
// delay(attempt) = min(Base * Factor^(attempt-1), Max).
type ExponentialBackoff struct {
	Base   time.Duration // delay before the first retry
	Factor float64       // multiplier per attempt (e.g. 2.0)
	Max    time.Duration // upper bound on the delay (0 = no cap)
}

// NextDelay returns the exponentially increasing delay for the given attempt.
func (b ExponentialBackoff) NextDelay(attempt int) time.Duration {
	if attempt < 1 {
		attempt = 1
	}
	d := float64(b.Base)
	for i := 1; i < attempt; i++ {
		d *= b.Factor
		if b.Max > 0 && d >= float64(b.Max) {
			return b.Max
		}
	}
	if b.Max > 0 && d > float64(b.Max) {
		return b.Max
	}
	return time.Duration(d)
}

// subscription records the parameters of one HTTP-level subscribe call so it can
// be replayed after an MQTT reconnect.
type subscription struct {
	SessionID         string
	Symbols           []string
	Category          webull.Category
	SubTypes          []string
	Depth             int
	OvernightRequired bool
}

// key returns the dedup key for a subscription group: category + subTypes +
// depth + overnightRequired (symbols are merged within a group).
func (s subscription) key() subsGroupKey {
	return subsGroupKey{
		sessionID:         s.SessionID,
		category:          s.Category,
		subTypes:          joinSorted(s.SubTypes),
		depth:             s.Depth,
		overnightRequired: s.OvernightRequired,
	}
}

type subsGroupKey struct {
	sessionID         string
	category          webull.Category
	subTypes          string
	depth             int
	overnightRequired bool
}

// subscriptionStore tracks active subscriptions and MQTT topics so they can be
// replayed when the connection is re-established.
type subscriptionStore struct {
	mu     sync.Mutex
	groups map[subsGroupKey]*subscription
	topics map[string]byte // topic -> QoS
}

func newSubscriptionStore() *subscriptionStore {
	return &subscriptionStore{
		groups: make(map[subsGroupKey]*subscription),
		topics: make(map[string]byte),
	}
}

// addGroup records (or merges) a subscription group for replay on reconnect.
func (s *subscriptionStore) addGroup(sub subscription) {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := sub.key()
	if existing, ok := s.groups[k]; ok {
		existing.Symbols = mergeUnique(existing.Symbols, sub.Symbols)
		return
	}
	cp := sub
	cp.Symbols = append([]string(nil), sub.Symbols...)
	s.groups[k] = &cp
}

// removeGroup drops symbols from a matching group (or the whole group when
// unsubscribeAll is set or no symbols remain).
func (s *subscriptionStore) removeGroup(sessionID string, symbols []string, category webull.Category, subTypes []string, unsubscribeAll bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if unsubscribeAll {
		for k := range s.groups {
			if k.sessionID == sessionID {
				delete(s.groups, k)
			}
		}
		return
	}
	k := subsGroupKey{
		sessionID: sessionID,
		category:  category,
		subTypes:  joinSorted(subTypes),
	}
	// Match ignoring depth/overnight for removals.
	for existingKey, grp := range s.groups {
		if existingKey.sessionID == k.sessionID && existingKey.category == k.category && existingKey.subTypes == k.subTypes {
			grp.Symbols = removeAll(grp.Symbols, symbols)
			if len(grp.Symbols) == 0 {
				delete(s.groups, existingKey)
			}
		}
	}
}

// snapshotGroups returns a copy of the current subscription groups for replay.
func (s *subscriptionStore) snapshotGroups() []subscription {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]subscription, 0, len(s.groups))
	for _, g := range s.groups {
		cp := *g
		cp.Symbols = append([]string(nil), g.Symbols...)
		out = append(out, cp)
	}
	return out
}

// addTopic records an MQTT topic subscription for replay on reconnect.
func (s *subscriptionStore) addTopic(topic string, qos byte) {
	if topic == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.topics[topic] = qos
}

// snapshotTopics returns a copy of the tracked MQTT topics.
func (s *subscriptionStore) snapshotTopics() map[string]byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make(map[string]byte, len(s.topics))
	for t, q := range s.topics {
		out[t] = q
	}
	return out
}

// sleepCtx waits for d or until ctx is done, returning false if canceled.
func sleepCtx(ctx context.Context, d time.Duration) bool {
	if d <= 0 {
		return ctx.Err() == nil
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}

func joinSorted(ss []string) string {
	cp := append([]string(nil), ss...)
	// insertion sort keeps dependencies out; lists are tiny.
	for i := 1; i < len(cp); i++ {
		for j := i; j > 0 && cp[j-1] > cp[j]; j-- {
			cp[j-1], cp[j] = cp[j], cp[j-1]
		}
	}
	out := ""
	for i, s := range cp {
		if i > 0 {
			out += ","
		}
		out += s
	}
	return out
}

func mergeUnique(a, b []string) []string {
	seen := make(map[string]struct{}, len(a)+len(b))
	out := make([]string, 0, len(a)+len(b))
	for _, s := range append(append([]string(nil), a...), b...) {
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}

func removeAll(src, drop []string) []string {
	if len(drop) == 0 {
		return src
	}
	dropSet := make(map[string]struct{}, len(drop))
	for _, d := range drop {
		dropSet[d] = struct{}{}
	}
	out := src[:0]
	for _, s := range src {
		if _, ok := dropSet[s]; !ok {
			out = append(out, s)
		}
	}
	return append([]string(nil), out...)
}
