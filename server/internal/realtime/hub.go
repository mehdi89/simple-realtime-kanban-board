// Package realtime is the user-facing WebSocket layer: a Hub that groups client
// connections by workspace and fans typed messages out to them. A broadcaster
// listener bridges the in-process event bus to the Hub (AGENTS.md §4).
package realtime

import (
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	sendBufferSize = 32
)

// Hub holds live connections grouped by workspace id. Mutex-guarded (no globals).
type Hub struct {
	mu      sync.RWMutex
	clients map[uuid.UUID]map[*Client]struct{}
}

func NewHub() *Hub {
	return &Hub{clients: make(map[uuid.UUID]map[*Client]struct{})}
}

func (h *Hub) add(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	set := h.clients[c.workspaceID]
	if set == nil {
		set = make(map[*Client]struct{})
		h.clients[c.workspaceID] = set
	}
	set[c] = struct{}{}
}

func (h *Hub) remove(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if set := h.clients[c.workspaceID]; set != nil {
		delete(set, c)
		if len(set) == 0 {
			delete(h.clients, c.workspaceID)
		}
	}
}

// Broadcast sends payload to every client watching the workspace. Slow clients
// (full send buffer) are dropped rather than blocking the broadcast.
func (h *Hub) Broadcast(workspaceID uuid.UUID, payload []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.clients[workspaceID] {
		select {
		case c.send <- payload:
		default:
			close(c.send)
			delete(h.clients[workspaceID], c)
		}
	}
}

// Client is one WebSocket connection scoped to a single workspace.
type Client struct {
	hub         *Hub
	conn        *websocket.Conn
	workspaceID uuid.UUID
	send        chan []byte
}

// readPump drains incoming frames (we ignore client->server payloads in v1) and
// keeps the connection alive via pong deadlines. Unregisters on close.
func (c *Client) readPump() {
	defer func() {
		c.hub.remove(c)
		_ = c.conn.Close()
	}()
	c.conn.SetReadLimit(4096)
	_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(pongWait))
	})
	for {
		if _, _, err := c.conn.ReadMessage(); err != nil {
			return
		}
	}
}

// writePump writes broadcast payloads and periodic pings.
func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		_ = c.conn.Close()
	}()
	for {
		select {
		case payload, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, payload); err != nil {
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
