// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// Package siteicon 服务端代取并缓存站点图标。
//
// 此前浏览器直接向三个来源请求图标：站点本体、icons.duckduckgo.com、
// www.google.com/s2。两个问题：
//
//	隐私   用户的浏览器每次打开站点页，都在向两家第三方（以及各站点）报告
//	       「这个 IP 在用哪些 PT 站」。PT 站的使用本身是敏感信息。
//	可靠   第三方不可达（国内网络对 Google 不通）或被 CSP 拦下时，图标整片裂开。
//
// 改为服务端代取：目标 URL 只能来自库里已配置的站点（端点收站点 id，不收 URL），
// 所以这不是开放代理；结果落盘缓存，过期前不再发任何外部请求。
package siteicon

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/hxpt/ptpatronus/internal/httpclient"
)

// Fetcher 是代取图标所需的 HTTP 能力（由 *httpclient.Client 满足）。
type Fetcher interface {
	Get(
		ctx context.Context, rawURL, cookieStr string, ssrf bool,
	) (*httpclient.Response, error)
}

// 约束。
const (
	// MaxBytes 单个图标的体积上限。favicon 通常几 KB，64px 的 PNG 也在 10KB 内。
	MaxBytes = 256 << 10
	// CacheTTL 磁盘缓存有效期；过期后下一次请求重新代取。
	CacheTTL = 7 * 24 * time.Hour
	// NegativeTTL 代取失败后「记住失败」的时长：站点挂了时不至于每次刷新都去重试。
	NegativeTTL = 30 * time.Minute
	// FetchTimeout 单次代取的超时。
	FetchTimeout = 8 * time.Second
)

// ErrNotFound 所有候选都没有拿到可用图标。
var ErrNotFound = errors.New("site icon: not found")

// ErrTooLarge 上游图标超过体积上限。
var ErrTooLarge = errors.New("site icon: too large")

// Service 代取并缓存站点图标。
type Service struct {
	fetch Fetcher
	dir   string // 缓存目录；为空则不落盘（只在内存缓存）

	mu  sync.Mutex
	mem map[string]*entry
	now func() time.Time
	// inflight 合并同一站点的并发代取（首屏几十个站点同时请求同一个）。
	inflight map[string]*sync.WaitGroup
}

type entry struct {
	data    []byte
	ctype   string
	expires time.Time
	// neg=true 表示这是「代取失败」的负缓存。
	neg bool
}

// New 构造。dir 为缓存目录（自动创建）；fetcher 为 nil 时不可用（Get 恒返回错误）。
func New(dir string, fetch Fetcher) (*Service, error) {
	if dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
	}
	return &Service{
		fetch: fetch, dir: dir,
		mem: map[string]*entry{}, now: time.Now,
		inflight: map[string]*sync.WaitGroup{},
	}, nil
}

// Result 是一次取图标的结果。
type Result struct {
	Data  []byte
	Ctype string
}

// Get 返回站点图标（命中缓存则不发任何外部请求）。
//
// candidates 是该站点的图标候选 URL（按优先级排），由调用方从站点记录推导——
// 本包不接受来自客户端的 URL。
func (s *Service) Get(
	ctx context.Context, siteID uint, candidates []string,
) (Result, error) {
	if s.fetch == nil {
		return Result{}, errors.New("site icon: fetcher not configured")
	}
	key := fmt.Sprintf("%d", siteID)
	if e, ok := s.cached(key); ok {
		return s.fromEntry(e)
	}
	// 同一站点并发请求只代取一次，其余等结果后读缓存。
	s.mu.Lock()
	if w, ok := s.inflight[key]; ok {
		s.mu.Unlock()
		w.Wait()
		if e, ok := s.cached(key); ok {
			return s.fromEntry(e)
		}
		return Result{}, ErrNotFound
	}
	w := &sync.WaitGroup{}
	w.Add(1)
	s.inflight[key] = w
	s.mu.Unlock()
	// 代取方无论正常返回还是 panic，都要放行等待者并清掉 inflight 标记
	// （否则等待者会永久卡住，该站点的图标从此再也取不动）。
	defer func() {
		s.mu.Lock()
		delete(s.inflight, key)
		s.mu.Unlock()
		w.Done()
	}()

	res, err := s.fetchAll(ctx, candidates)
	s.store(key, res, err)
	return res, err
}

// fromEntry 把缓存条目转成结果；负缓存返回 ErrNotFound。
func (s *Service) fromEntry(e *entry) (Result, error) {
	if e.neg {
		return Result{}, ErrNotFound
	}
	return Result{Data: e.data, Ctype: e.ctype}, nil
}

// fetchAll 逐个候选尝试，拿到第一个可用图标即返回。
func (s *Service) fetchAll(
	ctx context.Context, candidates []string,
) (Result, error) {
	var lastErr error = ErrNotFound
	for _, raw := range candidates {
		if raw == "" {
			continue
		}
		r, err := s.fetchOne(ctx, raw)
		if err != nil {
			if !errors.Is(err, ErrNotFound) {
				lastErr = err
			}
			continue
		}
		return r, nil
	}
	return Result{}, lastErr
}

