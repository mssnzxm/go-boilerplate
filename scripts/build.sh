#!/bin/bash

# 构建脚本
set -e

echo "Building Go Boilerplate..."

# 设置构建环境
export CGO_ENABLED=0
export GOOS=linux
export GOARCH=amd64

# 创建构建目录
mkdir -p bin

# 构建应用
echo "Building binary..."
go build -a -installsuffix cgo -ldflags="-w -s" -o bin/go-boilerplate cmd/server/main.go

# 构建Docker镜像
echo "Building Docker image..."
docker build -t go-boilerplate:latest .

echo "Build completed successfully!"
echo "Binary: bin/go-boilerplate"
echo "Docker image: go-boilerplate:latest"