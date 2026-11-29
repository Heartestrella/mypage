# go-homepage

一个用 Go 写的个人主页 / 导航 Dashboard：单二进制部署、前端零构建，支持天气、系统状态、Docker、RSS、自定义 API、图表和 Python 插件。

界面沿用 ZCode 设计系统：中性灰底、单色品牌、12/8/6px 圆角，靠边框和层级区分信息。

![预览](docs/preview.png)

## 特性

- **单文件部署**：前端 `embed` 进二进制，`go build` 后直接运行。
- **组件化**：天气、CPU/内存/磁盘/网络（曲线/进度条/圆环）、Docker、RSS、公网 IP、站点监控、任意 JSON API、多序列图表、导航书签。
- **Python 插件**：把 `.py` 放进 `plugins/` 就能扩展组件，支持键值、图表、表格、列表、文本视图。
- **可视化编辑**：增删组件、拖拽排序、调整尺寸；主题、强调色、字体、字号、自定义 CSS 均可在线修改。
- **缓存与并发**：按 `refresh` 缓存，singleflight 合并请求，避免打爆上游。

## 快速开始

需要 Go 1.23+。

```bash
go build -o go-homepage .
./go-homepage -addr :8080 -config config.yaml -data ./data -plugins ./plugins
```

打开 <http://localhost:8080>。首次启动会自动生成 `config.yaml`，并带 6 个示例组件。

## 文档

| 文档 | 内容 |
| --- | --- |
| [配置与组件](docs/CONFIG.md) | 全局配置、组件参数、自定义 API、图表、字体、自定义 CSS |
| [Python 插件](docs/PLUGINS.md) | 插件目录、元信息、stdin/stdout 协议、输出视图 |
| [开发与部署](docs/DEVELOPMENT.md) | 目录结构、HTTP API、systemd / Docker / Nginx、设计说明 |
| [纯静态版](docs/STATIC.md) | Cloudflare Workers / GitHub Pages，浏览器直连 API、JS 插件 |
| [部署](docs/DEPLOY.md) | 一键部署按钮、Pages 设置、Cloudflare CLI 与 Secrets |

## 部署

纯静态版可以一键发布，不需要 Go 环境：

[![Deploy to Cloudflare](https://deploy.workers.cloudflare.com/button)](https://deploy.workers.cloudflare.com/?url=https://github.com/Heartestrella/mypage/tree/cf-static)
[![Deploy to GitHub Pages](https://img.shields.io/badge/Deploy-GitHub%20Pages-181717?logo=github&logoColor=white)](https://github.com/Heartestrella/mypage/fork)

GitHub Pages 需要先 Fork，再在 `Settings → Pages` 选 `gh-pages` 分支；步骤见 [部署](docs/DEPLOY.md)。

Go 完整版仍然用 Docker：

```bash
touch config.yaml
docker compose up -d --build
```

也可以直接跑二进制，或参考 [开发与部署](docs/DEVELOPMENT.md) 里的 systemd / Nginx 配置。

## 安全

默认无鉴权，建议只部署在内网，或在反向代理层加 Basic Auth / SSO。Python 插件以服务进程权限执行，没有沙箱，只放可信脚本。

## License

MIT