// fetchOne 代取一个候选，校验状态码、内容类型与体积。
func (s *Service) fetchOne(ctx context.Context, raw string) (Result, error) {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return Result{}, ErrNotFound
	}
	ctx, cancel := context.WithTimeout(ctx, FetchTimeout)
	defer cancel()
	// ssrf=false：目标只能是被代取的站点自己（调用方从库里的站点记录推导候选），
	// 内网/环回的站点同样要能取到图标——与站点抓取访问的是同一个地址、同一授权。
	resp, err := s.fetch.Get(ctx, u.String(), "", false)
	if err != nil {
		return Result{}, ErrNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return Result{}, ErrNotFound
	}
	rawType := resp.Header.Get("Content-Type")
	ctype := strings.ToLower(strings.TrimSpace(strings.SplitN(rawType, ";", 2)[0]))
	if !strings.HasPrefix(ctype, "image/") {
		// 站点对不存在的 /favicon.png 常回 200 + HTML（软 404）：这不是图标。
		return Result{}, ErrNotFound
	}
	if len(resp.Body) > MaxBytes {
		return Result{}, ErrTooLarge
	}
	if len(resp.Body) == 0 {
		return Result{}, ErrNotFound
	}
	return Result{Data: resp.Body, Ctype: ctype}, nil
}

// cached 读缓存（内存优先，其次磁盘）。过期条目顺手清掉。
func (s *Service) cached(key string) (*entry, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	if e, ok := s.mem[key]; ok {
		if now.Before(e.expires) {
			return e, true
		}
		delete(s.mem, key)
	}
	if s.dir == "" {
		return nil, false
	}
	// 磁盘缓存跨重启有效：mtime 即写入时刻，过期判断与内存一致。
	path := filepath.Join(s.dir, key+".bin")
	info, err := os.Stat(path)
	if err != nil || now.Sub(info.ModTime()) >= CacheTTL {
		return nil, false
	}
	data, err := os.ReadFile(path)
	if err != nil || len(data) <= 1 {
		return nil, false
	}
	e := &entry{
		data: data[1:], ctype: ctypeOf(data[0]),
		expires: info.ModTime().Add(CacheTTL),
	}
	s.mem[key] = e
	return e, true
}

// store 写缓存（成功与失败都写；失败写负缓存）。
func (s *Service) store(key string, res Result, fetchErr error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	if fetchErr != nil {
		s.mem[key] = &entry{neg: true, expires: now.Add(NegativeTTL)}
		return
	}
	s.mem[key] = &entry{
		data: res.Data, ctype: res.Ctype, expires: now.Add(CacheTTL),
	}
	if s.dir == "" {
		return
	}
	// 文件首字节记录内容类型编号，其后是图标数据。先写临时文件再改名（原子替换），
	// 避免并发读到写了一半的文件。
	code, ok := ctypeCode(res.Ctype)
	if !ok {
		return
	}
	tmp := filepath.Join(s.dir, key+".tmp")
	blob := append([]byte{code}, res.Data...)
	if err := os.WriteFile(tmp, blob, 0o644); err != nil {
		slog.Warn("site icon cache write failed", "site", key, "err", err)
		return
	}
	_ = os.Rename(tmp, filepath.Join(s.dir, key+".bin"))
}

// 内容类型在磁盘上用单字节编号，避免引入分隔符解析。
var ctypes = []string{"image/x-icon", "image/vnd.microsoft.icon", "image/png",
	"image/jpeg", "image/gif", "image/webp", "image/svg+xml", "image/bmp"}

func ctypeCode(ctype string) (byte, bool) {
	for i, c := range ctypes {
		if c == ctype {
			return byte(i), true
		}
	}
	return 0, false
}

func ctypeOf(code byte) string {
	if int(code) < len(ctypes) {
		return ctypes[code]
	}
	return "application/octet-stream"
}

// Candidates 由站点首页地址推导图标候选（按优先级）。
//
// 只用站点自己的地址：站点本地的常见图标位置，不含任何第三方解析服务——
// 把「浏览器直连 DuckDuckGo / Google」换成「服务端直连」没有解决问题，
// 第三方照样知道这个实例在用哪些站。
//
// 候选只保留地址的 scheme + host + 路径：查询串、片段、内嵌凭据都丢掉。
// 它们对定位图标没有意义，拼在路径后面反而会造出永远取不到的地址
// （/x?y=a + /favicon.ico = /x?y=a/favicon.ico），且凭据不该随图标请求外发。
func Candidates(baseURL string) []string {
	u, err := url.Parse(strings.TrimSpace(baseURL))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil
	}
	clean := *u
	clean.RawQuery, clean.Fragment, clean.User = "", "", nil
	clean.RawPath = ""
	base := strings.TrimRight(clean.String(), "/")
	origin := clean.Scheme + "://" + clean.Host
	// 去重保序：base 与 origin 相同时只留一个。
	var out []string
	seen := map[string]bool{}
	push := func(s string) {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	for _, p := range []string{
		"/favicon.ico", "/favicon.png", "/apple-touch-icon.png",
	} {
		push(base + p)
		push(origin + p)
	}
	return out
}
