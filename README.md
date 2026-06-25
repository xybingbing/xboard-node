# xboard-node

Xboard 的 machine 模式节点端。当前版本只保留 REST API 控制面：进程启动后通过面板接口动态发现绑定到本机的节点，并按节点启动内核实例。

## 功能

- 支持 `sing-box` 内核。
- 通过 REST API 拉取节点配置和用户列表。
- 通过 REST API 上报流量、在线、系统状态和机器状态。
- 只支持 machine 模式，控制面只走 REST API。

## 配置

复制 `config.yml.example` 后填写面板地址、机器 ID 和机器 token：

```yaml
panel:
  url: "https://panel.example.com"

machine:
  machine_id: 1
  token: "your-machine-token"
```

也可以使用环境变量覆盖：

```bash
MACHINE_ID=1 MACHINE_TOKEN=your-machine-token API_HOST=https://panel.example.com ./xboard-node -c config.yml
```

## 构建

```bash
make build
```

## 运行

```bash
./xboard-node -c config.yml
```

## 访问日志

用户访问记录会写入独立日志文件，不走应用日志系统。默认路径为当前工作目录下的 `log/access-YYYY-MM-DD.log`，格式为 JSON Lines；可通过 `kernel.access_log_dir` 指定目录。

## 扩展配置

- 自定义路由：[docs-custom-routes.md](docs-custom-routes.md)
- 自定义出站：[docs-custom-outbounds.md](docs-custom-outbounds.md)
- DNS 证书提供商：[docs-dns-providers.md](docs-dns-providers.md)

## License

MPL-2.0
