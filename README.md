# go-homepage

Go 写的个人主页 / 导航 Dashboard：单二进制、前端零构建，天气、系统状态、Docker、RSS、自定义 API、图表、Python 插件。

![预览](docs/preview.png)

## 部署

两种形态，先选一个：

| 方式 | 需要什么 | 能力 |
| --- | --- | --- |
| **纯静态版**（Cloudflare Workers / GitHub Pages） | 一个 GitHub 账号，0 台服务器 | 书签、天气、任意 CORS API、图表、JS 插件；数据在浏览器里取，配置存 `localStorage` |
| **自托管 Go 版** | 一台能跑容器的机器（NAS 就行） | 全部功能：CPU/内存/磁盘/网络/Docker/RSS、Python 插件、服务端缓存与密钥 |

**一键部署纯静态版**

[![Deploy to Cloudflare](https://deploy.workers.cloudflare.com/button)](https://deploy.workers.cloudflare.com/?url=https://github.com/Heartestrella/mypage)
[![Deploy to GitHub Pages](https://img.shields.io/badge/Deploy-GitHub%20Pages-181717?logo=github&logoColor=white)](https://github.com/Heartestrella/mypage/fork)

Cloudflare 点按钮就能出站；GitHub Pages 需要 Fork 后在 `Settings → Pages` 选 `gh-pages` 分支（GitHub 没给一键开关）。细节见 [部署](docs/DEPLOY.md)。

在线示例：<https://Heartestrella.github.io/mypage/>。

**自托管 Go 版**

```bash
docker run -d --name homepage -p 8080:8080 \
  -v "$PWD/data:/app/data" \
  ghcr.io/heartestrella/mypage:latest
```

首次启动会自己生成 `config.yaml`。或者 `go build -o go-homepage . && ./go-homepage`，systemd / Nginx / compose 见 [开发与部署](docs/DEVELOPMENT.md)。

静态版和本地版的差别：静态版没有服务端，取不到的接口（要密钥、无 CORS）就没法用，也不显示本机 CPU/磁盘；好处是零运维、免费、随时可弃。

## 特性

- **单文件部署**：前端 `embed` 进二进制，`go build` 后直接运行。
- **组件化**：天气、CPU/内存/磁盘/网络（曲线/进度条/圆环）、Docker、RSS、公网 IP、站点监控、任意 JSON API、多序列图表、导航书签（图标自动取 favicon，也可填 Emoji 或图片）、网易云歌单播放器。
- **插件**：Python（Go 版）和 ES module（静态版）两种插件，支持键值、图表、表格、列表、文本、播放器、HTML 视图，以及暂停/继续这类按钮回调；设置项由插件自己声明，密码类字段打码。自带 GitHub、节气倒计时、qBittorrent、Jellyfin、Uptime Kuma、域名证书、网易云歌单（NCM 双语歌词）、歌词（本地 LRC / companion 多源聚合 / LRCLIB）、汇率、加密货币、Hacker News、npm 包、RSS、世界时钟、快捷链接、公网 IP、每日一言、GitHub 趋势、番茄钟、公共假期。
- **插件商店**：官方清单放 GitHub Pages，设置里显示官方 / 版本 / 已安装状态，支持安装、更新、再添加和移除；插件也可走 jsDelivr 分发。
- **Wallpaper Engine 本地壁纸**：`wallpaper` 分支把主页打包成 Web 壁纸项目，支持可收缩侧栏、多主页面、右上角设置浮窗、图片/视频背景、组件与背景独立透明度、待机自动隐藏、Wallpaper Engine 壁纸库快速选择、用户属性、系统媒体、128 频段音频可视化、暂停/FPS；桌面快捷方式和壁纸库由本地 companion 读取，Actions 产出可手动导入的 ZIP（Web 壁纸没有官方 `.pkg` 路径）。壁纸模式的主机数据走 Wallpaper API，不依赖 Go 后端。
- **窗口式布局**：桌面端每个组件是一扇窗口，拖标题栏移动、拖八向边角缩放，按网格吸附且互不重叠，位置尺寸随配置保存；卡片右键可编辑、刷新、重置窗口、删除或添加组件；窄屏自动回退流式单列。设置面板在桌面端从左侧滑入，主题 / 列数 / 版本收在左下角。
- **可视化编辑**：增删组件、列表拖拽排序；6 套界面主题（各带深色 / 浅色）、强调色、字体、字号、自定义 CSS 均可在线修改；界面动效三档可调（完整 / 轻微 / 关闭）。
- **音乐与歌词**：网易云歌单支持 Meting 免登录，也可接入自建 NeteaseCloudMusicApi 扫码登录、自动绑定「我喜欢的音乐」；主内容底部有全局播放条，歌词用 MIT 许可的 [Lyrica](https://github.com/mahan-ameri/lyrica.js) 做滚动高亮。独立的「歌词」插件按 本地 LRC → companion 多源聚合（QQ / 网易云 / 酷狗 / LRCLIB）→ 纯前端 LRCLIB 的顺序取词，没有 companion 也能用；策略参考 [AF Media Bar](https://github.com/af-desktop/AF-Media-Bar)（MIT），详见 [THIRD-PARTY-NOTICES.md](THIRD-PARTY-NOTICES.md)。
- **缓存与并发**：按 `refresh` 缓存，singleflight 合并请求，避免打爆上游。

## 文档

| 文档 | 内容 |
| --- | --- |
| [配置与组件](docs/CONFIG.md) | 全局配置、组件参数、自定义 API、图表、字体、自定义 CSS |
| [插件规范](docs/PLUGIN-SPEC.md) | 正式 spec 1.0：JS / Python 契约、视图、存储、动作、清单和审查清单 |
| [插件审核](docs/PLUGIN-REVIEW.md) | PR 流程、CI 检查、人工审查、Copilot / CodeQL 的边界 |
| [Python 插件](docs/PLUGINS.md) | 插件目录、元信息、stdin/stdout 协议、输出视图 |
| [开发与部署](docs/DEVELOPMENT.md) | 目录结构、HTTP API、systemd / Docker / Nginx、发布流程 |
| [插件商店](docs/PLUGIN-STORE.md) | 清单格式、发布流程、GitHub / jsDelivr / Cloudflare 怎么选 |
| [纯静态版](docs/STATIC.md) | Cloudflare Workers / GitHub Pages，浏览器直连 API、JS 插件 |
| [Wallpaper Engine](docs/WALLPAPER.md) | Web 壁纸 API、桌面快捷方式 companion、Actions 本地导入包 |
| [音乐与歌词](docs/MUSIC.md) | 网易云两种接入方式、扫码登录、自动绑定、播放条与 Lyrica 歌词 |
| [部署](docs/DEPLOY.md) | 一键部署按钮、Pages 设置、Cloudflare CLI、镜像与 Releases |

## 安全

默认无鉴权，建议只部署在内网，或在反向代理层加 Basic Auth / SSO。Python 插件以服务进程权限执行，没有沙箱，只放可信脚本。

## License

MIT，完整文本见 [LICENSE](LICENSE)；第三方声明见 [THIRD-PARTY-NOTICES.md](THIRD-PARTY-NOTICES.md)。
