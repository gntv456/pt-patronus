// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package middleware

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// 破坏性操作的两步确认：预览指纹 + 一次性令牌。
//
// 既有的 confirm_risk:true 只是个布尔值——客户端想传就传，能防「手滑少点一次」，
// 防不了两类真实事故：
//
//	预览与执行不一致   用户看到「将删除这 3 个」，确认的几秒里列表变了（别的会话、
//	                   定时任务加了条目），执行时按最新内容删——删了用户没看过的东西。
//	重放               同一次确认的请求被重试/重放（网络重试、代理、脚本里的循环），
//	                   破坏性操作就再执行一次。
//
// 协议分两步：
//
//	1. 预览   POST <op>/preview        → 返回 {fingerprint, token}
//	2. 执行   POST <op>  + token       → 服务端校验令牌、按当前内容重算指纹比对、作废令牌
//
// 指纹 = 对「将要影响的对象集合」的确定性摘要（见 Fingerprint）。令牌把操作类型与
// 指纹绑定在一起：A 操作的令牌不能拿去执行 B 操作，内容变了令牌也随之失效。

// RiskConfirmor 签发并校验破坏性操作的确认令牌。
type RiskConfirmor struct {
	mu        sync.Mutex
	secret    []byte
	ttl       time.Duration
	now       func() time.Time
	used      map[string]time.Time // 已作废的令牌摘要 → 作废时刻
	lastSweep time.Time
}

// RiskConfirmTTL 令牌有效期。预览到确认通常只要几秒，给到两分钟足够填确认框。
const RiskConfirmTTL = 2 * time.Minute

// ErrRiskTokenInvalid 令牌无效（格式错、签名不对、类型不符、已过期）。
var ErrRiskTokenInvalid = errors.New("risk token invalid")

// ErrRiskTokenUsed 令牌已被使用过（重放）。
var ErrRiskTokenUsed = errors.New("risk token already used")

// ErrRiskFingerprint 内容与预览时不一致。
var ErrRiskFingerprint = errors.New("content changed since preview")

// NewRiskConfirmor 构造。密钥随机生成：进程重启后旧令牌全部失效（可接受——
// 令牌只活两分钟）；多实例部署下各实例密钥不同，令牌只在签发它的实例上有效。
func NewRiskConfirmor() *RiskConfirmor {
	return newRiskConfirmor(randomSecret(), RiskConfirmTTL, time.Now)
}

func newRiskConfirmor(
	secret []byte, ttl time.Duration, now func() time.Time,
) *RiskConfirmor {
	return &RiskConfirmor{
		secret: secret, ttl: ttl, now: now,
		used: map[string]time.Time{},
	}
}

func randomSecret() []byte {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		// crypto/rand 失败极罕见；退回时间熵只为不 panic，此时令牌仍受一次性表保护。
		return []byte(strconv.FormatInt(time.Now().UnixNano(), 36))
	}
	return b
}

// Fingerprint 对「将要影响的对象集合」算确定性摘要。
//
// 调用方传入对象的稳定标识（如 id），顺序无关、重复无影响：同一集合必然得到
// 同一指纹，集合有任何增减都得到不同指纹。op 参与计算，不同操作互不通用。
func (r *RiskConfirmor) Fingerprint(op string, ids []uint) string {
	seen := make(map[uint]struct{}, len(ids))
	sorted := make([]uint, 0, len(ids))
	for _, id := range ids {
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		sorted = append(sorted, id)
	}
	slices.Sort(sorted)
	parts := make([]string, len(sorted))
	for i, id := range sorted {
		parts[i] = strconv.FormatUint(uint64(id), 10)
	}
	body := op + "\n" + strings.Join(parts, ",")
	sum := hmac.New(sha256.New, r.secret)
	sum.Write([]byte("fingerprint\x00" + body))
	return base64.RawURLEncoding.EncodeToString(sum.Sum(nil)[:12])
}

// Issue 为一次预览签发令牌：绑定操作类型与指纹，有效期 ttl。
func (r *RiskConfirmor) Issue(op, fingerprint string) string {
	exp := r.now().Add(r.ttl).Unix()
	payload := op + "\x00" + fingerprint + "\x00" + strconv.FormatInt(exp, 10)
	mac := r.sign("token\x00" + payload)
	return base64.RawURLEncoding.EncodeToString([]byte(payload)) + "." + mac
}

