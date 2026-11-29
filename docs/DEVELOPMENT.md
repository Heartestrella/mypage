# 开发与部署

## 目录结构

```text
go-homepage/
├── main.go                  # 入口：参数解析、加载插件、启动 HTTP 服务、优雅退出
├── config.yaml              # 配置（首次运行自动生成）
├── internal/
│   ├── config/config.go     # 配置结构、默认值、校验、原子写入
│   ├── server/server.go     # HTTP 路由、静态资源、自定义 CSS、日志
│   └── widgets/             # 组件实现 + 注册表 + 缓存
│       ├── base.go          # Registry / Preset / 选项工具 / HTTP 工具
│       ├── plugin.go        # Python 插件加载与执行
│       ├── weather.go  system.go  docker.go  rss.go
│       ├── ipinfo.go  httpcheck.go  custom.go  chart.go  bookmarks.go
│       └── *_test.go
├── plugins/                 # Python 插件（hello / disk / sine 示例）
├── web/                     # 前端（embed 进二进制）
│   ├── index.html
│   ├── css/style.css
│   └── js/app.js
└── docs/                    # 文档与预览图
```

前端不经过 npm / 打包器，改完 `web/` 重新 `go build` 即可。

## 构建与测试

```bash
make build        # 注入版本号，输出 ./go-homepage
make run          # 构建并启动
make test vet fmt
./go-homepage -version
```

不加 `-ldflags` 也能 `go build`，只是 `/api/health` 里拿到的是默认版本号。CI 见 `.github/workflows/ci.yml`：`gofmt` 检查、`go vet`、`go build`、`go test`，外加一次 Docker 构建并对容器里的 `/api/health` 做冒烟。

## 发布

打 tag 即发布，不需要本地打包：

```bash
git tag v0.1.0
git push origin v0.1.0
```

`release.yml` 会并行做三件事：编译 linux/amd64、linux/arm64、darwin/amd64、darwin/arm64、windows/amd64 五个平台（产物含 `plugins/` 与 `checksums.txt`）→ 建 GitHub Release → 推多架构镜像到 `ghcr.io/heartestrella/mypage`，标签为 `0.1.0`、`0.1`、`latest`。

也可以在 Actions 页面手动运行 Release，输入 `v0.1.0`，它只负责创建标签，之后的流程与推送标签一致（避免同一版本跑两遍）。

镜像默认是私有的，首次拉取前把 Packages 可见性改成 Public，或者 `docker login ghcr.io`。

## 运行参数

```bash
./go-homepage -addr :8080 -config config.yaml -data ./data -plugins ./plugins
```

| 参数 | 默认值 | 说明 |
| --- | --- | --- |
| `-addr` | `:8080` | HTTP 监听地址 |
| `-config` | `config.yaml` | 配置文件路径（不存在时自动生成） |
| `-data` | `./data` | 数据目录，存放 `custom.css` 等 |
| `-plugins` | `./plugins` | Python 插件目录，不存在则跳过 |
| `-python` | `python3` | Python 解释器路径 |
| `-v` | `false` | 输出调试日志 |

## HTTP API

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/api/health` | 健康检查 |
| GET | `/api/config` | 读取配置 |
| PUT | `/api/config` | 保存配置（整体覆盖） |
| GET | `/api/presets` | 组件元信息（前端表单据此生成） |
| GET | `/api/widgets/{id}` | 拉取组件数据，`?refresh=1` 跳过缓存 |
| POST | `/api/preview` | 临时预览某个组件配置，不入缓存 |
| GET / PUT | `/api/custom.css` | 读取 / 保存自定义 CSS |

`/api/widgets/{id}` 返回：

```json
{ "ok": true, "data": { "...": "组件相关" }, "at": 1795851979 }
```

失败时 `ok: false` 并带 `error` 字段，前端直接在卡片里展示。

## systemd

```ini
# /etc/systemd/system/go-homepage.service
[Unit]
Description=go-homepage
After=network.target

[Service]
ExecStart=/opt/go-homepage/go-homepage -addr :8080 -config /opt/go-homepage/config.yaml -data /opt/go-homepage/data -plugins /opt/go-homepage/plugins
Restart=always
RestartSec=3
User=www-data

[Install]
WantedBy=multi-user.target
```

```bash
sudo systemctl enable --now go-homepage
```

## Docker

```bash
touch config.yaml          # 先建好文件，避免被挂载成目录
docker compose up -d --build
```

访问 <http://localhost:8080>。需要 Docker 组件时，取消 `docker-compose.yml` 里 socket 那行注释，并把 `data` 目录权限交给容器内的 `app` 用户（uid 10001）。

镜像运行阶段已安装 `python3`，并会把 `plugins/` 只读挂进容器。

## Nginx 反向代理

```nginx
location / {
    proxy_pass http://127.0.0.1:8080;
    proxy_set_header Host $host;
    proxy_set_header X-Real-IP $remote_addr;
    proxy_http_version 1.1;
}
```

## 运行说明

- **默认无鉴权**，请部署在内网或通过反向代理加 Basic Auth / SSO；公网暴露前务必加认证。
- 天气使用 Open-Meteo（免费、无需 Key）；公网 IP 依次尝试 ipapi.co → ipwho.is → ip-api.com。
- 组件请求默认 25 秒超时，失败会在卡片里显示错误并按 `refresh` 周期重试。
- 服务端不持久化组件数据，重启后首次加载会重新拉取。
- Python 插件以服务进程权限执行，无沙箱；只放可信脚本。

## 设计约束

- UI 使用 ZCode 设计 token：中性灰底、单色品牌、12/8/6px 圆角层级、`text-ui` 字号标度，不用渐变和发光阴影。
- 字号统一改 `--ui-font-size`，不要改 `html` 根字号；圆角和间距不随字号缩放。
- 深色 / 浅色共用同一套 token，只替换变量值。

## Roadmap

- [ ] 可选的访问令牌 / Basic Auth
- [x] 图表 API 组件（面积 / 折线 / 柱状，多序列）
- [x] 配置导入 / 导出 JSON
- [x] Python 插件
- [ ] iframe / 网页快照组件
- [ ] 配置热重载（监听文件变化）
- [ ] 组件市场
- [ ] PWA 与移动端手势
