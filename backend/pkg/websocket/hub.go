package websocket

import (
	"encoding/json"
	"sync"
)

type Hub struct {
	mu      sync.RWMutex
	clients map[string]map[*Client]struct{}
	groups  map[string]map[*Client]struct{}
}

func NewHub() *Hub {
	return &Hub{
		clients: make(map[string]map[*Client]struct{}),
		groups:  make(map[string]map[*Client]struct{}),
	}
}

func (h *Hub) AddClient(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.clients[c.UserID] == nil {
		h.clients[c.UserID] = make(map[*Client]struct{})
	}
	h.clients[c.UserID][c] = struct{}{}
	for groupID := range c.GroupIDs {
		if h.groups[groupID] == nil {
			h.groups[groupID] = make(map[*Client]struct{})
		}
		h.groups[groupID][c] = struct{}{}
	}
}

func (h *Hub) RemoveClient(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if set := h.clients[c.UserID]; set != nil {
		delete(set, c)
		if len(set) == 0 {
			delete(h.clients, c.UserID)
		}
	}
	for groupID := range c.GroupIDs {
		if set := h.groups[groupID]; set != nil {
			delete(set, c)
			if len(set) == 0 {
				delete(h.groups, groupID)
			}
		}
	}
}

func (h *Hub) SendToUser(userID string, message []byte) {
	h.mu.RLock()
	clients := make([]*Client, 0, len(h.clients[userID]))
	for c := range h.clients[userID] {
		clients = append(clients, c)
	}
	h.mu.RUnlock()
	for _, c := range clients {
		c.Send(message)
	}
}

func (h *Hub) SendToGroup(groupID string, message []byte) {
	h.mu.RLock()
	clients := make([]*Client, 0, len(h.groups[groupID]))
	for c := range h.groups[groupID] {
		clients = append(clients, c)
	}
	h.mu.RUnlock()
	for _, c := range clients {
		c.Send(message)
	}
}

func EncodeEnvelope(event string, data any) []byte {
	payload, _ := json.Marshal(map[string]any{"type": event, "data": data})
	return payload
}
