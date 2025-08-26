-- 创建数据库
CREATE DATABASE IF NOT EXISTS chatapp
    DEFAULT CHARSET utf8mb4
    COLLATE utf8mb4_unicode_ci;

USE chatapp;

-- 创建用户表
CREATE TABLE IF NOT EXISTS users (
                                     id INT AUTO_INCREMENT PRIMARY KEY,
                                     username VARCHAR(50) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
    ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 创建消息表
CREATE TABLE IF NOT EXISTS messages (
                                        id INT AUTO_INCREMENT PRIMARY KEY,
                                        sender_id INT NOT NULL,
                                        receiver_id INT NULL,
                                        content TEXT NOT NULL,
                                        created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                                        FOREIGN KEY (sender_id) REFERENCES users(id) ON DELETE CASCADE
    ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 创建一个测试用户 (密码是123456，哈希需要在Go里生成，这里先空着)
-- INSERT INTO users(username, password_hash) VALUES ('test', '$2a$10$xxx');
