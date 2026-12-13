// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package safego

import (
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"
)

// captureLog 临时把 slog 默认 logger 换成写到 buffer 的，返回读取函数与还原函数。
func captureLog(t *testing.T) (read func() string, restore func()) {
	t.Helper()
	var mu sync.Mutex
	var buf strings.Builder
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&lockedWriter{mu: &mu, b: &buf}, nil)))
	return func() string {
		mu.Lock()
		defer mu.Unlock()
		return buf.String()
	}, func() { slog.SetDefault(prev) }
}

// lockedWriter 给 strings.Builder 加锁：panic 的 goroutine 与测试 goroutine 会并发写。
type lockedWriter struct {
	mu *sync.Mutex
	b  *strings.Builder
}

func (w *lockedWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.b.Write(p)
}

// TestGoRecoverKeepsProcessAlive fn panic 后：进程不死、panic 被记录、带调用方给的名字。
// 这是全局兜底（38 个调用点），它要是失效，任何一个后台任务的 panic 都会带走整个服务。
func TestGoRecoverKeepsProcessAlive(t *testing.T) {
	read, restore := captureLog(t)
	defer restore()

	// recovered 是 fn 自己的 defer：它在 recover 兜底的 defer 之前执行，
	// 所以 close 发生在「panic 已经冒出来、但还没被 recover」的时刻，
	// 足以证明 fn 确实 panic 了而不是正常返回。
	done := make(chan struct{})
	Go("test.boom", func() {
		defer close(done)
		panic("boom")
	})

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("panic 的 goroutine 没有结束")
	}
	// recover 发生在 fn 返回之后的 defer 里，日志写入可能略晚于 fn 退出。
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if strings.Contains(read(), "test.boom") {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	logged := read()
	for _, want := range []string{"goroutine panic recovered", "test.boom", "boom"} {
		if !strings.Contains(logged, want) {
			t.Errorf("日志缺 %q：\n%s", want, logged)
		}
	}
	if !strings.Contains(logged, "safego.TestGoRecoverKeepsProcessAlive") {
		t.Errorf("日志缺堆栈（应含本测试函数名）：\n%s", logged)
	}
}

// TestGoRunsNormally 不 panic 时 fn 正常执行完，不产生任何日志。
func TestGoRunsNormally(t *testing.T) {
	read, restore := captureLog(t)
	defer restore()

	var mu sync.Mutex
	hit := 0
	done := make(chan struct{})
	Go("test.calm", func() {
		mu.Lock()
		hit++
		mu.Unlock()
		close(done)
	})
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("fn 没有执行")
	}
	if hit != 1 {
		t.Fatalf("fn 执行了 %d 次, want 1", hit)
	}
	if got := read(); got != "" {
		t.Errorf("正常执行不该写日志，得到：%s", got)
	}
}

// TestGoConcurrent 多个 goroutine 同时 panic 互不干扰，每条都被记录：
// recover 是 per-goroutine 的，但日志 handler 是共享的——并发写不该丢条目或崩。
func TestGoConcurrent(t *testing.T) {
	read, restore := captureLog(t)
	defer restore()

	const n = 20
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		name := "test.concurrent"
		Go(name, func() { defer wg.Done(); panic("c") })
	}
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("有 goroutine 没结束")
	}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if strings.Count(read(), "name=test.concurrent") >= n {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if got := strings.Count(read(), "name=test.concurrent"); got != n {
		t.Fatalf("记录了 %d 条 panic, want %d", got, n)
	}
}

// TestGoNilFn fn 为 nil 时也只是被 recover 记录，不带走进程。
func TestGoNilFn(t *testing.T) {
	read, restore := captureLog(t)
	defer restore()

	done := make(chan struct{})
	Go("test.nilfn", nil)
	go func() {
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			if strings.Contains(read(), "test.nilfn") {
				close(done)
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("nil fn 的 panic 没有被记录")
	}
}
