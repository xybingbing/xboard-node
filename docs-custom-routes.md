# 自定义路由

## 快速示例

```json
{
  "custom_route_rules": [
    {
      "name": "direct-example",
      "match": {"domain_suffixes": ["example.com"]},
      "action": {"type": "direct"}
    },
    {
      "name": "block-ads",
      "match": {"domains": ["ads.example.com"]},
      "action": {"type": "block"}
    },
    {
      "name": "route-warp",
      "match": {"ip_cidrs": ["1.1.1.0/24"], "ports": ["80", "443"]},
      "action": {"type": "route", "target": "warp-out"}
    }
  ]
}
```

## 匹配条件

| 条件 | 说明 | 示例 |
|------|------|------|
| `domains` | 完整域名匹配 | `["api.example.com"]` |
| `domain_suffixes` | 域名后缀匹配 | `["example.com"]` |
| `ip_cidrs` | IP CIDR 范围 | `["10.0.0.0/8"]` |
| `ports` | 端口或端口范围 | `["443", "8000-9000"]` |
| `networks` | 网络协议 | `["tcp"]` 或 `["udp"]` |
| `source_cidrs` | 来源 IP CIDR | `["192.168.1.0/24"]` |
| `source_ports` | 来源端口 | `["1024-65535"]` |

## 动作类型

| 动作 | 说明 |
|------|------|
| `{"type": "direct"}` | 直连 |
| `{"type": "block"}` | 阻断 |
| `{"type": "route", "target": "tag"}` | 路由到指定出站标签 |

## 生效顺序

1. Structured `custom_route_rules` (highest priority)
2. Raw `custom_routes`
3. Built-in blocklist rules
4. Panel routes

## 建议

- 优先使用 `custom_route_rules`，字段结构稳定，适合面板管理。
- 只有需要 sing-box 原生路由能力时，再使用 `custom_routes`。
