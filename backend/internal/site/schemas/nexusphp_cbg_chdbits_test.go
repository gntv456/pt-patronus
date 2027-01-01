// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// cbg（藏宝阁）的 NexusPHP 用户信息用例已随站点迁移失效并移除：该站 2027-01 迁到
// 自研系统（mTorrent JSON API），由 cbg_test.go 的 TestCbg* 覆盖、适配器见 cbg.go。
// 本文件仅保留 chdbits（CHDBits）用例。

package schemas

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNexusPHPFetchCHDBitsUserInfoFromMigratedDefinition(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/index.php":
			_, _ = w.Write([]byte(`
<div id="info_block">
  <a href="userdetails.php?id=444">chd-user</a>
  上传量 6.00 TiB 下载量 2.00 TiB 分享率 3.0 魔力值: 88,888.8 当前活动: 16
</div>`))
		case "/userdetails.php":
			if r.URL.Query().Get("id") != "444" {
				t.Fatalf("detail id = %q, want 444", r.URL.Query().Get("id"))
			}
			_, _ = w.Write([]byte(`
<table>
  <tr><td class="rowhead">用户等级</td><td><img title="Power User"></td></tr>
  <tr><td class="rowhead">加入日期</td><td>2020-10-11 12:13:14</td></tr>
  <tr><td class="rowhead">传输</td><td>上传量 6.00 TiB 下载量 2.00 TiB 分享率 3.0</td></tr>
  <tr><td class="rowhead">魔力值</td><td>88,888.8</td></tr>
</table>`))
		case "/mybonus.php":
			_, _ = w.Write([]byte(`<div>你当前每小时能获取 55.75 个魔力值</div>`))
		case "/getusertorrentlistajax.php":
			if r.URL.Query().Get("userid") != "444" {
				t.Fatalf("ajax userid = %q, want 444", r.URL.Query().Get("userid"))
			}
			switch r.URL.Query().Get("type") {
			case "seeding":
				_, _ = w.Write([]byte(`<div>16 | 7.00 TiB</div>`))
			case "uploaded":
				_, _ = w.Write([]byte(`<b>13</b> records`))
			default:
				t.Fatalf("unexpected ajax type %q", r.URL.Query().Get("type"))
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	u := fetchTestUserInfo(t, "chdbits", srv.URL)
	assertCoreStats(t, u, "444", "chd-user", "Power User", "2020-10-11", 6*(1<<40), 2*(1<<40), 3, 88888.8)
	if u.BonusPerHour != 55.75 || u.Seeding != 16 || u.Uploads != 13 {
		t.Fatalf("stats = bph %g seeding %d uploads %d", u.BonusPerHour, u.Seeding, u.Uploads)
	}
	if want := int64(7 * (1 << 40)); u.SeedingSize != want {
		t.Fatalf("seeding_size = %d, want %d", u.SeedingSize, want)
	}
}
