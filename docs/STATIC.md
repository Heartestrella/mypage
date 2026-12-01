# 纯静态版

`static/` 是纯前端版本，不依赖 Go 服务、文件系统或 Python，和 Go 版共用同一个仓库（早期在 `cf-static` 分支上开发，现已并入 `main`）。页面可以放到 Cloudflare Workers 静态资源，也可以由 GitHub Actions 发布到 GitHub Pages。

## 能做什么

- 导航书签的图标留空会自动抓站点的 favicon（失败退回首字母），也能填 Emoji 或图片地址。
- 桌面端组件按窗口排布：拖标题栏移动、拖边角缩放，自动吸附网格且不允许重叠；位置和尺寸存在 `localStorage`。
- 设置面板在桌面端从左侧滑入，打开时窗口仍可拖动和缩放，列数尽量保持不变；主题 / 列数 / 版本在左下角。
- 卡片右键可编辑、刷新、重置窗口或删除；空白处右键可添加组件、整理窗口或打开设置。
- 设置 → 外观里有「界面主题」（6 套，各带深色 / 浅色）和「界面动效」，动效可选完整 / 轻微 / 关闭。
- 时钟、搜索、导航书签。
- Open-Meteo 天气（实况 + 5 日预报）。
- 任何支持 CORS 的 JSON API，按点路径提取字段。
- 任何支持 CORS 的 JSON 接口转多序列面积 / 折线 / 柱状图。
- 浏览器环境信息（时区、视口、CPU 线程、设备内存、网络）。
- 浏览器运行状态（JS 堆、DOM 节点、Storage 配额、资源数、帧率）。
- **JS 插件**：同源 ES module，默认在 Web Worker 中执行，支持键值、图表、表格、列表、文本、播放器、HTML 视图；设置项由插件自己声明。
- 网易云歌单播放器：在「设置 → 插件」添加后填歌单 ID 即可，免登录走 Meting 公共接口（需对方允许 CORS）；接自建 NeteaseCloudMusicApi 后可扫码登录，自动填入 Cookie 并绑定「我喜欢的音乐」。
- 主内容底部有全局播放条，支持上一首 / 播放 / 下一首 / 进度 / 歌词面板；歌词用 MIT 许可的 Lyrica 滚动高亮。
- 官方插件列表收录 GitHub、农历、网易云、npm、汇率、加密货币、Hacker News、RSS、世界时钟、快捷链接、公网 IP、每日一言、GitHub 趋势、番茄钟、公共假期、随机密码、JSON 格式化、时间戳转换、编解码工具箱、颜色转换等 25 个条目，多数零配置或一个参数。
- 插件商店：设置里读取 GitHub Pages 的官方 `plugins/store.json`，显示版本 / 安装 / 更新 / 移除状态，见 [PLUGIN-STORE.md](PLUGIN-STORE.md) 和 [PLUGIN-SPEC.md](PLUGIN-SPEC.md)。
- API 失败兜底：接口不可用时读取本地 `fixtures/*.json`，标记为“本地示例”。
- 主题、皮肤、字体、字号、列数、自定义 CSS，全部保存在 `localStorage`。
- 配置 JSON 导入 / 导出，换浏览器可以带走。

![纯静态版](preview-static.png)

![JS 插件](preview-plugins.png)

## JS 插件

插件放在 `static/plugins/`，是普通 ES module：

```js
export default {
  id: 'hello',
  async run(ctx) {
    return {
      view: 'kv',
      values: [{ label: '时区', value: ctx.env.timezone }],
    };
  },
};
```

在「设置 → 插件」可以从官方列表安装；也可以在「组件 → JS 插件」里填相对地址，或把完整 ES module 代码粘进「脚本内容」。默认用 `static/js/plugin-worker.js` 执行，超时或 Worker 不可用时退回主线程。

可用 `ctx.fetchJson()`、`ctx.storageEstimate()`、`ctx.pickPath()`、`ctx.fmtBytes()`、`ctx.sleep()`。完整返回格式和边界见 [plugins/README.md](../static/plugins/README.md)。

浏览器里没有 `subprocess`、`psutil`、系统磁盘和进程；`disk.py` 这类插件只能改成 `storage.estimate()` 的近似显示。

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
https://Heartestrella.github.io/mypage/
```

第一次需要先在 Settings 里启用 Pages；workflow 本身不用 Pages API，只需要 `GITHUB_TOKEN` 写 `gh-pages` 分支。

## Cloudflare Workers

一键部署按钮和完整步骤见 [部署](DEPLOY.md)。

```bash
npm ci
npx wrangler login
npm run deploy
```

或者配置仓库 Secrets 后由 workflow 自动发布：

- `CLOUDFLARE_API_TOKEN`
- `CLOUDFLARE_ACCOUNT_ID`

首次 deploy 会输出 `*.workers.dev` 地址。根目录 `wrangler.toml` 把 `./static` 作为静态资源目录，`worker.js` 只做 GET/HEAD 转发。

## 浏览器 API 的限制

纯静态页面直接 `fetch` 外部接口，接口必须返回 CORS 头。没有 CORS 的接口、需要服务端密钥的接口，静态版无法直接访问；需要另行加一个代理（例如 Worker 路由），当前版本没有内置。

卡片可以配置“失败兜底 JSON”：主接口报错或跨域失败时读取 `static/fixtures/*.json`，并在卡片底部标出“本地示例”。默认的天气、npm、气温趋势卡片已经带了这个兜底。

GitHub API 未登录时限流较严，遇到 `403` 卡片会显示错误；刷新间隔别设太小。

## 配置与数据

- 设置存在当前浏览器 `localStorage`，不会写回 `config.yaml`。
- 换设备用「设置 → 配置备份 → 导出 / 导入」。
- 不要把 API Key 写进静态配置：浏览器里能看到所有请求和密钥。
- 自定义 JS 插件会获得页面同源的网络能力；只放自己信任的插件。

## 不支持

- 系统级 CPU / 内存 / 磁盘 / 进程 / 网络监控；只有页面级运行状态估算。
- Docker、RSS 抓取、站点可用性探测、公网 IP 归属地。
- Go 版的 Python 服务端插件；静态版只支持 JS 插件。
- 服务端缓存、鉴权、常驻定时任务。
- 浏览器不能静默读取网易云已登录 Cookie；扫码登录和自动绑定必须依赖允许 CORS 的自建 NeteaseCloudMusicApi，Meting 模式只能免登录读公开歌单。

这些仍然用 Go 完整版。
