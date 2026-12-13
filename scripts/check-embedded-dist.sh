#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The PTPatronus Authors
#
# 内嵌前端产物不得包含第三方图标解析服务。
#
# 起因：backend/internal/web/dist 是 embed 进后端二进制的分发产物，且被 git 跟踪。
# 站点图标改为服务端代取之后，源码与新构建都已不含 DuckDuckGo / Google 的图标接口，
# 但被跟踪的那份内嵌产物没跟着更新——不跑前端构建直接 go build 打出来的二进制，
# 仍在向两家第三方报告「这个实例在用哪些 PT 站」，且不含任何后续前端改动。
# 与 check-extension-bundle.py 是同一类问题（被跟踪的构建产物会过期）。
#
# 这里不做整份构建比对（那需要先构建前端）：只查「会泄露站点使用情况」这个具体风险，
# 确定性、秒级、不依赖构建。
#
# 用法：bash scripts/check-embedded-dist.sh [目录]
#       目录缺省为 backend/internal/web/dist
# 过期即 exit 1。修复：make embed-preview（构建前端并拷入内嵌目录）后提交。

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DIST="${1:-$ROOT/backend/internal/web/dist}"

# 第三方图标解析服务的完整域名。只列完整形态，避免误伤注释/测试里的散词。
PATTERNS=(
  'icons\.duckduckgo\.com'
  'google\.com/s2/favicons'
)

if [ ! -d "$DIST" ]; then
  echo "[embed-dist] SKIP: 目录不存在 $DIST"
  exit 0
fi

FOUND=0
for pat in "${PATTERNS[@]}"; do
  # shellcheck disable=SC2016
  while IFS= read -r f; do
    [ -z "$f" ] && continue
    echo "[embed-dist] FAIL: $(basename "$f") 含第三方图标解析服务（$pat）"
    FOUND=1
  done < <(grep -rlE -- "$pat" "$DIST" 2>/dev/null || true)
done

if [ "$FOUND" -ne 0 ]; then
  cat >&2 <<'EOF'
内嵌的前端产物是旧的：仍在向第三方图标服务报告本实例使用的站点。
修复：make embed-preview   （构建前端并拷入 backend/internal/web/dist），然后提交产物。
EOF
  exit 1
fi

echo "[embed-dist] OK：内嵌前端产物不含第三方图标解析服务（$DIST）"
