package storage

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

// InitDB 初始化 MySQL 数据库连接
func InitDB() {
	var err error

	// 这里改成你自己的账号/密码
	dsn := "chatuser:chatpass@tcp(127.0.0.1:3306)/chatapp?charset=utf8mb4&parseTime=True&loc=Local"

	DB, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal("Failed to open MySQL:", err)
	}

	// 测试连接
	err = DB.Ping()
	if err != nil {
		log.Fatal("Failed to connect to MySQL:", err)
	}
	fmt.Println("Connected to MySQL successfully!")
}
