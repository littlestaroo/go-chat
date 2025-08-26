package chat

import "fmt"

// Hub 管理所有 WebSocket 连接
type Hub struct {
	clients    map[int]*Client // 用户ID -> Client
	broadcast  chan Message    // 群发消息
	register   chan *Client    // 新连接
	unregister chan *Client    // 断开连接
}

func NewHub() *Hub {
	return &Hub{
		clients:    make(map[int]*Client),
		broadcast:  make(chan Message),
		register:   make(chan *Client),
		unregister: make(chan *Client),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.clients[client.UserID] = client
			fmt.Printf("User %d connected\n", client.UserID)

		case client := <-h.unregister:
			if _, ok := h.clients[client.UserID]; ok {
				delete(h.clients, client.UserID)
				close(client.Send)
				fmt.Printf("User %d disconnected\n", client.UserID)
			}

		case msg := <-h.broadcast:
			if msg.To == 0 {
				// 群聊：发给所有人
				for _, c := range h.clients {
					c.Send <- msg
				}
			} else {
				// 私聊
				if c, ok := h.clients[msg.To]; ok {
					c.Send <- msg
				}
				if s, ok := h.clients[msg.From]; ok {
					s.Send <- msg // 发回自己，确认消息
				}
			}
		}
	}
}
