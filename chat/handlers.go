package chat

import (
	"go-chat/auth"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // 允许跨域，生产环境要收紧
	},
}

func ServeWS(hub *Hub) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从 token 获取用户
		token := c.Query("token")
		claims, err := auth.ParseToken(token)
		if err != nil {
			c.JSON(401, gin.H{"error": "invalid token"})
			return
		}

		conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			return
		}

		client := &Client{
			UserID: claims.UserID,
			Conn:   conn,
			Send:   make(chan Message, 256),
			Hub:    hub,
		}

		hub.register <- client

		go client.WritePump()
		go client.ReadPump()
	}
}
