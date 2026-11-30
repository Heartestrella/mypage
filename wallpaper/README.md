# go-homepage · Wallpaper Engine 本地 Web 壁纸

这是 `go-homepage` 的 Wallpaper Engine Web 壁纸工程，复用 `static/` 主页，增加 Wallpaper Engine 属性、系统媒体长条双行歌词、音频可视化、桌面快捷方式 Dock，以及可收缩侧栏、多主页面、右上角设置浮窗、图片/视频背景、组件/背景独立透明度、待机自动隐藏和壁纸库快速选择。

## 快速构建

```bash
node scripts/build-wallpaper.mjs
```

产物：

- `build/wallpaper/go-homepage-wallpaper/`：可直接导入的项目目录；
- `dist/go-homepage-wallpaper-<version>.zip`：手动导入包。

构建脚本会用 `GOOS=windows` 编译 `wallpaper/companion` 为 `go-homepage-companion.exe`；如果本机没有 Go，会退化为复制源码。

## 导入

1. 解压 ZIP；
2. 把 `go-homepage-wallpaper` 放进：
   `...\Steam\steamapps\common\wallpaper_engine\projects\myprojects\`
3. 打开 Wallpaper Engine，在 Installed 里选择 **go-homepage · Wallpaper**；
4. 或运行 `install.ps1`，它会复制、启动 companion、调用 CLI。

## 快捷方式

运行 `companion\go-homepage-companion.exe`，控制台会打印：

```
http://127.0.0.1:17321/?token=...
```

把地址填到壁纸属性「快捷方式 / 壁纸库助手地址」。它只读取桌面/公共桌面/OneDrive 桌面的 `.lnk` / `.url`，不会上传任何数据。

## 背景与透明度

右键壁纸 → 属性：

- `背景类型`：主题渐变 / 静态图片 / 循环视频 / 纯色；
- `背景文件`：选择图片或视频；
- `背景地址`：可填 HTTPS 或 `file:///`，优先于文件；
- `背景不透明度`、`背景模糊`、`背景暗色遮罩`：只影响背景层；
- `全局组件不透明度`：只改卡片、Dock、媒体卡和状态条的底色，不影响文字/图标。

设置浮窗的「背景」页也有两个独立滑块：`全局组件不透明度` 和 `背景不透明度`。普通浏览器预览使用设置里的值；壁纸模式如果显式改了属性，以属性为准。

Web 壁纸的视频背景只支持 **WebM / OGV / OGG**。MP4 等格式即使作为属性能选中，CEF 也不保证能播；壁纸库列表会自动对这类视频使用封面图。

## 待机隐藏

设置 → 外观 →「待机隐藏」：

- 可开启/关闭，等待时间默认 60 秒，范围 5–3600 秒；
- 超时后侧栏、卡片、Dock、状态条、媒体卡和音频可视化淡出，只留背景图片/视频；
- 单击任意处恢复，键盘操作也会恢复；
- 设置浮窗或弹窗打开时不会触发。

## 壁纸库快速选择

1. 启动 `companion\go-homepage-companion.exe`，复制带 token 的地址；
2. 在设置 → 背景里填入「助手地址」，或把地址填到壁纸属性「快捷方式 / 壁纸库助手地址」；
3. 点「从壁纸库选择」，会读取 Wallpaper Engine 的 `projects/myprojects`、`projects/431960`、`projects/backup` 和 Steam Workshop `431960` 项目；
4. 点封面即可把图片设为背景；视频项目在文件为 WebM/OGV 时直接作为视频背景，其他类型使用 `preview` 封面图。

Web Wallpaper API 没有枚举壁纸库的接口，所以这一步必须经过本地 companion；它只读 `project.json` 和项目内资源，不上传数据、不修改壁纸项目。

## 主页面与设置

- 左侧栏可以在「页面」里新建、改名、换图标、删除；每个页面有独立组件布局。
- 侧栏可收缩到 76px，状态会保存。
- 设置是右上角浮窗，包含页面 / 组件 / 插件 / 外观 / 背景 / 关于；运行时信息集中在「关于」。
- 壁纸模式的主机数据来自 Wallpaper API（FPS、媒体、128 频段音频），不经过 Go 后端。
- 系统媒体条会按曲名/歌手从 LRCLIB 获取同步歌词，显示当前句 + 下一句；没有网络或没有同步歌词时只显示曲目信息，不影响播放。

## 重要

- `project.json` 的 `visibility` 是 `private`，不要发布 Workshop。
- `.pkg` 是 Scene 壁纸格式，Web 壁纸没有官方 `.pkg` 编译路径；本工程产出 ZIP。
- 详细调研、API 边界和待验证项见 [`../docs/WALLPAPER.md`](../docs/WALLPAPER.md)。
