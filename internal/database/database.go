package database

import (
	"database/sql"
	"fmt"
	"time"

	"go-boilerplate/internal/config"
	"go-boilerplate/internal/logger"

	_ "github.com/go-sql-driver/mysql"
)

// Database 数据库结构体
type Database struct {
	DB     *sql.DB
	logger *logger.Logger
	config *config.DatabaseConfig
}

// NewDatabase 创建新的数据库连接
func NewDatabase(cfg *config.DatabaseConfig, log *logger.Logger) (*Database, error) {
	dsn := buildDSN(cfg)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// 配置连接池
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(5 * time.Minute)

	// 测试连接
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	log.LogInfo("Database connected successfully")

	return &Database{
		DB:     db,
		logger: log,
		config: cfg,
	}, nil
}

// buildDSN 构建数据库连接字符串
func buildDSN(cfg *config.DatabaseConfig) string {
	return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=%s&loc=%s",
		cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.DBName, cfg.Charset, cfg.ParseTime, cfg.Loc)
}

// Close 关闭数据库连接
func (d *Database) Close() error {
	if err := d.DB.Close(); err != nil {
		d.logger.LogError(err, "Failed to close database connection")
		return err
	}
	d.logger.LogInfo("Database connection closed")
	return nil
}

// GetDB 获取数据库连接
func (d *Database) GetDB() *sql.DB {
	return d.DB
}

// Ping 测试数据库连接
func (d *Database) Ping() error {
	if err := d.DB.Ping(); err != nil {
		d.logger.LogError(err, "Database ping failed")
		return err
	}
	d.logger.LogDebug("Database ping successful")
	return nil
}

// Health 检查数据库健康状态
func (d *Database) Health() error {
	if err := d.Ping(); err != nil {
		return fmt.Errorf("database unhealthy: %w", err)
	}
	return nil
}

// Stats 获取连接池统计信息
func (d *Database) Stats() sql.DBStats {
	return d.DB.Stats()
}

// BeginTransaction 开始事务
func (d *Database) BeginTransaction() (*sql.Tx, error) {
	tx, err := d.DB.Begin()
	if err != nil {
		d.logger.LogError(err, "Failed to begin transaction")
		return nil, err
	}
	return tx, nil
}

// Migrate 运行数据库迁移
func (d *Database) Migrate() error {
	// 这里可以添加数据库迁移逻辑
	// 例如使用 golang-migrate 或其他迁移工具
	d.logger.LogInfo("Database migration completed")
	return nil
}

// CreateTable 创建用户表示例
func (d *Database) CreateTable() error {
	query := `
	CREATE TABLE IF NOT EXISTS users (
		id INT AUTO_INCREMENT PRIMARY KEY,
		username VARCHAR(50) UNIQUE NOT NULL,
		email VARCHAR(100) UNIQUE NOT NULL,
		password_hash VARCHAR(255) NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
	)`

	_, err := d.DB.Exec(query)
	if err != nil {
		d.logger.LogError(err, "Failed to create users table")
		return fmt.Errorf("failed to create users table: %w", err)
	}

	d.logger.LogInfo("Users table created successfully")
	return nil
}

// DropTable 删除表（仅用于测试）
func (d *Database) DropTable(tableName string) error {
	query := fmt.Sprintf("DROP TABLE IF EXISTS %s", tableName)
	_, err := d.DB.Exec(query)
	if err != nil {
		d.logger.LogError(err, fmt.Sprintf("Failed to drop table %s", tableName))
		return err
	}
	d.logger.LogInfo(fmt.Sprintf("Table %s dropped successfully", tableName))
	return nil
}
