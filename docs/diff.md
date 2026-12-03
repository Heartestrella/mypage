# companion 依赖 diff

壁纸版（`wallpaper` 分支）里，哪些内置插件/功能离开本地 companion 就不可用，哪些只是降级，哪些完全无关。结论按代码实测整理，不是按文档推断。

一句话：**插件目录里的 25 个内置插件没有一个依赖 companion**；依赖 companion 的全是壁纸壳层的能力——桌面 Dock、壁纸库、本地视频背景、媒体控制、剪贴板粘贴、系统状态。

## 1. 判定方法

Web 壁纸跑在 CEF 里，没有 Node、文件系统、注册表、进程和 COM。只要功能需要下面任意一项，就必须有 companion：

- 读桌面 `.lnk` / `.url`、解析快捷方式目标、启动外部程序；
- 读注册表、扫 Steam / Wallpaper Engine 目录；
- 读 Windows 剪贴板；
- 调 SMTC（系统媒体会话）或发送媒体键；
- 读本机文件并绕过 `file://` 限制（本地视频）；
- 读 CPU / 内存 / 磁盘 / 开机时长等系统指标。

只用 `fetch` + DOM + `localStorage` 的插件不需要 companion；它们受的是另一套限制（CORS、CEF 网络策略），和 companion 无关。

## 2. 总表

| 功能 | 没有 companion | 需要的接口 | 依赖等级 |
| --- | --- | --- | --- |
| 桌面快捷方式 Dock（列出/图标/点击启动） | 列表为空，提示「快捷方式助手未启动」；无法启动 | `GET /shortcuts`、`POST /launch` | **硬依赖** |
| 壁纸库选择背景（列出/封面/视频预览） | 弹窗直接报错，列不出任何壁纸 | `GET /wallpapers`、`GET /wallpaper-cover`、`GET /wallpaper-media` | **硬依赖** |
| 已选壁纸库背景的持续显示 | companion 停掉后背景 404/空白 | 同上（每次渲染重新拼 URL） | **硬依赖** |
| 本地视频背景（绝对路径 / `file:///`） | CEF 报 `MEDIA_ELEMENT_ERROR`，视频不播 | `GET /media-file?path=` | **硬依赖**（视频） |
| 媒体条上一首/播放暂停/下一首 | 按钮仍在，点击静默无效 | `POST /media` | **硬依赖**（控制） |
| 系统状态卡的 CPU/内存/磁盘/开机时长 | 只显示 FPS，其余显示「companion 未连接」 | `GET /sysinfo` | 部分依赖 |
| 壁纸设置里的「粘贴」按钮 | 浏览器剪贴板常挂起，700ms 后失败；可手动/屏幕键盘输入 | `GET /clipboard` | 部分依赖 |
| 本地图片背景（绝对路径） | 回退 `file:///`，可能能显示但未在真机验证 | `GET /media-file` | 部分依赖（不保证） |
| 系统媒体条歌词 / 歌词插件 | 只走纯前端 LRCLIB（英文歌为主，中文歌经常没有）；没有 QQ/酷狗/网易云 逐字歌词和翻译 | `GET /lyrics` | **部分依赖（有降级）** |

## 3. 硬依赖清单

### 3.1 桌面快捷方式 Dock

- 页面：`wallpaper/wallpaper-bridge.js` 的 `loadShortcuts()` / `renderDock()` / `launchShortcut()`。
- 接口：`GET /shortcuts?token=…` 返回 `{items:[{id,name,target,args,workingDir,url,kind,icon}]}`；`POST /launch {id}` 只允许启动清单里已有的条目。
- 无 companion：`shortcutsEndpoint()` 拿不到合法地址时直接写 `地址不是本机 HTTP 服务`；有地址但服务没起时写 `快捷方式助手未启动`，Dock 为空。
- 注意：图标是 `data:image/png;base64` 直接内嵌，`/icon/<id>` 接口不是 Dock 的必需项。

### 3.2 Wallpaper Engine 壁纸库

