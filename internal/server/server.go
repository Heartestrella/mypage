package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"go-homepage/internal/config"
	"go-homepage/internal/widgets"
	"go-homepage/web"
)

// Version 版本号，可由构建脚本通过 -ldflags "-X go-homepage/internal/server.Version=x.y.z" 覆盖
var Version = "dev"

const maxBodySize = 2 << 20 // 2MB

// Server HTTP 服务
type Server struct {
	cfgPath string
	dataDir string
	reg     *widgets.Registry
	logger  *slog.Logger

	mu  sync.RWMutex
	cfg *config.Config
}

// New 创建服务实例
func New(cfgPath, dataDir string, cfg *config.Config, reg *widgets.Registry, logger *slog.Logger) *Server {
	if logger == nil {
		logger = slog.Default()
	}
	return &Server{
		cfgPath: cfgPath,
		dataDir: dataDir,
		reg:     reg,
		logger:  logger,
		cfg:     cfg,
	}
}

// Handler 返回路由
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", s.handleHealth)
	mux.HandleFunc("GET /api/config", s.handleGetConfig)
	mux.HandleFunc("PUT /api/config", s.handlePutConfig)
	mux.HandleFunc("GET /api/presets", s.handlePresets)
	mux.HandleFunc("GET /api/widgets/{id}", s.handleWidget)
	mux.HandleFunc("POST /api/widgets/{id}/action", s.handleWidgetAction)
	mux.HandleFunc("POST /api/preview", s.handlePreview)
	mux.HandleFunc("GET /api/custom.css", s.handleGetCSS)
	mux.HandleFunc("PUT /api/custom.css", s.handlePutCSS)
	mux.HandleFunc("POST /api/custom.css", s.handlePutCSS)

	mux.Handle("/", s.staticHandler())
	return s.withLogging(mux)
}

// ---------- API ----------

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "version": Version, "time": time.Now().Unix()})
}

func (s *Server) handlePresets(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"presets": s.reg.Presets()})
}

func (s *Server) handleGetConfig(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	cfg := s.cfg
	s.mu.RUnlock()
	writeJSON(w, http.StatusOK, cfg)
}

func (s *Server) handlePutConfig(w http.ResponseWriter, r *http.Request) {
	var incoming config.Config
	if err := decodeJSON(r, &incoming); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	incoming.Normalize()
	if err := incoming.Validate(s.reg.Types()); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := incoming.Save(s.cfgPath); err != nil {
		s.logger.Error("保存配置失败", "err", err)
		writeErr(w, http.StatusInternalServerError, "保存配置失败: "+err.Error())
		return
	}
	s.mu.Lock()
	s.cfg = &incoming
	s.mu.Unlock()
	s.logger.Info("配置已更新", "widgets", len(incoming.Widgets))
	writeJSON(w, http.StatusOK, incoming)
}

func (s *Server) handleWidget(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	s.mu.RLock()
	cfg := s.cfg
	s.mu.RUnlock()

	wd, ok := cfg.Find(id)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]any{"ok": false, "error": "组件不存在"})
		return
	}

	if s.reg.IsClientOnly(wd.Type) {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "data": nil, "at": time.Now().Unix()})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()

	start := time.Now()
	force := r.URL.Query().Get("refresh") == "1"
	data, err := s.reg.Fetch(ctx, wd.Type, wd.ID, wd.Options, force)
	if err != nil {
		s.logger.Warn("组件取数失败", "widget", wd.ID, "type", wd.Type, "err", err, "cost", time.Since(start).String())
		writeJSON(w, http.StatusOK, map[string]any{
			"ok": false, "error": err.Error(), "at": time.Now().Unix(),
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok": true, "data": data, "at": time.Now().Unix(),
	})
}

func (s *Server) handleWidgetAction(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req struct {
		Action  string `json:"action"`
		Payload any    `json:"payload"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.Action == "" {
		writeErr(w, http.StatusBadRequest, "缺少 action")
		return
	}

	s.mu.RLock()
	cfg := s.cfg
	s.mu.RUnlock()
	wd, ok := cfg.Find(id)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]any{"ok": false, "error": "组件不存在"})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()
	data, err := s.reg.Action(ctx, wd.Type, wd.ID, wd.Options, req.Action, req.Payload)
	if err != nil {
		s.logger.Warn("组件操作失败", "widget", wd.ID, "action", req.Action, "err", err)
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "data": data, "at": time.Now().Unix()})
}

func (s *Server) handlePreview(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Type    string         `json:"type"`
		Options map[string]any `json:"options"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.Type == "" {
		writeErr(w, http.StatusBadRequest, "缺少组件类型")
		return
	}
	if !s.reg.Types()[req.Type] {
		writeErr(w, http.StatusBadRequest, "未知组件类型: "+req.Type)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()
	data, err := s.reg.Preview(ctx, req.Type, req.Options)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "data": data, "at": time.Now().Unix()})
}

// ---------- 自定义 CSS ----------

func (s *Server) cssPath() string { return filepath.Join(s.dataDir, "custom.css") }

func (s *Server) handleGetCSS(w http.ResponseWriter, r *http.Request) {
	b, err := os.ReadFile(s.cssPath())
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		http.Error(w, "读取自定义 CSS 失败", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
	_, _ = w.Write(b)
}

func (s *Server) handlePutCSS(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 512<<10))
	if err != nil {
		writeErr(w, http.StatusBadRequest, "读取请求体失败")
		return
	}
	if len(body) >= 512<<10 {
		writeErr(w, http.StatusRequestEntityTooLarge, "CSS 超过 512KB 限制")
		return
	}
	if err := os.MkdirAll(s.dataDir, 0o755); err != nil {
		writeErr(w, http.StatusInternalServerError, "创建数据目录失败")
		return
	}
	tmp := s.cssPath() + ".tmp"
	if err := os.WriteFile(tmp, body, 0o644); err != nil {
		writeErr(w, http.StatusInternalServerError, "写入 CSS 失败")
		return
	}
	if err := os.Rename(tmp, s.cssPath()); err != nil {
		writeErr(w, http.StatusInternalServerError, "保存 CSS 失败")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---------- 静态资源 ----------

func (s *Server) staticHandler() http.Handler {
	fileServer := http.FileServer(http.FS(web.FS))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 注意：不要把 "/" 重写成 "/index.html"，http.FileServer 会把
		// /index.html 再 301 回 /，导致重定向循环。
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		fileServer.ServeHTTP(w, r)
	})
}

// ---------- 日志 ----------

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func (s *Server) withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		if r.URL.Path == "/api/health" {
			return
		}
		attrs := []any{
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"cost", time.Since(start).Round(time.Millisecond).String(),
		}
		if rec.status >= 500 {
			s.logger.Error("http", attrs...)
		} else {
			s.logger.Info("http", attrs...)
		}
	})
}

// ---------- 工具 ----------

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]any{"ok": false, "error": msg})
}

func decodeJSON(r *http.Request, v any) error {
	body, err := io.ReadAll(io.LimitReader(r.Body, maxBodySize))
	if err != nil {
		return fmt.Errorf("读取请求体失败")
	}
	if len(body) >= maxBodySize {
		return fmt.Errorf("请求体过大")
	}
	if len(body) == 0 {
		return fmt.Errorf("请求体为空")
	}
	if err := json.NewDecoder(bytes.NewReader(body)).Decode(v); err != nil {
		return fmt.Errorf("JSON 解析失败: %w", err)
	}
	return nil
}
