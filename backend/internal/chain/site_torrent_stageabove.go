// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package chain

// stageabove（戏台之上）.torrent 下载分流 —— 与 site_torrent_piggo.go 同形
// （行数门禁 400）。适配器契约见 internal/site/schemas/stageabove.go；
// 凭据为个人 API Token（site_credential.go）。

import (
	"context"
	"fmt"

	"github.com/hxpt/ptpatronus/internal/site"
	"github.com/hxpt/ptpatronus/internal/site/schemas"
)

// fetchStageAboveTorrentFile 带 Bearer Token GET 下载地址（同站守卫已在上游校验）。
// 401/403 归一为未登录；非种子字节交给 classifyAndConfirm 判定，
// 不静默当成功。
func (c *SiteChain) fetchStageAboveTorrentFile(ctx context.Context, baseURL,
	downloadURL, cred string) ([]byte, string, error) {
	token, err := schemas.StageAboveToken(cred)
	if err != nil {
		return nil, "", err
	}
	resp, err := c.hc.GetWithHeaders(ctx, downloadURL, "", map[string]string{
		"Authorization": "Bearer " + token,
	}, true)
	if err != nil {
		return nil, "", fmt.Errorf("fetch torrent: %s",
			sanitizeURLSecrets(err.Error()))
	}
	if resp.StatusCode == 401 || resp.StatusCode == 403 {
		return nil, "", site.ErrNotLoggedIn
	}
	content, err := c.classifyAndConfirm(ctx, resp, baseURL, downloadURL, "")
	if err != nil {
		return nil, "", err
	}
	return content, torrentFileName(resp, downloadURL), nil
}
