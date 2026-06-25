# 自定义出站

## 快速示例

```json
{
  "custom_outbounds": [
    {
      "tag": "warp",
      "protocol": "wireguard",
      "settings": {
        "peers": [{"address": "162.159.195.1"}],
        "private_key": "aMzA..."
      }
    },
    {
      "tag": "us-proxy",
      "protocol": "socks",
      "settings": {"servers": [{"address": "1.2.3.4", "port": 1080}]},
      "proxy_tag": "warp"
    }
  ]
}
```

## 支持的协议

| 协议 |
|------|
| vmess |
| vless |
| trojan |
| shadowsocks |
| socks |
| http |
| wireguard |
| tuic |
| hysteria2 |
| anytls |
| naive |
| mieru |

## 核心字段

| 字段 | 必填 | 说明 |
|------|------|------|
| `tag` | 是 | 出站标签，路由规则会引用它 |
| `protocol` | 是 | 协议类型 |
| `settings` | 是 | 协议原生配置 |
| `proxy_tag` | 否 | 链式代理目标，填写另一个出站的标签 |

## 建议

- 优先使用 `custom_outbounds`，由面板下发并跟随节点配置。
- 只有需要 sing-box 原生字段时，再使用 `kernel.custom_outbound`。
