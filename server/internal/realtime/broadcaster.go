package realtime

import (
	"encoding/json"

	"github.com/kanban/server/internal/events"
)

type changeMessage struct {
	Type     string `json:"type"`
	Resource string `json:"resource"`
	Action   string `json:"action"`
	BoardID  string `json:"boardId,omitempty"`
	IssueID  string `json:"issueId,omitempty"`
}

// RegisterBroadcaster subscribes a listener that turns each bus event into a
// message fanned out to every client in that workspace. The client invalidates
// the matching TanStack Query keys (it NEVER writes the payload into a store).
func RegisterBroadcaster(bus *events.Bus, hub *Hub) {
	bus.Subscribe(func(e events.Event) {
		msg := changeMessage{Type: "change", Resource: e.Resource, Action: e.Action}
		if e.BoardID != nil {
			msg.BoardID = e.BoardID.String()
		}
		if e.IssueID != nil {
			msg.IssueID = e.IssueID.String()
		}
		payload, err := json.Marshal(msg)
		if err != nil {
			return
		}
		hub.Broadcast(e.WorkspaceID, payload)
	})
}
