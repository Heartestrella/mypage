# 音乐、歌词与播放条

音乐组件是 `plugins/music.py`（Go 版）和 `static/plugins/music.js`（静态版）共用的一套能力：读网易云歌单、取播放地址、取 LRC，并把当前播放状态同步到主页底部的全局播放条。

## 两种接入方式

| 模式 | 需要什么 | 能读什么 | 登录 |
| --- | --- | --- | --- |
| `meting` | 任意兼容 Meting 的公开接口，默认 `https://api.injahow.cn/meting/` | 公开歌单、公开歌曲 | 不支持 |
| `ncm` | 自建 [NeteaseCloudMusicApi](https://github.com/Binaryify/NeteaseCloudMusicApi)，并允许浏览器跨域 | 公开歌单、账号歌单、私密歌单 | 扫码登录 |

只填歌单链接或数字 ID 时，`meting` 最省事。要读「我喜欢的音乐」、每日推荐或私密歌单，必须用 `ncm`，因为浏览器拿不到网易云自己的登录态。

### 自建 NeteaseCloudMusicApi

```bash
docker run -d --name ncm-api -p 3000:3000 \
  binaryify/netease_cloud_music_api
```

启动后确认接口和 CORS：

```bash
curl -s http://127.0.0.1:3000/login/qr/key
curl -sI http://127.0.0.1:3000/login/qr/key | grep -i access-control
```

如果部署在 NAS 或另一台机器，把 `api` 填成浏览器能访问的地址，例如 `http://192.168.1.10:3000`。不要把没有鉴权的 NCM API 直接暴露到公网；它等价于一个可调用你网易云账号的代理。

## 扫码登录

1. 组件设置里把「接口类型」选成 `NeteaseCloudMusicApi（可登录）`；
2. 「接口地址」填自建 API 的根地址，不能是 Meting 地址；
3. 点「扫码登录网易云」，用网易云音乐 App 扫码；
4. 状态依次是「等待扫码」→「已扫码，请在手机上确认」→「登录成功，Cookie 已填入」。

如果「接口地址」还是空的或还是 Meting 地址，点扫码会先自动探测本机 `http://127.0.0.1:3000`、`http://localhost:3000`（非 localhost 时再试当前主机的 3000 端口）。找到 NCM API 后自动填进「接口地址」；也可以点「检测本机接口」单独探测。

> GitHub Pages 是 HTTPS，浏览器可能因为 Mixed Content / Private Network Access 拒绝访问 `http://127.0.0.1:3000`。这种部署请用 Go 版同源地址，或给 NCM API 套一层 HTTPS 反向代理，再填 HTTPS 地址。

登录成功后设置页会：

- 把返回的 Cookie 写进 `cookie` 字段；
- 把 `adapter` 切到 `ncm`；
- 调 `/user/account` 和 `/user/playlist`，优先选 `specialType === 5`（我喜欢的音乐），把歌单 ID 填进 `playlist`；
- 提示「点击保存生效」。

`autoBind` 默认开启。之后只要 Cookie 有效、歌单留空，插件加载时会自动解析账号并绑定歌单；Cookie 过期就重新扫码。

> 浏览器不能静默读取 `music.163.com` 的 Cookie。所谓“自动获取 Cookie”，实际是扫码登录后由 NCM API 返回，再写进配置；没有后端就没有无感方案。

Cookie 会以明文保存在 Go 版的 `config.yaml` 或静态版的 `localStorage` 里。主页默认没有鉴权，能打开页面的人就能看到配置；不要把带 Cookie 的实例暴露到公网，必要时在反向代理层加 Basic Auth。

## 播放条

有音乐数据时，主内容底部会出现 `#playerDock`：

- 桌面端从左侧栏右侧开始，设置面板打开时让到设置面板右边；
- 移动端贴底，自动避开底部状态栏；
- 显示封面、歌名、歌手、上一首 / 播放 / 下一首、进度、歌词按钮和关闭；
- 当前播放的卡片会隐藏重复的播放控件，只保留封面、曲名和歌单列表；
- 删除音乐组件时播放条一起移除。

播放状态由前端 `Audio` 对象维护，刷新组件数据不会打断当前曲目。VIP / 版权受限曲目拿不到 `url` 会被过滤，并在卡片底部提示。

## 歌词

歌词面板点播放条的「词」展开。歌词来源：

- `meting`：Meting 的 `type=lrc` 返回 LRC 地址，前端按需 `fetch` 文本；
- `ncm`：插件先请求 `/lyric?id=...&lv=-1&kv=-1&tv=-1`，同时取 `lrc.lyric` 和 `tlyric.lyric`；前 12 首直接取歌词和翻译；其余曲目只带懒加载 LRC / 翻译地址，避免几十个请求把自建 API 打满；
- 兜底：如果 Meting 没给 `lrc`，或 NCM `/lyric` 没返回文本，插件会把 `https://api.injahow.cn/meting/?server=netease&type=lrc&id=<歌曲ID>` 填进 `lrc`，前端打开歌词时再取。

歌词面板支持两种显示模式，点面板右上角按钮切换：

- 「右侧全屏」：固定贴右侧、占满视口高度，桌面宽度 `min(460px, 100vw)`，移动端 `100vw`；播放条会缩到左侧，移动端被面板覆盖；
- 「小窗」：贴在播放条上方的浮层，高度 `min(40vh, 360px)`，适合边浏览边看词。

按钮文案会在「右侧全屏」和「小窗」之间切换，状态存在 `body.lyrics-full` 上。

解析和滚动使用 [Lyrica](https://github.com/mahan-ameri/lyrica.js)，MIT 许可，已把压缩版放在：

```text
web/vendor/lyrica.min.js
static/vendor/lyrica.min.js
```

两处都带 `lyrica.LICENSE`。Lyrica 负责行级同步、自动滚动、滚轮 / 触摸滚动和点击行跳转。渲染前会去掉「作词 / 作曲 / 制作人 / 吉他1」这类制作人员行；如果第一句真实歌词晚于 0.5 秒，会补一条 `[00:00.00]♪ 前奏`，避免面板一打开只看到制作名单。纯音乐（LRC 里只有“纯音乐”或制作人员信息）显示「纯音乐，请欣赏」，不渲染空行。

歌词面板每次换曲会换一个干净容器，避免上一首的 Lyrica 实例继续写入；当前实现不做逐字歌词和桌面歌词。

## 双语歌词

设置项 **双语歌词** 默认开启。开启后：

- `ncm` 模式会额外请求 `tv=-1`，读取 `tlyric.lyric`，按时间轴把每句翻译匹配到最近的原文行（容差 1.2 秒）；
- 前端用内置的双语渲染器显示「原文 + 译文」两行，翻译字号为原文的 `.72em`、透明度更低；当前行会高亮并自动滚动；
- 点击任意歌词行可以跳转到该句；切歌、关闭歌词面板会清理定时器；
- `meting` 公共接口没有翻译字段，只能显示原文；设置面板里已注明。要双语请切到 `ncm` 模式并配置可用的 NCM API。

数据示例：

```json
{
  "lrc": "[00:00.00]第一句 original\n[00:05.00]第二句 original",
  "tlyric": "[00:00.80]第一句 translation\n[00:05.20]第二句 translation"
}
```

`tlrc` 既可以是 LRC 文本，也可以是 CORS 可读的 URL；后者会在打开歌词面板时再 `fetch`。

## 最小配置

```yaml
widgets:
  - id: music
    type: plugin-music
    title: 网易云歌单
    size: large
    options:
      playlist: "24381616"
      adapter: meting
      api: "https://api.injahow.cn/meting/"
      autoBind: true
      limit: 30
      list: true
      refresh: 3600
```

扫码登录并保存后，`playlist` 和 `cookie` 会自动补全，不需要手写。

## 常见问题

| 现象 | 原因 | 处理 |
| --- | --- | --- |
| 点扫码提示“需要自建 NCM API” | 本机没探测到 NCM API | 先启动 NeteaseCloudMusicApi，再点「检测本机接口」；HTTPS 页面要填 HTTPS 接口 |
| 二维码不出来 / CORS 报错 | NCM API 没开跨域，或地址浏览器访问不到 | 检查 `Access-Control-Allow-Origin`，换局域网 IP |
| 登录成功但没歌单 | 账号没有公开歌单，或 Cookie 很快失效 | 重新扫码；确认 `/user/playlist` 能返回数据 |
| 歌能播但没歌词 | 该曲目没有 LRC，或 Meting / NCM 的 LRC 地址失效 | 先打开一次歌词触发懒加载；仍失败就换曲目或换 Meting 接口 |
| 播放条不出现 | 当前没有任何可播放曲目 | 看卡片底部提示，确认接口不是只返回试听 / 无版权 |
