# 插件商店与官方列表

## 结论

静态版使用 **GitHub Pages 同源托管 + `store.json` 官方清单**。不需要 Cloudflare；只有国内访问不稳、私有商店、统计/签名等需求才考虑加一层缓存代理。

正式插件契约见 [`PLUGIN-SPEC.md`](PLUGIN-SPEC.md)。

## 文件位置

| 内容 | 路径 | 部署后地址 |
| --- | --- | --- |
| 官方清单 | `static/plugins/store.json` | `https://heartestrella.github.io/mypage/plugins/store.json` |
| JS 插件 | `static/plugins/<id>.js` | `https://heartestrella.github.io/mypage/plugins/<id>.js` |
| 规范 | `docs/PLUGIN-SPEC.md` | GitHub blob 链接 |

`static/**` 变更会触发 `.github/workflows/deploy-pages.yml` 把 `static/` 发布到 `gh-pages`。

## 清单 schema 2

```json
{
  "schema": 2,
  "specVersion": "1.0",
  "official": true,
  "name": "mypage 官方插件列表",
  "homepage": "https://github.com/Heartstrella/mypage",
  "spec": "https://github.com/Heartstrella/mypage/blob/main/docs/PLUGIN-SPEC.md",
  "updated": "2026-11-30",
  "plugins": [
    {
      "id": "music",
      "name": "网易云歌单",
      "description": "填歌单链接或 ID 就能播放",
      "icon": "♫",
      "size": "large",
      "url": "./plugins/music.js",
      "version": "1.1.0",
      "author": "go-homepage",
      "official": true,
      "engine": "js",
      "options": { "adapter": "meting", "limit": 50, "list": true, "refresh": 3600 }
    }
  ]
}
```

字段：

| 字段 | 必填 | 说明 |
| --- | --- | --- |
| `schema` | 是 | 固定 `2` |
| `specVersion` | 否 | 当前 `1.0` |
| `official` | 否 | 官方清单为 `true` |
| `name` / `homepage` / `spec` | 否 | 面板展示与规范跳转 |
| `updated` | 否 | 清单更新日期 |
| `plugins[].id` | 是 | 稳定 ID |
| `plugins[].name` | 是 | 展示名称 |
| `plugins[].url` | 是 | ES module 地址；相对路径按页面解析 |
| `plugins[].version` | 是 | 语义化版本 |
| `plugins[].description` / `icon` / `size` | 否 | 目录展示 |
| `plugins[].author` / `official` / `engine` | 否 | 来源与运行时 |
| `plugins[].options` | 否 | 安装时默认选项 |

## 安装状态

前端 `renderPluginCatalog()` 读取清单后：

1. 把 `pluginUrl` 去掉查询串，与条目的 `url` 比较，找出该插件已安装的卡片；
2. 未安装显示「安装」；
3. 已安装同版本显示「再添加」，并显示「已安装 N」和「移除」；
4. 已安装但 `pluginVersion` 低于清单版本显示「更新」；
5. 安装/更新写入 `pluginVersion`，并在 `pluginUrl` 后追加 `?v=<version>` 绕过 ES module 缓存；
6. 更新原地修改已安装卡片，不新增重复卡片；移除会先确认，再删除该插件的全部卡片。

旧卡片没有 `pluginVersion` 时不会被自动判定为可更新；点「更新」或重新安装即可写入版本。

## 发布一个插件

完整审核流程见 [`PLUGIN-REVIEW.md`](PLUGIN-REVIEW.md)；发布者需按 `.github/pull_request_template.md` 提 PR。

1. 在 `static/plugins/` 新建 `<id>.js`，按 `PLUGIN-SPEC.md` 导出 `run(ctx)`；
2. 本地 `node scripts/check-plugins.mjs` 和 `node --check static/plugins/<id>.js`；
3. 在 `static/plugins/store.json` 的 `plugins` 数组里加条目，写 `version` / `author` / `official` / `engine`；
4. 在 `static/index.html` 打开页面，从「设置 → 插件」实际安装并打开卡片验证；
5. 更新 `updated`，提交并推送 `main`；Pages 自动部署；
6. 线上检查 `https://heartestrella.github.io/mypage/plugins/store.json` 与 `?v=` 资源。

远程插件也可以用 jsDelivr：

```text
https://cdn.jsdelivr.net/gh/<user>/<repo>@main/static/plugins/<id>.js
```

`raw.githubusercontent.com` 返回 `text/plain`，动态 `import()` 会被浏览器拒绝。

## Go 版 Python 插件

Go 版 Python 插件不能从浏览器一键安装：它需要写入服务端 `plugins/` 目录并以服务进程权限执行。当前商店对 Go 版只提供说明；如果要做一键安装，必须由服务端下载、校验 `sha256`、显式确认后落盘，不能由前端直接写目录。详见 [`PLUGINS.md`](PLUGINS.md)。

## 安全边界

- JS 插件在 Worker 中执行，但 Worker 不是网络安全沙箱；插件能发请求、能读同源页面数据，只安装信任来源。
- 远程插件不会自动更新；清单版本只控制按钮状态，更新需要用户点击。
- 插件存储前缀 `mypage.plugin.` 存在 `localStorage`，同源脚本可读；不要存 token / Cookie。
- 官方清单只收录 `official: true` 且经过审查的条目；第三方条目应使用独立清单，不要直接改官方清单。
