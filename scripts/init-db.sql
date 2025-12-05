-- 创建用户表
CREATE TABLE IF NOT EXISTS users (
    id INT AUTO_INCREMENT PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL,
    email VARCHAR(100) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

-- 创建索引
CREATE INDEX IF NOT EXISTS idx_users_username ON users(username);
CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
CREATE INDEX IF NOT EXISTS idx_users_created_at ON users(created_at);

-- 插入示例数据（可选）
INSERT IGNORE INTO users (username, email, password_hash) VALUES 
('admin', 'admin@example.com', '$2a$10$N9qo8uLOickgx2ZMRZoMye.IY4j8w2K8J9K9K9K9K9K9K9K9K9K9K'),
('user1', 'user1@example.com', '$2a$10$N9qo8uLOickgx2ZMRZoMye.IY4j8w2K8J9K9K9K9K9K9K9K9K9K9K'),
('user2', 'user2@example.com', '$2a$10$N9qo8uLOickgx2ZMRZoMye.IY4j8w2K8J9K9K9K9K9K9K9K9K9K9K');