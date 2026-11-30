// Package web 将前端静态资源打包进二进制。
package web

import "embed"

//go:embed index.html css js vendor
var FS embed.FS
