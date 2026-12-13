// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package tr

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// newStatsServer 返回的假 TR：session-get 回填 freeSpaceRaw（原样拼进 JSON，
// 空串表示不带该字段），torrent-get 回空列表。
func newStatsServer(freeSpaceRaw string) *httptest.Server {
	const sid = "SID-free"
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Transmission-Session-Id") != sid {
			w.Header().Set("X-Transmission-Session-Id", sid)
			w.WriteHeader(409)
			return
		}
		_, _ = io.ReadAll(r.Body)
		_, _ = io.WriteString(w, `{"result":"success","arguments":{
			"downloadSpeed":1,"uploadSpeed":2,`)
		if freeSpaceRaw != "" {
			_, _ = io.WriteString(w, "\"download-dir-free-space\":"+freeSpaceRaw+",")
		}
		_, _ = io.WriteString(w, `"torrents":[]}}`)
	})
	return httptest.NewServer(h)
}

// TestTRGlobalStatsFreeSpace 磁盘余量取自 session-get 的 download-dir-free-space。
// 刷流的磁盘门控只认 GlobalStats.FreeSpace，TR 此前恒为 0，门控在 TR 上形同虚设。
func TestTRGlobalStatsFreeSpace(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want int64
	}{
		{"正常值", "123456789", 123456789},
		{"字段缺失则 0（未暴露）", "", 0},
		{"负值表示未知则 0", "-1", 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			srv := newStatsServer(c.raw)
			defer srv.Close()
			st, err := New(srv.URL, "", "").GlobalStats(context.Background())
			if err != nil {
				t.Fatalf("GlobalStats: %v", err)
			}
			if st.FreeSpace != c.want {
				t.Errorf("FreeSpace=%d, want %d", st.FreeSpace, c.want)
			}
			if st.DLRate != 1 || st.UPRate != 2 {
				t.Errorf("速率不应受影响: dl=%d up=%d", st.DLRate, st.UPRate)
			}
		})
	}
}
