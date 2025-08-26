package main

import (
	"go-chat/auth"
	"go-chat/chat"
	"go-chat/storage"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	storage.InitDB()
	hub := chat.NewHub()
	go hub.Run()

	r := gin.Default()
	r.Use(cors.Default())

	// 静态文件 (避免和 /api 冲突)
	r.Static("/frontend", "./frontend")

	// 默认首页
	r.GET("/", func(c *gin.Context) {
		c.File("./frontend/index.html")
	})

	// API 路由
	r.POST("/api/register", auth.RegisterHandler)
	r.POST("/api/login", auth.LoginHandler)

	authGroup := r.Group("/api", auth.AuthMiddleware())
	{
		authGroup.GET("/me", auth.MeHandler)
		authGroup.GET("/messages", chat.HistoryHandler)
	}

	// WebSocket
	r.GET("/ws", chat.ServeWS(hub))

	r.Run(":8080")
}
