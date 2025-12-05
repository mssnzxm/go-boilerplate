# Go Boilerplate

一个功能完整的Go语言Web应用程序样板项目，包含最佳实践和常用功能。

## 功能特性

- 🚀 高性能HTTP服务器（基于Gin框架）
- 📝 结构化日志系统
- 🔧 灵活的配置管理
- 🗄️ 数据库集成（支持PostgreSQL/MySQL）
- 🔐 JWT认证中间件
- 🌐 CORS支持
- 📊 健康检查端点
- 🐳 Docker容器化支持
- 🧪 完整的单元测试和集成测试
- 📖 详细的API文档

## 项目结构

```
go-boilerplate/
├── cmd/server/          # 应用程序入口点
├── internal/            # 私有应用程序代码
│   ├── config/         # 配置管理
│   ├── handlers/       # HTTP处理器
│   ├── middleware/     # 中间件
│   ├── models/         # 数据模型
│   ├── database/       # 数据库连接和操作
│   ├── logger/         # 日志系统
│   └── service/        # 业务逻辑服务
├── pkg/                # 可被外部应用程序使用的库代码
│   ├── utils/          # 工具函数
│   └── errors/         # 错误处理
├── test/               # 测试文件
│   ├── unit/           # 单元测试
│   └── integration/    # 集成测试
├── configs/            # 配置文件
├── docs/               # 文档
├── scripts/            # 构建和部署脚本
├── deployments/        # 部署配置
├── Dockerfile          # Docker配置
├── Makefile           # 构建脚本
├── go.mod             # Go模块定义
└── README.md          # 项目说明
```

## 快速开始

### 前置要求

- Go 1.19+
- Docker (可选)
- Make (可选)

### 安装和运行

1. 克隆项目
```bash
git clone <repository-url>
cd go-boilerplate
```

2. 安装依赖
```bash
go mod download
```

3. 复制配置文件
```bash
cp configs/config.example.yaml configs/config.yaml
```

4. 运行应用
```bash
# 直接运行
go run cmd/server/main.go

# 或使用Makefile
make run
```

### 使用Docker

```bash
# 构建镜像
docker build -t go-boilerplate .

# 运行容器
docker run -p 8080:8080 go-boilerplate
```

## API文档

启动应用后，访问以下端点：

- `GET /health` - 健康检查
- `GET /api/v1/users` - 获取用户列表
- `POST /api/v1/users` - 创建用户

## 开发指南

### 运行测试

```bash
# 运行所有测试
make test

# 运行单元测试
make test-unit

# 运行集成测试
make test-integration

# 生成测试覆盖率报告
make coverage
```

### 代码格式化

```bash
make fmt
```

### 代码检查

```bash
make lint
```

## 配置

主要配置文件位于 `configs/config.yaml`，包含以下配置项：

- 服务器设置（端口、模式等）
- 数据库连接信息
- 日志配置
- JWT密钥
- 其他应用程序特定设置

## 贡献

欢迎提交Pull Request和Issue！

## 许可证

MIT License