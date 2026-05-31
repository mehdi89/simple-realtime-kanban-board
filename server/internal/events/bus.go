// Package events is an in-process, synchronous event bus. Services emit events
// after a successful mutation; listeners react (write derived state, broadcast
// over WebSocket). Handlers run in registration order.
//
// RULE (AGENTS.md §3): subscriber listeners that write derived state (e.g. the
// Phase 5 activity writer) MUST be registered BEFORE notification/broadcaster
// listeners, so notifications observe already-persisted derived state.
package events

import (
	"sync"

	"github.com/google/uuid"
)

// Event describes a change within a workspace. v1 routes realtime invalidation
// at workspace granularity; the optional ids allow finer-grained handling later.
type Event struct {
	WorkspaceID   uuid.UUID
	ActorMemberID uuid.UUID // member who caused the change (actor_type 'member')
	Resource      string    // "board" | "column" | "issue" | "label" | "comment"
	Action        string    // "created" | "updated" | "deleted" | "moved" | "assigned"
	BoardID       *uuid.UUID
	IssueID       *uuid.UUID
}

// Publisher is the narrow interface services depend on (mockable, no globals).
type Publisher interface {
	Publish(Event)
}

type Handler func(Event)

type Bus struct {
	mu       sync.RWMutex
	handlers []Handler
}

func NewBus() *Bus { return &Bus{} }

// Subscribe registers a handler. Order matters — see the package rule.
func (b *Bus) Subscribe(h Handler) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.handlers = append(b.handlers, h)
}

// Publish invokes every handler synchronously in registration order.
func (b *Bus) Publish(e Event) {
	b.mu.RLock()
	handlers := b.handlers
	b.mu.RUnlock()
	for _, h := range handlers {
		h(e)
	}
}

// Nop is a Publisher that drops events (used when realtime is not wired).
type Nop struct{}

func (Nop) Publish(Event) {}
