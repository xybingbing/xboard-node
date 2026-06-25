VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
BUILD_TIME ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS := -s -w -X main.version=$(VERSION) -X main.buildTime=$(BUILD_TIME) -X main.commit=$(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)

.PHONY: build clean test docker install build-linux build-linux-arm64 build-all

# 构建当前平台二进制。
build:
	go build -ldflags "$(LDFLAGS)" -tags "with_quic with_utls with_wireguard with_clash_api" -o xboard-node ./cmd/xboard-node

# 构建 Linux amd64 二进制。
build-linux:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -tags "with_quic with_utls with_wireguard with_acme with_clash_api" -o xboard-node-linux-amd64 ./cmd/xboard-node

# 构建 Linux arm64 二进制。
build-linux-arm64:
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -ldflags "$(LDFLAGS)" -tags "with_quic with_utls with_wireguard with_acme with_clash_api" -o xboard-node-linux-arm64 ./cmd/xboard-node

# 构建全部 Linux 目标。
build-all: build-linux build-linux-arm64

# 运行测试。
test:
	go test -v -race -count=1 ./internal/...

# 清理构建产物。
clean:
	rm -f xboard-node xboard-node-linux-*

# 构建 Docker 镜像。
docker:
	docker build -t xboard-node:$(VERSION) -t xboard-node:latest .

# 安装到系统路径。
install: build
	sudo cp xboard-node /usr/local/bin/
	sudo mkdir -p /etc/xboard-node
	@if [ ! -f /etc/xboard-node/config.yml ]; then \
		sudo cp config.yml.example /etc/xboard-node/config.yml; \
		echo "已复制配置到 /etc/xboard-node/config.yml，请填写 machine 配置"; \
	fi
