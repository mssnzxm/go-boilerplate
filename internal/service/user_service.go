package service

import (
	"database/sql"
	"fmt"
	"time"

	"go-boilerplate/internal/database"
	"go-boilerplate/internal/logger"
	"go-boilerplate/internal/middleware"
	"go-boilerplate/internal/models"

	"golang.org/x/crypto/bcrypt"
)

// UserService 用户服务
type UserService struct {
	db             *database.Database
	logger         *logger.Logger
	authMiddleware *middleware.AuthMiddleware
}

// NewUserService 创建新的用户服务
func NewUserService(db *database.Database, log *logger.Logger, authMiddleware *middleware.AuthMiddleware) *UserService {
	return &UserService{
		db:             db,
		logger:         log,
		authMiddleware: authMiddleware,
	}
}

// CreateUser 创建用户
func (s *UserService) CreateUser(req *models.CreateUserRequest) (*models.User, error) {
	// 检查用户名是否已存在
	exists, err := s.userExistsByUsername(req.Username)
	if err != nil {
		return nil, fmt.Errorf("failed to check username existence: %w", err)
	}
	if exists {
		return nil, fmt.Errorf("username already exists")
	}

	// 检查邮箱是否已存在
	exists, err = s.userExistsByEmail(req.Email)
	if err != nil {
		return nil, fmt.Errorf("failed to check email existence: %w", err)
	}
	if exists {
		return nil, fmt.Errorf("email already exists")
	}

	// 哈希密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// 创建用户
	query := `
		INSERT INTO users (username, email, password_hash, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, username, email, created_at, updated_at
	`

	var user models.User
	err = s.db.GetDB().QueryRow(
		query,
		req.Username,
		req.Email,
		string(hashedPassword),
		time.Now(),
		time.Now(),
	).Scan(&user.ID, &user.Username, &user.Email, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		s.logger.LogError(err, "Failed to create user")
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	s.logger.LogInfo("User created successfully", map[string]interface{}{
		"user_id":  user.ID,
		"username": user.Username,
	})

	return &user, nil
}

// GetUserByID 根据ID获取用户
func (s *UserService) GetUserByID(id int64) (*models.User, error) {
	query := `
		SELECT id, username, email, created_at, updated_at
		FROM users
		WHERE id = $1
	`

	var user models.User
	err := s.db.GetDB().QueryRow(query, id).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		s.logger.LogError(err, "Failed to get user by ID")
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return &user, nil
}

// GetUserByUsername 根据用户名获取用户（包含密码哈希）
func (s *UserService) GetUserByUsername(username string) (*models.User, error) {
	query := `
		SELECT id, username, email, password_hash, created_at, updated_at
		FROM users
		WHERE username = $1
	`

	var user models.User
	err := s.db.GetDB().QueryRow(query, username).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.PasswordHash,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		s.logger.LogError(err, "Failed to get user by username")
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return &user, nil
}

// GetAllUsers 获取所有用户
func (s *UserService) GetAllUsers() ([]*models.User, error) {
	query := `
		SELECT id, username, email, created_at, updated_at
		FROM users
		ORDER BY created_at DESC
	`

	rows, err := s.db.GetDB().Query(query)
	if err != nil {
		s.logger.LogError(err, "Failed to get all users")
		return nil, fmt.Errorf("failed to get users: %w", err)
	}
	defer rows.Close()

	var users []*models.User
	for rows.Next() {
		var user models.User
		err := rows.Scan(
			&user.ID,
			&user.Username,
			&user.Email,
			&user.CreatedAt,
			&user.UpdatedAt,
		)
		if err != nil {
			s.logger.LogError(err, "Failed to scan user row")
			continue
		}
		users = append(users, &user)
	}

	return users, nil
}

// UpdateUser 更新用户
func (s *UserService) UpdateUser(id int64, req *models.UpdateUserRequest) (*models.User, error) {
	// 检查用户是否存在
	_, err := s.GetUserByID(id)
	if err != nil {
		return nil, err
	}

	// 构建更新查询
	query := "UPDATE users SET updated_at = $1"
	args := []interface{}{time.Now()}
	argIndex := 2

	if req.Username != nil {
		// 检查新用户名是否已被其他用户使用
		exists, err := s.userExistsByUsernameExcludingID(*req.Username, id)
		if err != nil {
			return nil, fmt.Errorf("failed to check username existence: %w", err)
		}
		if exists {
			return nil, fmt.Errorf("username already exists")
		}
		query += fmt.Sprintf(", username = $%d", argIndex)
		args = append(args, *req.Username)
		argIndex++
	}

	if req.Email != nil {
		// 检查新邮箱是否已被其他用户使用
		exists, err := s.userExistsByEmailExcludingID(*req.Email, id)
		if err != nil {
			return nil, fmt.Errorf("failed to check email existence: %w", err)
		}
		if exists {
			return nil, fmt.Errorf("email already exists")
		}
		query += fmt.Sprintf(", email = $%d", argIndex)
		args = append(args, *req.Email)
		argIndex++
	}

	query += fmt.Sprintf(" WHERE id = $%d RETURNING id, username, email, created_at, updated_at", argIndex)
	args = append(args, id)

	var user models.User
	err = s.db.GetDB().QueryRow(query, args...).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		s.logger.LogError(err, "Failed to update user")
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	s.logger.LogInfo("User updated successfully", map[string]interface{}{
		"user_id":  user.ID,
		"username": user.Username,
	})

	return &user, nil
}

// DeleteUser 删除用户
func (s *UserService) DeleteUser(id int64) error {
	// 检查用户是否存在
	_, err := s.GetUserByID(id)
	if err != nil {
		return err
	}

	query := "DELETE FROM users WHERE id = $1"
	result, err := s.db.GetDB().Exec(query, id)
	if err != nil {
		s.logger.LogError(err, "Failed to delete user")
		return fmt.Errorf("failed to delete user: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("user not found")
	}

	s.logger.LogInfo("User deleted successfully", map[string]interface{}{
		"user_id": id,
	})

	return nil
}

// Login 用户登录
func (s *UserService) Login(req *models.LoginRequest) (*models.LoginResponse, error) {
	// 获取用户
	user, err := s.GetUserByUsername(req.Username)
	if err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	// 验证密码
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password))
	if err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	// 生成JWT令牌
	token, err := s.authMiddleware.GenerateToken(user.ID, user.Username, 24)
	if err != nil {
		s.logger.LogError(err, "Failed to generate token")
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	s.logger.LogInfo("User logged in successfully", map[string]interface{}{
		"user_id":  user.ID,
		"username": user.Username,
	})

	// 清除密码哈希
	user.PasswordHash = ""

	return &models.LoginResponse{
		Token: token,
		User:  *user,
	}, nil
}

// userExistsByUsername 检查用户名是否存在
func (s *UserService) userExistsByUsername(username string) (bool, error) {
	query := "SELECT EXISTS(SELECT 1 FROM users WHERE username = $1)"
	var exists bool
	err := s.db.GetDB().QueryRow(query, username).Scan(&exists)
	return exists, err
}

// userExistsByEmail 检查邮箱是否存在
func (s *UserService) userExistsByEmail(email string) (bool, error) {
	query := "SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)"
	var exists bool
	err := s.db.GetDB().QueryRow(query, email).Scan(&exists)
	return exists, err
}

// userExistsByUsernameExcludingID 检查用户名是否存在（排除指定ID）
func (s *UserService) userExistsByUsernameExcludingID(username string, excludeID int64) (bool, error) {
	query := "SELECT EXISTS(SELECT 1 FROM users WHERE username = $1 AND id != $2)"
	var exists bool
	err := s.db.GetDB().QueryRow(query, username, excludeID).Scan(&exists)
	return exists, err
}

// userExistsByEmailExcludingID 检查邮箱是否存在（排除指定ID）
func (s *UserService) userExistsByEmailExcludingID(email string, excludeID int64) (bool, error) {
	query := "SELECT EXISTS(SELECT 1 FROM users WHERE email = $1 AND id != $2)"
	var exists bool
	err := s.db.GetDB().QueryRow(query, email, excludeID).Scan(&exists)
	return exists, err
}
