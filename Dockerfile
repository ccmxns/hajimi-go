# 构建阶段
FROM golang:1.21-alpine AS builder

WORKDIR /app

# 安装依赖
RUN apk add --no-cache git

# 复制go mod文件
COPY go.mod go.sum ./
RUN go mod download

# 复制源码
COPY . .

# 构建应用
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main cmd/server/main.go

# 运行阶段
FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata
WORKDIR /root/

# 复制构建的应用
COPY --from=builder /app/main .

# 复制静态文件（如果有）
# COPY --from=builder /app/web ./web

# 暴露端口
EXPOSE 6069

# 设置环境变量
ENV GIN_MODE=release
ENV TZ=Asia/Shanghai

# 运行应用
CMD ["./main"]