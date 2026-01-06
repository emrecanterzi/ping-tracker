package ws

import (
	"sync"

	"github.com/google/uuid"
)

const UpdateMonitorStatus = "update_monitor_status"

type Message struct {
	Type   string      `json:"type"`
	Data   interface{} `json:"data"`
	UserID uuid.UUID   `json:"user_id"`
}

type Hub struct {
	clients    map[*Client]bool
	mu         sync.RWMutex
	Broadcast  chan Message
	Register   chan *Client
	Unregister chan *Client
}

func NewHub() *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		mu:         sync.RWMutex{},
		Broadcast:  make(chan Message),
		Register:   make(chan *Client),
		Unregister: make(chan *Client),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.Register:
			h.mu.Lock()
			h.clients[client] = true
			h.mu.Unlock()
		case client := <-h.Unregister:
			h.mu.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.Send)
			}
			h.mu.Unlock()
		case message := <-h.Broadcast:
			h.mu.RLock()
			for client := range h.clients {
				if client.UserID == message.UserID {
					client.Send <- message
				}
			}
			h.mu.RUnlock()
		}
	}
}
