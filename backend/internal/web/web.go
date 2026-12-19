// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// Package web 用 go:embed 把前端构建产物（dist/）打进后端二进制，
// 使 Docker 镜像成为单文件完整产品（后端 API + Web UI）。
//
// 本地开发：dist/ 为占位 index.html，前端走 vite dev server（:5173 代理 /api）。
// 生产/Docker：Dockerfile 先 npm build 前端，把 dist/ 覆盖为真实产物再 go build。
package web

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"
)

//go:embed all:dist
var distFS embed.FS

// FS 返回以 dist 为根的嵌入文件系统。
func FS() fs.FS {
	sub, err := fs.Sub(distFS, "dist")
	if err != nil {
		// dist 一定存在（编译期 embed 保证），不会到这里
		panic(err)
	}
	return sub
}

// noCache：index.html 永远回源校验，它是唯一指向最新 chunk 的入口。
const noCache = "no-cache, must-revalidate"

// Handler 返回一个 SPA 静态处理器：文件存在则直出，否则回退 index.html
// （前端路由由 vue-router 接管）。
//
// 两条边界必须守住，否则会把 404 变成「200 + HTML」的毒响应：
//
//   - /assets/ 下是带内容哈希的构建产物，文件不存在说明请求的是旧版本残留
//     （用户缓存了旧 index.html / 旧 chunk）。这里必须回 404，绝不回落
//     index.html：否则浏览器拿到 200 + text/html 的 .css/.js，Vite 的 preload
//     会报 "Unable to preload CSS for /assets/xxx.css"，Service Worker 还会把
//     这份 HTML 存进缓存，让错误永久留在这台设备上。
//   - index.html 必须 no-cache：它指向当前版本的 chunk，被缓存后升级就会一直
//     引用已删除的 hash 文件。
func Handler() http.Handler {
	fsys := FS()
	fileServer := http.FileServer(http.FS(fsys))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rel := strings.TrimPrefix(r.URL.Path, "/")

		// 真实文件：index.html 不缓存，其余交给 FileServer 按扩展名定 MIME。
		if rel != "" {
			if st, err := fs.Stat(fsys, rel); err == nil && !st.IsDir() {
				if rel == "index.html" {
					w.Header().Set("Cache-Control", noCache)
				}
				fileServer.ServeHTTP(w, r)
				return
			}
		}

		// 构建产物缺失：明确 404，绝不回落 HTML。
		if strings.HasPrefix(rel, "assets/") {
			http.Error(w, "asset not found", http.StatusNotFound)
			return
		}

		// SPA fallback：未命中路径（前端路由 / 根路径）返回 index.html。
		w.Header().Set("Cache-Control", noCache)
		r.URL.Path = "/"
		fileServer.ServeHTTP(w, r)
	})
}
