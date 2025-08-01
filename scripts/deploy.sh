#!/bin/bash

# Hajimi Go 部署脚本

set -e

echo "🚀 Hajimi Go 部署脚本"
echo ""

# 函数：显示帮助信息
show_help() {
    echo "用法: $0 [选项]"
    echo ""
    echo "选项:"
    echo "  -h, --help     显示此帮助信息"
    echo "  -t, --type     部署类型 (docker|local|build)"
    echo "  -p, --port     服务端口 (默认: 7860)"
    echo "  -e, --env      环境文件路径 (默认: .env)"
    echo ""
    echo "部署类型:"
    echo "  docker         使用Docker Compose部署"
    echo "  local          本地二进制部署"
    echo "  build          构建并本地部署"
    echo ""
    echo "示例:"
    echo "  $0 --type docker                    # Docker部署"
    echo "  $0 --type local --port 8080         # 本地部署，端口8080"
    echo "  $0 --type build                     # 构建并部署"
}

# 默认值
DEPLOY_TYPE=""
PORT=7860
ENV_FILE=".env"

# 解析命令行参数
while [[ $# -gt 0 ]]; do
    case $1 in
        -h|--help)
            show_help
            exit 0
            ;;
        -t|--type)
            DEPLOY_TYPE="$2"
            shift 2
            ;;
        -p|--port)
            PORT="$2"
            shift 2
            ;;
        -e|--env)
            ENV_FILE="$2"
            shift 2
            ;;
        *)
            echo "❌ 未知选项: $1"
            show_help
            exit 1
            ;;
    esac
done

# 如果没有指定部署类型，询问用户
if [[ -z "$DEPLOY_TYPE" ]]; then
    echo "请选择部署类型:"
    echo "1) Docker Compose (推荐)"
    echo "2) 本地二进制"
    echo "3) 构建并本地部署"
    read -p "请输入选择 (1-3): " choice
    
    case $choice in
        1) DEPLOY_TYPE="docker" ;;
        2) DEPLOY_TYPE="local" ;;
        3) DEPLOY_TYPE="build" ;;
        *) echo "❌ 无效选择"; exit 1 ;;
    esac
fi

echo "📋 部署配置:"
echo "   类型: $DEPLOY_TYPE"
echo "   端口: $PORT"
echo "   环境文件: $ENV_FILE"
echo ""

# 检查环境文件
if [[ ! -f "$ENV_FILE" ]]; then
    echo "⚠️  环境文件 $ENV_FILE 不存在"
    if [[ -f "env.example" ]]; then
        echo "🔧 正在从示例文件创建环境文件..."
        cp env.example "$ENV_FILE"
        echo "✅ 已创建 $ENV_FILE，请编辑配置后重新运行部署"
        echo ""
        echo "📝 必须配置的项目:"
        echo "   - GEMINI_API_KEYS: 您的Gemini API密钥"
        echo "   - PASSWORD: API访问密码"
        exit 1
    else
        echo "❌ 未找到示例环境文件"
        exit 1
    fi
fi

# 检查必要配置
check_config() {
    if ! grep -q "^GEMINI_API_KEYS=" "$ENV_FILE" || grep -q "^GEMINI_API_KEYS=$" "$ENV_FILE"; then
        echo "❌ 错误: 请在 $ENV_FILE 中配置 GEMINI_API_KEYS"
        exit 1
    fi
    echo "✅ 配置检查通过"
}

# Docker部署
deploy_docker() {
    echo "🐳 开始Docker部署..."
    
    # 检查Docker
    if ! command -v docker &> /dev/null; then
        echo "❌ 错误: 未找到Docker，请先安装Docker"
        exit 1
    fi
    
    if ! command -v docker-compose &> /dev/null && ! docker compose version &> /dev/null; then
        echo "❌ 错误: 未找到Docker Compose，请先安装"
        exit 1
    fi
    
    # 设置端口
    export PORT=$PORT
    
    echo "🏗️  构建并启动容器..."
    if docker compose version &> /dev/null; then
        docker compose up -d --build
    else
        docker-compose up -d --build
    fi
    
    echo ""
    echo "✅ Docker部署完成！"
    echo "🌐 访问地址: http://localhost:$PORT"
    echo ""
    echo "📝 常用命令:"
    echo "   查看日志: docker-compose logs -f"
    echo "   停止服务: docker-compose down"
    echo "   重启服务: docker-compose restart"
}

# 本地部署
deploy_local() {
    echo "💻 开始本地部署..."
    
    # 检查二进制文件
    if [[ ! -f "dist/hajimi-go" ]]; then
        echo "❌ 错误: 未找到二进制文件，请先运行构建"
        echo "💡 提示: 运行 ./scripts/build.sh 或选择构建部署选项"
        exit 1
    fi
    
    # 加载环境变量
    export $(grep -v '^#' "$ENV_FILE" | xargs)
    export PORT=$PORT
    
    echo "🚀 启动服务..."
    echo "🌐 访问地址: http://localhost:$PORT"
    echo "⏹️  停止服务: 按 Ctrl+C"
    echo ""
    
    ./dist/hajimi-go
}

# 构建并本地部署
deploy_build() {
    echo "🔨 开始构建并本地部署..."
    
    # 检查Go环境
    if ! command -v go &> /dev/null; then
        echo "❌ 错误: 未找到Go环境，请先安装Go 1.21+"
        exit 1
    fi
    
    # 运行构建脚本
    if [[ -f "scripts/build.sh" ]]; then
        ./scripts/build.sh
    else
        echo "🔨 直接构建..."
        mkdir -p dist
        go build -o dist/hajimi-go cmd/server/main.go
    fi
    
    # 然后本地部署
    deploy_local
}

# 执行部署
echo "🚀 开始部署..."
check_config

case $DEPLOY_TYPE in
    docker)
        deploy_docker
        ;;
    local)
        deploy_local
        ;;
    build)
        deploy_build
        ;;
    *)
        echo "❌ 无效的部署类型: $DEPLOY_TYPE"
        exit 1
        ;;
esac