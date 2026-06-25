#!/usr/bin/env sh
set -eu

BIN_PATH="${BIN_PATH:-/usr/local/bin/xboard-node}"
CONFIG_DIR="${CONFIG_DIR:-/etc/xboard-node}"
CONFIG_PATH="${CONFIG_PATH:-${CONFIG_DIR}/config.yml}"
SERVICE_PATH="${SERVICE_PATH:-/etc/systemd/system/xboard-node.service}"

PANEL_URL="${PANEL_URL:-}"
MACHINE_ID="${MACHINE_ID:-}"
MACHINE_TOKEN="${MACHINE_TOKEN:-}"

usage() {
  cat <<'EOF'
用法:
  install.sh --panel-url URL --machine-id ID --machine-token TOKEN [--binary PATH]

环境变量也可用:
  PANEL_URL, MACHINE_ID, MACHINE_TOKEN, KERNEL_TYPE, BIN_SOURCE
EOF
}

while [ "$#" -gt 0 ]; do
  case "$1" in
    --panel-url|--panel)
      PANEL_URL="$2"
      shift 2
      ;;
    --machine-id)
      MACHINE_ID="$2"
      shift 2
      ;;
    --machine-token|--token)
      MACHINE_TOKEN="$2"
      shift 2
      ;;
    --binary)
      BIN_SOURCE="$2"
      shift 2
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      echo "未知参数: $1" >&2
      usage >&2
      exit 1
      ;;
  esac
done

if [ -z "$PANEL_URL" ] || [ -z "$MACHINE_ID" ] || [ -z "$MACHINE_TOKEN" ]; then
  echo "缺少 panel_url、machine_id 或 machine_token" >&2
  usage >&2
  exit 1
fi

if [ "${BIN_SOURCE:-}" ]; then
  install -m 755 "$BIN_SOURCE" "$BIN_PATH"
elif [ -f ./xboard-node ]; then
  install -m 755 ./xboard-node "$BIN_PATH"
else
  echo "未找到 xboard-node 二进制，请先执行 make build，或用 --binary 指定路径" >&2
  exit 1
fi

mkdir -p "$CONFIG_DIR"
cat >"$CONFIG_PATH" <<EOF
panel:
  url: "${PANEL_URL}"

machine:
  machine_id: ${MACHINE_ID}
  token: "${MACHINE_TOKEN}"

kernel:
  type: "singbox"

log:
  level: "info"
  output: "stdout"
EOF

if command -v systemctl >/dev/null 2>&1; then
  cat >"$SERVICE_PATH" <<EOF
[Unit]
Description=Xboard Node Machine
After=network-online.target
Wants=network-online.target

[Service]
ExecStart=${BIN_PATH} -c ${CONFIG_PATH}
Restart=always
RestartSec=5
LimitNOFILE=1048576

[Install]
WantedBy=multi-user.target
EOF
  systemctl daemon-reload
  systemctl enable --now xboard-node
  echo "已安装并启动 systemd 服务: xboard-node"
else
  echo "已安装二进制和配置；当前系统未检测到 systemd，请手动运行:"
  echo "${BIN_PATH} -c ${CONFIG_PATH}"
fi
