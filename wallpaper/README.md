# go-homepage · Wallpaper Engine 本地 Web 壁纸

这是 `go-homepage` 的 Wallpaper Engine Web 壁纸工程，复用 `static/` 主页，增加 Wallpaper Engine 属性、系统媒体、音频可视化、桌面快捷方式 Dock。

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

把地址填到壁纸属性「快捷方式助手地址」。它只读取桌面/公共桌面/OneDrive 桌面的 `.lnk` / `.url`，不会上传任何数据。

## 重要

- `project.json` 的 `visibility` 是 `private`，不要发布 Workshop。
- `.pkg` 是 Scene 壁纸格式，Web 壁纸没有官方 `.pkg` 编译路径；本工程产出 ZIP。
- 详细调研、API 边界和待验证项见 [`../docs/WALLPAPER.md`](../docs/WALLPAPER.md)。