- 页面：`static/js/app.js` 的 `openWallpaperLibrary()` / `loadWallpaperLibrary()` / `chooseLibraryWallpaper()`。
- 接口：`/wallpapers` 扫描 `projects/myprojects`、`projects/431960`、`projects/backup`、Workshop `431960`；`/wallpaper-cover`、`/wallpaper-media` 只服务扫描结果里的资源。
- 无 companion：弹窗提示 `没有可用的 companion 地址…` 或 `连接壁纸库失败`，没有任何可选壁纸。
- 关键点：即使选好了背景，配置里只存 `libraryId` / `libraryKind`，每次渲染都由当前 companion 地址重新拼 URL。**companion 不开，壁纸库背景就是空白**，不是一次性依赖。

### 3.3 本地视频背景

- 代码：`mediaUrl()`。绝对路径命中 `webm/ogv/ogg/png/jpg/...` 时改写成 `/media-file?path=…`；没有 companion 就退回 `file:///C:/...`。
- 真机结论：CEF 直接加载 `file:///…webm` 会报 `MEDIA_ELEMENT_ERROR: Format error`，所以**本地视频必须有 companion**。
- 图片没有同样明确的失败记录，理论上 `file:///` 可能能显示，但仓库没有真机验证，按「不保证」处理。

### 3.4 媒体控制

- 页面：`wallpaper-bridge.js` 的 `mediaControl()`，按钮在系统媒体长条上。
- 接口：`POST /media {action: toggle|next|prev|stop}`，companion 在 Windows 上用 `keybd_event` 发媒体键，不依赖具体播放器。
- 无 companion：`mediaControl()` 直接 return，按钮点了没反应；**展示**（曲名/歌手/封面/进度/歌词）仍然正常，因为元数据来自 Wallpaper API，歌词由标准插件 `static/plugins/lyrics.js` 在没有 companion 时自动降级为纯前端 LRCLIB。

### 3.5 歌词（可选增强，非硬依赖）

- 页面：`static/plugins/lyrics.js`（标准 JS 插件，`store.json` 已登记）；壁纸壳层 `wallpaper-bridge.js` 的 `loadLyricsViaPlugin()` 通过 `window.ghRunJsPlugin` 调用同一个插件，再喂给 `renderLyricsPreview()`。
- 接口：`GET /lyrics?title=&artist=&album=&duration=&providers=&token=`，返回 `{found, source, score, wordLevel, lines[], tried[], latencyMs, hint, cached}`。
- 有 companion：QQ 音乐优先（逐字 + 翻译），其余 网易云 / 酷狗 / LRCLIB 并发，统一 Jaro-Winkler 评分（标题 0.40 / 歌手 0.40 / 专辑 0.10 / 时长 0.10，≥80 直接采纳），128 条内存缓存（命中 1h、未命中 30s）。
- 无 companion：插件自动回退纯前端 LRCLIB，用同一套评分；LRCLIB 对中文歌覆盖很差，这是有/无 companion 体验差距最大的一项，但**不是必须**——媒体条没有歌词也能正常显示曲名/进度。
- 已知限制：汽水音乐搜索接口返回空体，provider 保留但当前不可用；网易云公开搜索对热门歌常只返回翻唱版本，原唱命中率低。

## 4. 部分依赖（有降级）

| 功能 | 降级后的样子 | 说明 |
| --- | --- | --- |
| 系统状态卡 | 只保留 FPS；CPU/内存/磁盘/uptime 显示「companion 未连接」 | `fetchRuntime()` 请求 `/sysinfo` 失败就把这些字段置空，不报错 |
| 剪贴板粘贴 | 回退 `navigator.clipboard.readText()`，700ms 超时；再失败弹 toast | CEF 的 `file://` 页面里这个 API 经常一直 pending，实际等于不可用；手动输入和屏幕键盘不受影响 |
| 本地图片背景 | 回退 `file:///` | 没有真机验证，不作为可用能力承诺 |
| 歌词 | 回退纯前端 LRCLIB（`lyrics.js` 内部自动处理，调用方无需分支） | 没有 QQ/酷狗/网易云 多源和逐字歌词；companion 请求失败会记入 `tried[].state = "error"` 并提示 `warning` |

## 5. 完全不需要 companion

### 5.1 插件目录（25 个，全部不依赖）

