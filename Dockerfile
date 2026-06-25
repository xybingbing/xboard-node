# 构建阶段。
FROM golang:1.26-alpine AS builder

RUN apk add --no-cache git

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -ldflags "-s -w \
    -X main.version=$(git describe --tags --always --dirty 2>/dev/null || echo dev) \
    -X main.buildTime=$(date -u +%Y-%m-%dT%H:%M:%SZ)" \
    -tags "with_quic with_utls with_wireguard with_clash_api" \
    -o xboard-node ./cmd/xboard-node

# 运行阶段，sing-box 由 Go 库嵌入。
FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata

COPY --from=builder /build/xboard-node /usr/local/bin/xboard-node

RUN mkdir -p /etc/xboard-node

WORKDIR /etc/xboard-node

# 可以挂载配置文件，也可以使用环境变量提供 machine 配置。
#   docker run -d --network=host \
#     -e apiHost=https://panel.example.com \
#     -e MACHINE_ID=1 \
#     -e MACHINE_TOKEN=YOUR_TOKEN \
#     ghcr.io/cedar2025/xboard-node:latest
#
# 常用环境变量：
#   apiHost / API_HOST      -> 面板地址
#   MACHINE_ID              -> 机器 ID
#   MACHINE_TOKEN           -> 机器 token
#   domain / DOMAIN         -> TLS 域名
#   certFile / CERT_FILE    -> TLS 证书路径
#   keyFile / KEY_FILE      -> TLS 私钥路径
#   logLevel / LOG_LEVEL    -> 日志级别

ENTRYPOINT ["xboard-node"]
CMD ["-c", "/etc/xboard-node/config.yml"]
