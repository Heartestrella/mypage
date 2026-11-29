# 纯静态版

`cf-static` 分支里的 `static/` 是纯前端版本，不依赖 Go 服务、文件系统或 Python。页面可以放到 Cloudflare Workers 静态资源，也可以由 GitHub Actions 发布到 GitHub Pages。

## 能做什么

- 时钟、搜索、导航书签。
- Open-Meteo 天气（实况 + 5 日预报）。
- 任意支持 CORS 的 JSON API，按点路径提取字段。
- 任意支持 CORS 的 JSON 接口转多序列面积 / 折线 / 柱状图。
- 浏览器环境信息（时区、视口、CPU 线程、设备内存、网络）。
- 主题、字体、字号、列数、自定义 CSS，全部保存在 `localStorage`。
- 配置 JSON 导入 / 导出，换浏览器可以带走。

![纯静态版](preview-static.png)

## 本地预览

```bash
python3 -m http.server 8080 --directory static
```

打开 <http://localhost:8080>。

## GitHub Pages

1. 仓库 **Settings → Pages → Build and deployment → Source** 选 **Deploy from a branch**，分支选 `gh-pages`，目录选 `/ (root)`。
2. 推送 `static/` 或手动跑 `Publish static site to gh-pages` workflow；它会把 `static/` 发布到 `gh-pages` 分支。
3. 站点地址通常是：

```text
https://heartstrella.github.io/mypage/
```

第一次需要先在 Settings 里启用 Pages；workflow 本身不用 Pages API，只需要 `GITHUB_TOKEN` 写 `gh-pages` 分支。

## Cloudflare Workers

```bash
cd worker
npm install
npx wrangler login
npm run deploy
```

或者配置仓库 Secrets 后由 workflow 自动发布：

- `CLOUDFLARE_API_TOKEN`
- `CLOUDFLARE_ACCOUNT_ID`

首次 deploy 会输出 `*.workers.dev` 地址。`worker/wrangler.toml` 把 `../static` 作为静态资源目录；Worker 本身只做 GET/HEAD 转发。

## 浏览器 API 的限制

纯静态页面直接 `fetch` 外部接口，接口必须返回 CORS 头。没有 CORS 的接口、需要服务端密钥的接口，静态版无法直接访问；需要另行加一个代理（例如 Worker 路由），当前版本没有内置。

GitHub API 未登录时限流较严，遇到 `403` 卡片会显示错误；刷新间隔别设太小。

## 配置与数据

- 设置存在当前浏览器 `localStorage`，不会写回 `config.yaml`。
- 换设备用「设置 → 配置备份 → 导出 / 导入」。
- 不要把 API Key 写进静态配置：浏览器里能看到所有请求和密钥。

## 不支持

- 本机 CPU / 内存 / 磁盘 / 网络监控。
- Docker、RSS 抓取、站点可用性探测、公网 IP 归属地。
- Python 插件。
- 服务端缓存、鉴权。

这些仍然用 Go 完整版。
