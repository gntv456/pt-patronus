#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The PTPatronus Authors
# 发版后自动在 Discussions → Announcements 发公告帖（发版自动化最后一环）。
# 调用方：flutter-release.yml publish-release 的 "Post release announcement" 步骤。
#
# 依赖（仓库 Variables，非敏感，gh variable set 配置一次）：
#   DISCUSSION_REPO_ID / DISCUSSION_ANNOUNCE_CATEGORY_ID
# 输入：$1 = 版本号（无 v 前缀）；CHANGELOG.md 需有该版本段落（无段落则跳过不报错）。
# 已有同名标题的帖子时跳过（幂等：rerun 不重复发）。
set -euo pipefail

ver="${1:?用法: post-release-announcement.sh <版本号>}"
title="v${ver} 发布公告"

root="$(cd "$(dirname "$0")/../.." && pwd)"
# 用 bash 调用，不直接执行：仓库里的 .sh 没有可执行位（git 模式 100644），直接执行会
# Permission denied、退出码 126——1.03.33 发版时这条自动化第一次真跑就停在这里，
# 而它排在发布流程的最后，失败时 Release 已发出、只缺公告。
body="$(bash "$root/.github/scripts/extract-changelog.sh" "$ver")"
if [ -z "$body" ]; then
  echo "[announce] CHANGELOG 无 ${ver} 段落，跳过公告"
  exit 0
fi
# 两个仓库 Variable 未配置时不报错：公告是发版的最后一步，排在 Release 之后，
# 不该因为少两个展示用的配置就让整个 job 标红。脚本会带着 :? 展开直接退出，
# 与「未配则安静跳过」的约定不符，所以在这里先判。
if [ -z "${DISCUSSION_REPO_ID:-}" ] || [ -z "${DISCUSSION_ANNOUNCE_CATEGORY_ID:-}" ]; then
  echo "[announce] 未配置 DISCUSSION_REPO_ID / DISCUSSION_ANNOUNCE_CATEGORY_ID，跳过公告"
  exit 0
fi
body="${body}

---
下载与升级见 [Release v${ver}](https://github.com/gntv456/pt-patronus/releases/tag/v${ver})；Docker 用户 \`docker compose pull && docker compose up -d\`。升级务必保留 ./data 卷。"

repo_id="${DISCUSSION_REPO_ID:?缺 DISCUSSION_REPO_ID（gh variable set 配置）}"
cat_id="${DISCUSSION_ANNOUNCE_CATEGORY_ID:?缺 DISCUSSION_ANNOUNCE_CATEGORY_ID}"

# 幂等：查已有同名帖
existing="$(gh api graphql -f query='{ repository(owner: "gntv456", name: "pt-patronus") { discussions(first: 20, categoryId: "'"$cat_id"'") { nodes { title } } } }' --jq ".data.repository.discussions.nodes[] | select(.title == \"$title\") | .title" 2>/dev/null || true)"
if [ -n "$existing" ]; then
  echo "[announce] 已有同名公告帖，跳过"
  exit 0
fi

# 注意编码：正文含大量中文，必须按 UTF-8 读 stdin。直接 sys.stdin.read()
# 用的是系统默认编码（Windows 上是 GBK），会把中文读成乱码后发出去；
# 实测：本机跑这个脚本发出的帖子全是乱码（CI 上 Linux 默认 UTF-8 才没暴露）。
# 改走 stdin.buffer 显式 decode('utf-8')，不依赖平台默认。
payload="$(mktemp)"
trap 'rm -f "$payload"' EXIT
cat > "$payload" <<VAR_EOF
{"query":"mutation(\$repo: ID!, \$cat: ID!, \$title: String!, \$body: String!) { createDiscussion(input: {repositoryId: \$repo, categoryId: \$cat, title: \$title, body: \$body}) { discussion { url } } }","variables":{"repo":"$repo_id","cat":"$cat_id","title":"$title","body":$(python -c 'import json,sys;sys.stdout.write(json.dumps(sys.stdin.buffer.read().decode("utf-8")))' <<< "$body")}}
VAR_EOF
gh api graphql --input "$payload" --jq '.data.createDiscussion.discussion.url'
