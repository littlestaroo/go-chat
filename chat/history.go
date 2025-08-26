package chat

import (
	"go-chat/storage"
	"net/http"

	"github.com/gin-gonic/gin"
)

type HistoryMessage struct {
	ID         int    `json:"id"`
	SenderID   int    `json:"sender_id"`
	ReceiverID int    `json:"receiver_id"`
	Content    string `json:"content"`
	CreatedAt  string `json:"created_at"`
}

// GET /api/messages?peer_id=2 或 ?peer_id=0 (群聊)
func HistoryHandler(c *gin.Context) {
	userID := c.GetInt("userID")
	peerID := c.Query("peer_id") // 对方的用户ID 或 0=群聊

	if peerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "peer_id required"})
		return
	}

	rows, err := storage.DB.Query(`
		SELECT id, sender_id, receiver_id, content, created_at
		FROM messages
		WHERE (receiver_id = ? AND sender_id = ?)
		   OR (receiver_id = ? AND sender_id = ?)
		   OR (receiver_id = 0)
		ORDER BY created_at ASC
		LIMIT 50
	`, peerID, userID, userID, peerID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "db error"})
		return
	}
	defer rows.Close()

	var msgs []HistoryMessage
	for rows.Next() {
		var m HistoryMessage
		if err := rows.Scan(&m.ID, &m.SenderID, &m.ReceiverID, &m.Content, &m.CreatedAt); err != nil {
			continue
		}
		msgs = append(msgs, m)
	}

	c.JSON(http.StatusOK, msgs)
}
