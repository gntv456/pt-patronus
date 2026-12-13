// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package site

import (
	"errors"

	"github.com/hxpt/ptpatronus/internal/httpclient"
)

// KindOf 把站点抓取错误映射为统一分类，供 chain/automation 决定后续动作：
// 凭证失效要提醒用户重新登录，反爬拦截要冷却，网络抖动可以下一轮再试。
// 未识别的错误一律归 transient——宁可多试一轮，也不要把"站点改版导致解析失败"
// 这类问题误报成登录态失效。
func KindOf(err error) httpclient.Kind {
	switch {
	case err == nil:
		return httpclient.KindOK
	case errors.Is(err, ErrNotLoggedIn), errors.Is(err, ErrLoginFailed):
		return httpclient.KindCredential
	case errors.Is(err, httpclient.ErrThrottled):
		return httpclient.KindThrottled
	case errors.Is(err, httpclient.ErrCircuitOpen):
		// 熔断期：本轮跳过，站点本身已被判定为不可用。
		return httpclient.KindChallenged
	case errors.Is(err, ErrChallengeMode):
		return httpclient.KindChallenged
	default:
		return httpclient.KindTransient
	}
}

// IsCredentialError 判断错误是否为「需要用户重新登录」类。
func IsCredentialError(err error) bool {
	return KindOf(err) == httpclient.KindCredential
}

// IsSkippable 判断错误是否为「本轮直接跳过、不必重试」类
// （限流拒发、熔断冷却、被反爬拦截）。
func IsSkippable(err error) bool {
	k := KindOf(err)
	return k == httpclient.KindThrottled || k == httpclient.KindChallenged
}
