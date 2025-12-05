package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"

	"go-boilerplate/internal/config"
	"go-boilerplate/internal/database"
	"go-boilerplate/internal/handlers"
	"go-boilerplate/internal/logger"
	"go-boilerplate/internal/middleware"
	"go-boilerplate/internal/models"
	"go-boilerplate/internal/service"
)

// APITestSuite API测试套件
type APITestSuite struct {
	suite.Suite
	router         *gin.Engine
	userService    *service.UserService
	userHandler    *handlers.UserHandler
	healthHandler  *handlers.HealthHandler
	db             *database.Database
	authMiddleware *middleware.AuthMiddleware
	logger         *logger.Logger
}

func (suite *APITestSuite) SetupSuite() {
	// 设置测试配置
	cfg := &config.Config{
		Database: config.DatabaseConfig{
			Host:     "localhost",
			Port:     5432,
			User:     "test",
			Password: "test",
			DBName:   "test_boilerplate",
		},
		Logger: config.LoggerConfig{
			Level:  "error", // 减少测试时的日志输出
			Format: "text",
			Output: "stdout",
		},
		JWT: config.JWTConfig{
			Secret:         "test-secret-key",
			ExpirationTime: 24,
		},
	}

	// 初始化日志
	logConfig := logger.Config{
		Level:  cfg.Logger.Level,
		Format: cfg.Logger.Format,
		Output: cfg.Logger.Output,
	}
	suite.logger = logger.NewLogger(logConfig)

	// 连接测试数据库
	var err error
	suite.db, err = database.NewDatabase(&cfg.Database, suite.logger)
	if err != nil {
		suite.T().Skipf("Test database not available: %v", err)
		return
	}

	// 创建测试表
	if err := suite.db.CreateTable(); err != nil {
		suite.T().Skipf("Failed to create test tables: %v", err)
		return
	}

	// 初始化中间件和服务
	suite.authMiddleware = middleware.NewAuthMiddleware(cfg.JWT.Secret)
	suite.userService = service.NewUserService(suite.db, suite.logger, suite.authMiddleware)
	suite.userHandler = handlers.NewUserHandler(suite.userService, suite.logger)
	suite.healthHandler = handlers.NewHealthHandler(suite.db, suite.logger)

	// 设置测试路由
	gin.SetMode(gin.TestMode)
	suite.router = gin.New()
	suite.setupRoutes()
}

func (suite *APITestSuite) TearDownSuite() {
	if suite.db != nil {
		// 清理测试数据
		suite.db.DropTable("users")
		suite.db.Close()
	}
}

func (suite *APITestSuite) SetupTest() {
	// 每个测试前清理数据
	if suite.db != nil {
		suite.db.DropTable("users")
		suite.db.CreateTable()
	}
}

func (suite *APITestSuite) setupRoutes() {
	// 健康检查路由
	suite.router.GET("/health", suite.healthHandler.Check)
	suite.router.GET("/ready", suite.healthHandler.Readiness)
	suite.router.GET("/live", suite.healthHandler.Liveness)

	// API路由
	v1 := suite.router.Group("/api/v1")
	{
		// 认证路由
		auth := v1.Group("/auth")
		{
			auth.POST("/login", suite.userHandler.Login)
			auth.GET("/profile", suite.authMiddleware.RequireAuth(), suite.userHandler.GetProfile)
		}

		// 用户路由
		users := v1.Group("/users")
		{
			users.POST("", suite.userHandler.CreateUser)
			users.GET("", suite.userHandler.GetUsers)
			users.GET("/:id", suite.userHandler.GetUser)
			users.PUT("/:id", suite.authMiddleware.RequireAuth(), suite.userHandler.UpdateUser)
			users.DELETE("/:id", suite.authMiddleware.RequireAuth(), suite.userHandler.DeleteUser)
		}
	}
}

func (suite *APITestSuite) TestHealthCheck() {
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/health", nil)
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), "healthy", response["status"])
}

func (suite *APITestSuite) TestCreateUser() {
	// 准备测试数据
	userData := models.CreateUserRequest{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "password123",
	}

	jsonData, _ := json.Marshal(userData)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/v1/users", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusCreated, w.Code)

	var response models.UserResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), userData.Username, response.Username)
	assert.Equal(suite.T(), userData.Email, response.Email)
}

func (suite *APITestSuite) TestCreateUser_InvalidData() {
	// 准备无效的测试数据
	userData := map[string]interface{}{
		"username": "ab",            // 太短
		"email":    "invalid-email", // 无效邮箱
		"password": "123",           // 太短
	}

	jsonData, _ := json.Marshal(userData)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/v1/users", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusBadRequest, w.Code)
}

func (suite *APITestSuite) TestGetUsers() {
	// 先创建一些用户
	users := []models.CreateUserRequest{
		{Username: "user1", Email: "user1@example.com", Password: "password123"},
		{Username: "user2", Email: "user2@example.com", Password: "password123"},
	}

	for _, user := range users {
		jsonData, _ := json.Marshal(user)
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/api/v1/users", bytes.NewBuffer(jsonData))
		req.Header.Set("Content-Type", "application/json")
		suite.router.ServeHTTP(w, req)
	}

	// 获取用户列表
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/v1/users", nil)
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusOK, w.Code)

	var response []models.UserResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), response, 2)
}

func (suite *APITestSuite) TestLogin() {
	// 先创建用户
	userData := models.CreateUserRequest{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "password123",
	}

	jsonData, _ := json.Marshal(userData)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/v1/users", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	suite.router.ServeHTTP(w, req)

	// 登录
	loginData := models.LoginRequest{
		Username: userData.Username,
		Password: userData.Password,
	}

	jsonData, _ = json.Marshal(loginData)
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("POST", "/api/v1/auth/login", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusOK, w.Code)

	var response models.LoginResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)
	assert.NotEmpty(suite.T(), response.Token)
	assert.Equal(suite.T(), userData.Username, response.User.Username)
}

func (suite *APITestSuite) TestLogin_InvalidCredentials() {
	loginData := models.LoginRequest{
		Username: "nonexistent",
		Password: "wrongpassword",
	}

	jsonData, _ := json.Marshal(loginData)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/v1/auth/login", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusUnauthorized, w.Code)
}

func (suite *APITestSuite) TestGetProfile_WithAuth() {
	// 创建用户并登录
	userData := models.CreateUserRequest{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "password123",
	}

	jsonData, _ := json.Marshal(userData)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/v1/users", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	suite.router.ServeHTTP(w, req)

	// 登录获取token
	loginData := models.LoginRequest{
		Username: userData.Username,
		Password: userData.Password,
	}

	jsonData, _ = json.Marshal(loginData)
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("POST", "/api/v1/auth/login", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	suite.router.ServeHTTP(w, req)

	var loginResponse models.LoginResponse
	json.Unmarshal(w.Body.Bytes(), &loginResponse)

	// 使用token获取profile
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/api/v1/auth/profile", nil)
	req.Header.Set("Authorization", "Bearer "+loginResponse.Token)
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusOK, w.Code)

	var profileResponse models.UserResponse
	err := json.Unmarshal(w.Body.Bytes(), &profileResponse)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), userData.Username, profileResponse.Username)
}

func (suite *APITestSuite) TestGetProfile_WithoutAuth() {
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/v1/auth/profile", nil)
	suite.router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusUnauthorized, w.Code)
}

// 运行测试套件
func TestAPISuite(t *testing.T) {
	suite.Run(t, new(APITestSuite))
}
