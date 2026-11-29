# JS 插件协议

插件是**同源 ES module**，默认在 `static/js/plugin-worker.js` 的 Web Worker 中执行。插件不操作 DOM，只返回结构化数据，由首页统一渲染。

```js
export default {
  id: 'example',
  name: '示例插件',

  async run(ctx) {
    return {
      view: 'kv',            // kv | chart | table | list | text | audio | html | raw
      values: [
        { label: '版本', value: ctx.env.language },
      ],
      latencyMs: 1,
      updatedAt: Math.floor(Date.now() / 1000),
    };
  },
};
```

## ctx

| 字段 | 说明 |
| --- | --- |
| `ctx.env.worker` | 是否在 Worker 中执行 |
| `ctx.env.timezone` / `language` / `pageUrl` | 浏览器环境 |
| `ctx.options` | 卡片编辑器里的选项 |
| `await ctx.fetchJson(url, options)` | CORS JSON 请求，15 秒超时 |
| `await ctx.storageEstimate()` | `navigator.storage.estimate()` 结果 |
| `ctx.pickPath(obj, 'a.b.0.c')` | 点路径取值，`#` 取数组/对象长度 |
| `ctx.fmtBytes(n)` | 字节格式化 |
| `ctx.sleep(ms)` | Promise 延时 |

## 返回格式

- `view: 'kv'`：`values: [{ label, value, unit }]`
- `view: 'chart'`：`series: [{ name, values, color }]`、`labels`、`kind: 'area' | 'line' | 'bar'`、`unit`、`max`
- `view: 'table'`：`columns`、`rows`
- `view: 'list'`：`items: [{ title, meta, url }]`
- `view: 'text'`：`text`
- `view: 'audio'`：`tracks: [{ name, artist, url, cover }]`、`list`（是否显示歌单）、`hint`
- `view: 'html'`：`html`，原样插入卡片，只有自己写的插件才用
- 不传 `view` 时按 `values` / `series` / `rows` / `items` / `tracks` / `html` / `text` 自动判断。

## 插件自己的设置项

插件可以声明 `settings`，首页会把它们渲染进「编辑组件」表单，值直接写进 `widget.options`：

```js
export default {
  id: 'music',
  name: '网易云歌单',
  settings: [
    { key: 'playlist', label: '歌单链接 / ID', type: 'text', placeholder: 'https://music.163.com/#/playlist?id=24381616' },
    { key: 'adapter', label: '接口', type: 'select', default: 'meting', options: [{ value: 'meting', label: 'Meting' }] },
    { key: 'list', label: '显示歌单', type: 'switch', default: true },
  ],
  settingsHtml: '<p class="css-hint">需要说明时写在这里</p>',
  async run(ctx) { /* ctx.options.playlist ... */ },
};
```

字段类型和内置组件一致：`text` / `number` / `textarea` / `select` / `switch` / `list`。改插件地址或脚本内容后，设置面板会重新读取一遍声明。

现成例子：`music.js`，填歌单 ID 就能播；浏览器直连接口要求对方允许 CORS，私密歌单建议用 Go 版。

## 边界

- 浏览器端没有 `subprocess`、`psutil`、系统磁盘、系统进程；这些需要 Go 版或宿主桥接。
- 插件可以发网络请求，只加载你信任的本地插件；不要自动加载远程脚本。
- 插件返回内容会经过现有渲染器转义，但插件仍能读取页面同源资源和发起请求，Worker 不是网络安全边界。
