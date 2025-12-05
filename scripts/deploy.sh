#!/bin/bash

# 部署脚本
set -e

echo "Deploying Go Boilerplate..."

# 检查Docker是否运行
if ! docker info > /dev/null 2>&1; then
    echo "Docker is not running. Please start Docker first."
    exit 1
fi

# 构建应用
echo "Building application..."
./scripts/build.sh

# 使用Docker Compose启动服务
echo "Starting services with Docker Compose..."
docker-compose up -d

# 等待服务启动
echo "Waiting for services to start..."
sleep 10

# 检查服务状态
echo "Checking service status..."
docker-compose ps

# 检查健康状态
echo "Checking application health..."
curl -f http://localhost:8080/health || {
    echo "Health check failed. Checking logs..."
    docker-compose logs app
    exit 1
}

echo "Deployment completed successfully!"
echo "Application is running at: http://localhost:8080"
echo "Database admin is available at: http://localhost:8081"
echo "To view logs: docker-compose logs -f app"
echo "To stop: docker-compose down"