| 插件 | 数据来源 | companion |
| --- | --- | --- |
| `hello` | 本地 | 无 |
| `sine` | 本地计算 | 无 |
| `json` | 本地解析 | 无 |
| `codec` | 本地编解码 | 无 |
| `color` | 本地换算 | 无 |
| `timestamp` | 本地 + `Intl` | 无 |
| `password` | `crypto.getRandomValues` | 无 |
| `pomodoro` | 插件存储 + 定时器 | 无 |
| `worldclock` | `Intl`，无网络 | 无 |
| `lunar` | 本地算法 | 无 |
| `storage` | `navigator.storage.estimate` | 无 |
| `bookmarks` | 本地链接列表 | 无 |
| `player` | 音频直链 / 播放器 | 无（本地路径见 6.1） |
| `music` | Meting / 自建 NCM 接口 | 无 |
| `rss` | rss2json | 无 |
| `quote` | hitokoto | 无 |
| `holidays` | Nager.Date | 无 |
| `ipinfo` | ipwho.is / ipinfo.io | 无 |
| `npm` | registry.npmjs.org | 无 |
| `github` | GitHub API | 无 |
| `github-user` | GitHub API | 无 |
| `github-trending` | GitHub Search API | 无 |
| `hackernews` | Algolia HN API | 无 |
| `crypto` | Coinlore | 无 |
| `exchange` | currency-api（jsDelivr） | 无 |

这些插件在壁纸里能用，前提是接口允许 CORS、CEF 能出网；它们**不会**因为 companion 没开而失效，也**不能**借 companion 绕过 CORS。

### 5.2 内置组件

| 组件 | 说明 | companion |
| --- | --- | --- |
| 导航书签 `bookmarks` | 纯前端列表 + favicon | 无 |
| 天气 `weather` | 公开天气接口 | 无 |
| 自定义 API `custom` | 直接请求用户填的地址 | 无 |
| 图表 `chart` | 直接请求 + SVG 渲染 | 无 |
| JS 插件 `jsplugin` | 见 5.1 | 无 |
| 浏览器信息 `browser` | `navigator` | 无 |

### 5.3 页面能力

- 页面管理、拖拽布局、窗口吸附、主题/强调色/字体、组件与背景透明度；
- 待机自动隐藏、屏幕键盘（纯鼠标输入）；
- 背景：主题渐变、HTTPS 图片/视频、WebEngine 属性里的 `file:///` 视频（同样受 3.3 限制）；
- 系统媒体长条：元数据、封面、播放进度、双行歌词（无 companion 时为纯前端 LRCLIB）、音频可视化（Wallpaper API + 前端请求）；
- FPS 显示（Wallpaper API 或 `requestAnimationFrame` 采样）。

## 6. 关键误区

### 6.1 本地音频不受 companion 支持

`/media-file` 的 MIME 白名单只有 `webm / ogv / ogg / png / jpg / jpeg / gif / webp / avif / bmp / svg`，**没有 mp3 / m4a / wav / flac**。播放器插件里的 `st.audio.src` 也是原样赋值，不经过 `mediaUrl()`。

所以：

- `C:\Music\a.mp3` 这种本地路径，有没有 companion 都播不了；
- 要放本地音乐，得起一个本地 HTTP 服务（或直接填 `https://` 直链），companion 帮不上；
- `music` 插件同理，只认可 CORS 的在线接口。

### 6.2 companion 不是通用代理

- `/media-file` 只读绝对路径、只放行白名单扩展名，不能当任意文件读取或 CORS 代理；
- `/wallpapers` 只读，不能切换、删除、修改壁纸项目；
- `/launch` 只能启动 `/shortcuts` 里已登记的条目，不能执行任意命令；
- 所有功能接口都要 token；`/health` 和首页不要 token。**token 错 = 等同于没启动**。

### 6.3 CORS 与来源限制

companion 只放行 `Origin: null`、`file://`、`http(s)://127.0.0.1|localhost|[::1]`。壁纸是本地文件页，通常是 `Origin: null`，能过；普通网页挂在公网域名下会被 403，这也是「为什么浏览器预览有时连不上」的常见原因。

### 6.4 壁纸库只支持 Windows

`scanWallpaperLibrary()` 在非 Windows 上直接返回「壁纸库读取仅支持 Windows」；`/sysinfo`、`/clipboard`、`/media` 也只在 Windows 编译实现。macOS/Linux 上 companion 只有 `/health` 和空壳接口。

