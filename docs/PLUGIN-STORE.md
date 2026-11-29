# 插件商店

## 结论

**GitHub 托管 + jsDelivr 分发就够了，不需要 Cloudflare。** Cloudflare 只有在「国内访问 jsDelivr 不稳」「要做私有商店」「要做下载统计或签名校验」时才值得加，而且加的是缓存代理，不是另一套商店。

## 为什么不是 raw.githubusercontent.com

浏览器动态 `import()` 要求响应头是 JavaScript 的 MIME：

| 地址 | Content-Type | 能否 import |
| --- | --- | --- |
| `raw.githubusercontent.com/.../x.js` | `text/plain` | 不能，浏览器直接拒绝 |
| `cdn.jsdelivr.net/gh/.../x.js` | `application/javascript` | 能，且带 CORS、全球缓存 |
| 自己的 Pages / Workers 静态资源 | `application/javascript` | 能 |

所以清单可以放 GitHub，**文件地址用 jsDelivr** 最省事；如果站点本来就部署在 Pages 上，同源的 `./plugins/xxx.js` 也可以直接用。

## 静态版怎么工作

1. 打开「设置 → 插件」，前端请求 `./plugins/store.json`；
2. 有清单就按清单渲染卡片，没有就退回内置的 `BUILTIN_PLUGINS`；
3. 点「添加卡片」把条目的 `url` 写进组件 `pluginUrl`，之后就是普通 JS 插件。

清单格式：

```json
{
  "schema": 1,
  "name": "mypage 插件商店",
  "updated": "2026-11-29",
  "plugins": [
    {
      "id": "github",
      "name": "GitHub 仓库",
      "description": "stars / fork / issue / 最近提交 / 最新 Release",
      "icon": "⌥",
      "size": "medium",
      "url": "https://cdn.jsdelivr.net/gh/Heartstrella/mypage@main/static/plugins/github.js"
    }
  ]
}
```

字段说明：

| 字段 | 必填 | 说明 |
| --- | --- | --- |
| `name` | 是 | 卡片标题 |
| `url` | 是 | 插件 ES module 地址，相对路径按当前页面解析 |
| `description` | 否 | 目录里的说明 |
| `icon` | 否 | 一个字符或 Emoji |
| `size` | 否 | `small` / `medium` / `large` / `full` |
| `options` | 否 | 添加卡片时的默认参数 |

## 发布一个插件

1. Fork 仓库，把插件放到 `static/plugins/<id>.js`，在文件头写 `settings` / `settingsHtml`；
2. 在 `static/plugins/store.json` 里加一条，`url` 用 `./plugins/<id>.js`；
3. 提 PR，合并后自动部署到 Pages；
4. 想要 CDN 地址就用
   `https://cdn.jsdelivr.net/gh/Heartstrella/mypage@main/static/plugins/<id>.js`。

Go 版的 Python 插件不能从浏览器安装（要写服务端文件系统）。商店对 Go 版只提供「下载放到 `plugins/` 目录」的说明；后续如果要做一键安装，正确做法是清单里带 `sha256`，服务端下载后校验再落盘，并且必须显式确认。

## 什么时候加 Cloudflare

- 国内访问 jsDelivr 经常超时：用一个 Worker 反代 jsDelivr 或直接托管文件，加 `Cache-Control: max-age=3600`；
- 私有商店：Worker + 访问令牌，清单和文件都鉴权；
- 想做安装统计、版本灰度、清单签名：Worker 里加 KV 和 HMAC，插件文件仍然可以是公开静态资源。

这些都不改变商店协议，只是把 `store.json` 和插件文件的地址换掉，所以先上 GitHub 不会挡后续迁移。

## 安全边界

- JS 插件跑在 Worker 里，但能读同源页面数据、发网络请求，**Worker 不是安全沙箱**；只装信任来源的插件。
- 远程插件不会自动更新，升级要手动改 `pluginUrl` 或重新添加；清单里的版本号目前只作展示。
- Go 版 Python 插件以服务进程权限执行；公网部署前先加认证，别把插件目录暴露成可写。