// Verify 校验令牌并立即作废。三个错误分别对应：令牌本身不可信、重放、内容已变化。
//
// 顺序是「验签 → 判重放并登记 → 比指纹」：
//   - 先判重放：令牌用过就是用过，与当前内容无关。若先比指纹，重放时对象往往已被
//     第一次执行删掉，报出来的是「内容已变化」，把真正的重放掩盖成内容问题。
//   - 指纹不符也作废令牌：被拒的那次尝试已经暴露了令牌，预览也已过期，不该还能用
//     （否则可以拿同一个令牌反复试探不同内容）。
//
// 判重放与登记在同一把锁内完成：同一令牌并发提交两次，只有一次能通过。
func (r *RiskConfirmor) Verify(op, fingerprint, token string) error {
	// 整个校验只读一次时钟：过期判断与已用记录登记必须基于同一时刻。
	// 分开读的话，两次之间时间会前进（调度延迟、GC），已用记录的登记时刻就会
	// 晚于「令牌还有效」的判断时刻，保留期的保证出现缺口。
	now := r.now()
	payload, err := r.open(op, token, now)
	if err != nil {
		return err
	}
	digest := r.sign("used\x00" + token)
	r.mu.Lock()
	defer r.mu.Unlock()
	r.sweepLocked(now)
	// 已用判断用保留期（≥ ttl + 1s）：只要令牌还有效，它的已用记录就一定还在。
	if t, used := r.used[digest]; used && now.Sub(t) < r.retention() {
		return ErrRiskTokenUsed
	}
	r.used[digest] = now
	if fp := payload[1]; fp != fingerprint {
		return ErrRiskFingerprint
	}
	return nil
}

// open 展开并验签令牌，返回 [op, fingerprint, exp]。now 由调用方传入（只读一次时钟）。
//
// 令牌形如 base64(payload) "." base64(mac)，两段要分别解码——整串里有分隔符，
// 整体解码必然失败。
func (r *RiskConfirmor) open(
	op, token string, now time.Time,
) ([]string, error) {
	i := strings.LastIndexByte(token, '.')
	if i <= 0 || i == len(token)-1 {
		return nil, ErrRiskTokenInvalid
	}
	payload, err := base64.RawURLEncoding.DecodeString(token[:i])
	if err != nil {
		return nil, ErrRiskTokenInvalid
	}
	mac := token[i+1:]
	sig := r.sign("token\x00" + string(payload))
	want, err := base64.RawURLEncoding.DecodeString(sig)
	if err != nil {
		return nil, ErrRiskTokenInvalid
	}
	got, err := base64.RawURLEncoding.DecodeString(mac)
	if err != nil || !hmac.Equal(want, got) {
		return nil, ErrRiskTokenInvalid
	}
	parts := strings.Split(string(payload), "\x00")
	if len(parts) != 3 || parts[0] != op {
		return nil, ErrRiskTokenInvalid
	}
	exp, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil || now.Unix() > exp {
		return nil, ErrRiskTokenInvalid
	}
	return parts, nil
}

func (r *RiskConfirmor) sign(msg string) string {
	mac := hmac.New(sha256.New, r.secret)
	mac.Write([]byte(msg))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

// retention 已用记录的保留期：令牌有效期加 1 秒。
//
// 必须长于令牌有效期。令牌过期按整秒判断（exp 向下取整），已用记录按精确时长
// 回收：用同一个 ttl 的话，记录会比令牌早最多 1 秒被回收（exp 取整丢掉的那部分），
// 这一秒里令牌还有效、记录却没了——用过的令牌能再重放一次。多留 1 秒封死窗口。
func (r *RiskConfirmor) retention() time.Duration { return r.ttl + time.Second }

// sweepLocked 回收过期的已用记录。调用方需持锁。
func (r *RiskConfirmor) sweepLocked(now time.Time) {
	if now.Sub(r.lastSweep) < r.retention() {
		return
	}
	retention := r.retention()
	for d, t := range r.used {
		if now.Sub(t) >= retention {
			delete(r.used, d)
		}
	}
	r.lastSweep = now
}
