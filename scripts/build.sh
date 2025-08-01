#!/bin/bash

# Hajimi Go 构建脚本

set -e

echo "🚀 开始构建 Hajimi Go..."

# 检查Go环境
if ! command -v go &> /dev/null; then
    echo "❌ 错误: 未找到Go环境，请先安装Go 1.21+"
    exit 1
fi

# 获取Go版本
GO_VERSION=$(go version | awk '{print $3}')
echo "✅ 检测到Go版本: $GO_VERSION"

# 项目信息
PROJECT_NAME="hajimi-go"
VERSION=$(date +%Y%m%d-%H%M%S)
BUILD_TIME=$(date -u '+%Y-%m-%d %H:%M:%S UTC')
GIT_COMMIT=$(git rev-parse --short HEAD 2>/dev/null || echo "unknown")

echo "📦 项目: $PROJECT_NAME"
echo "🏷️  版本: $VERSION"
echo "🕐 构建时间: $BUILD_TIME"
echo "📝 Git提交: $GIT_COMMIT"

# 创建输出目录
mkdir -p dist

# 构建信息
LDFLAGS="-X 'main.Version=$VERSION' -X 'main.BuildTime=$BUILD_TIME' -X 'main.GitCommit=$GIT_COMMIT'"

echo ""
echo "🔨 开始构建..."

# 本地构建
echo "  📍 构建本地版本..."
go build -ldflags "$LDFLAGS" -o dist/$PROJECT_NAME cmd/server/main.go

# 交叉编译
echo "  🐧 构建Linux版本..."
GOOS=linux GOARCH=amd64 go build -ldflags "$LDFLAGS" -o dist/$PROJECT_NAME-linux-amd64 cmd/server/main.go

echo "  🪟 构建Windows版本..."
GOOS=windows GOARCH=amd64 go build -ldflags "$LDFLAGS" -o dist/$PROJECT_NAME-windows-amd64.exe cmd/server/main.go

echo "  🍎 构建macOS版本..."
GOOS=darwin GOARCH=amd64 go build -ldflags "$LDFLAGS" -o dist/$PROJECT_NAME-darwin-amd64 cmd/server/main.go

# ARM64版本
echo "  🔧 构建ARM64版本..."
GOOS=linux GOARCH=arm64 go build -ldflags "$LDFLAGS" -o dist/$PROJECT_NAME-linux-arm64 cmd/server/main.go
GOOS=darwin GOARCH=arm64 go build -ldflags "$LDFLAGS" -o dist/$PROJECT_NAME-darwin-arm64 cmd/server/main.go

echo ""
echo "✅ 构建完成！生成的文件："
ls -la dist/

echo ""
echo "🎉 构建成功！"
echo "💡 提示："
echo "   - 本地运行: ./dist/$PROJECT_NAME"
echo "   - 复制配置: cp env.example .env"
echo "   - Docker构建: docker build -t $PROJECT_NAME ."