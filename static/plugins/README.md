# JS 插件协议

插件是**同源 ES module**，默认在 `static/js/plugin-worker.js` 的 Web Worker 中执行。插件不操作 DOM，只返回结构化数据，由首页统一渲染。

```js
export default {
  id: 'example',
  name: '示例插件',

  async run(ctx) {
    return {
      view: 'kv',            // kv | chart | table | list | text | raw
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
- 不传 `view` 时按 `values` / `series` / `rows` / `items` / `text` 自动判断。

## 边界

- 浏览器端没有 `subprocess`、`psutil`、系统磁盘、系统进程；这些需要 Go 版或宿主桥接。
- 插件可以发网络请求，只加载你信任的本地插件；不要自动加载远程脚本。
- 插件返回内容会经过现有渲染器转义，但插件仍能读取页面同源资源和发起请求，Worker 不是网络安全边界。
