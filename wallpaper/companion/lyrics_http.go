// /lyrics 接口的缓存与 HTTP 处理。
package main

import (
	"net/http"
	"strings"
	"sync"
	"time"
)

type lyricsCacheEntry struct {
	resp  *LyricsResponse
	expAt time.Time
}

const (
	lyricsCacheLimit   = 128
	lyricsCacheTTL     = time.Hour
	lyricsCacheFailure = 30 * time.Second
)

var (
	lyricsCacheMu sync.Mutex
	lyricsCache   = map[string]lyricsCacheEntry{}
)

func loadLyricsCache(key string) (*LyricsResponse, bool) {
	lyricsCacheMu.Lock()
	defer lyricsCacheMu.Unlock()
	e, ok := lyricsCache[key]
	if !ok || time.Now().After(e.expAt) {
		return nil, false
	}
	cp := *e.resp
	cp.Cached = true
	return &cp, true
}

func storeLyricsCache(key string, resp *LyricsResponse) {
	ttl := lyricsCacheTTL
	if !resp.Found {
		ttl = lyricsCacheFailure
	}
	lyricsCacheMu.Lock()
	defer lyricsCacheMu.Unlock()
	if len(lyricsCache) >= lyricsCacheLimit {
		var oldestKey string
		var oldest time.Time
		for k, v := range lyricsCache {
			if oldestKey == "" || v.expAt.Before(oldest) {
				oldestKey, oldest = k, v.expAt
			}
		}
		delete(lyricsCache, oldestKey)
	}
	cp := *resp
	cp.Cached = false
	lyricsCache[key] = lyricsCacheEntry{resp: &cp, expAt: time.Now().Add(ttl)}
}

func (s *Server) handleLyrics(w http.ResponseWriter, r *http.Request) {
	if !s.checkToken(r) {
		writeJSON(w, http.StatusForbidden, map[string]any{"error": "token"})
		return
	}
	req := parseLyricsQuery(r)
	if req.Title == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "title required"})
		return
	}
	if len(req.Providers) > 0 {
		// 只保留认识的来源
		known := map[string]bool{lyricsSourceLRCLIB: true, lyricsSourceNetEase: true, lyricsSourceQQMusic: true,
			lyricsSourceKugou: true, lyricsSourceSoda: true}
		parts := strings.Split(req.Providers, ",")
		kept := parts[:0]
		for _, p := range parts {
			p = strings.TrimSpace(p)
			if known[p] {
				kept = append(kept, p)
			}
		}
		req.Providers = strings.Join(kept, ",")
	}
	resp := FetchLyrics(req)
	lyricsWriteJSON(w, http.StatusOK, resp)
}