## 7. Go 版 Python 插件与 companion 无关

`plugins/*.py` 的 16 个插件（`disk`、`qbittorrent`、`jellyfin`、`uptime`、`dnscheck`、`rss`、`music` 等）跑在 Go 服务端，靠的是 Python 子进程，不是 companion。Go 版还有一批原生组件（Docker、系统状态、RSS 等）也是同样的情况。

壁纸版没有 Go 进程，所以这批插件在壁纸里**根本不存在**——原因是没有后端，不是缺 companion。同理，静态版（GitHub Pages）也只能用 JS 插件。

## 8. 自测清单

```bash
# companion 是否活着（不需要 token）
curl -s http://127.0.0.1:17321/health

# 带 token 验证各能力
curl -s "http://127.0.0.1:17321/shortcuts?token=$TOKEN"
curl -s "http://127.0.0.1:17321/wallpapers?token=$TOKEN"
curl -s "http://127.0.0.1:17321/sysinfo?token=$TOKEN"
curl -s "http://127.0.0.1:17321/clipboard?token=$TOKEN"
curl -s -X POST "http://127.0.0.1:17321/media?token=$TOKEN" \
  -H 'Content-Type: application/json' -d '{"action":"toggle"}'
```

页面侧自测：

- [ ] 关掉 companion，刷新壁纸：Dock 应显示「快捷方式助手未启动」，其余卡片正常；
- [ ] 打开「从壁纸库选择」：应明确报错而不是空白弹窗；
- [ ] 选一张视频壁纸当背景，再关 companion：背景应变空，说明是运行时依赖；
- [ ] 本地 `C:\...\x.webm` 背景：companion 开时能播，关时黑屏；
- [ ] 媒体条：关 companion 后曲名/歌词仍在，三个控制键无反应；
- [ ] 性能卡：关 companion 后只剩 FPS；
- [ ] 任意插件卡片（`sine`、`github`、`json`）：companion 开关不影响。

## 9. 代码位置索引

| 能力 | 前端 | companion |
| --- | --- | --- |
| 快捷方式 Dock | `wallpaper/wallpaper-bridge.js` `loadShortcuts` / `renderDock` / `launchShortcut` | `main.go` `handleShortcuts` / `handleLaunch` / `list-shortcuts.ps1` |
| 壁纸库 | `static/js/app.js` `openWallpaperLibrary` / `loadWallpaperLibrary` / `chooseLibraryWallpaper` | `library.go` `scanWallpaperLibrary` / `handleWallpapers` / `serveWallpaperAsset` |
| 本地媒体 | `static/js/app.js` `localMediaPath` / `mediaUrl` | `main.go` `handleMediaFile` |
| 媒体控制 | `wallpaper/wallpaper-bridge.js` `mediaControl` / `bindMediaControls` | `main.go` `handleMedia` / `media_windows.go` |
| 歌词 | `static/plugins/lyrics.js`；`wallpaper/wallpaper-bridge.js` `loadLyricsViaPlugin` / `applyLyricsResult` | `lyrics_http.go` `handleLyrics`；`lyrics.go` `FetchLyrics`；`lyrics_providers.go` / `lyrics_parse.go` / `lyrics_crypto.go` |
| 剪贴板 | `static/js/app.js` `wpKeyboardPaste` | `main.go` `handleClipboard` |
| 系统状态 | `static/js/app.js` `fetchRuntime` | `main.go` `handleSysInfo` / `sysinfo_windows.go` |
| 地址与 token | `companionBase` / `companionEndpoint` / `shortcutsEndpoint` | `main.go` `checkToken` / `cors` |

## 10. 变更记录

| 日期 | 变更 |
| --- | --- |
| 2026-12-03 | 首版：逐一核对 25 个内置 JS 插件、6 个内置组件与壁纸壳层能力，标注硬依赖/部分依赖/无关 |
| 2026-12-03 | 新增 3.5 歌词：标准插件 `lyrics.js`，有 companion 走 `/lyrics` 多源聚合，无则纯前端 LRCLIB；总表/部分依赖/代码索引同步 |
