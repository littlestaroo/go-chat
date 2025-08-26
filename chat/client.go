package chat

import (
	"github.com/gorilla/websocket"
	"go-chat/storage"
	"log"
)

// Client 表示一个 WebSocket 连接的用户
type Client struct {
	UserID int
	Conn   *websocket.Conn
	Send   chan Message
	Hub    *Hub
}

// 消息结构
type Message struct {
	From    int    `json:"from"`
	To      int    `json:"to"`      // 0 = 群聊
	Content string `json:"content"` // 消息内容
}

// 读消息：从前端发来
func (c *Client) ReadPump() {
	defer func() {
		c.Hub.unregister <- c
		c.Conn.Close()
	}()
	for {
		var msg Message
		if err := c.Conn.ReadJSON(&msg); err != nil {
			break
		}
		msg.From = c.UserID

		// 存到数据库
		_, err := storage.DB.Exec(
			"INSERT INTO messages(sender_id, receiver_id, content) VALUES(?, ?, ?)",
			msg.From, msg.To, msg.Content,
		)
		if err != nil {
			log.Println("DB insert error:", err)
		}

		// 广播给Hub
		c.Hub.broadcast <- msg
	}
}

// 写消息：推送给前端
func (c *Client) WritePump() {
	defer c.Conn.Close()
	for msg := range c.Send {
		if err := c.Conn.WriteJSON(msg); err != nil {
			break
		}
	}
}
