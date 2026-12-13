#!/bin/bash
# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The PTPatronus Authors

# PTPatronus 监控 Agent 一键安装脚本（Linux，systemd）。
# 用法（由 dashboard 的 Agent 管理页生成，curl | bash）：
#   curl -fsSL <DASHBOARD>/api/v1/monitor/agents/install.sh | \
#     AGENT_ID=1 AGENT_SECRET=xxx DASHBOARD_URL=ws://panel:8088 bash
#
# 环境变量：
#   AGENT_ID      （必填）dashboard 创建 agent 时分配的 ID
#   AGENT_SECRET  （必填）dashboard 创建 agent 时下发的 secret（仅显示一次）
#   DASHBOARD_URL （必填）dashboard 的 WS 地址，如 ws://panel:8088 或 wss://panel.com
#   AGENT_REPO    （可选）GitHub 仓库，默认 gntv456/pt-patronus（fork 时改）
#   AGENT_DOWNLOAD_BASE （可选）自建分发用，下载基址，如 https://example.com/agent；
#                        设了则从 ${AGENT_DOWNLOAD_BASE}/ptpatronus-agent-linux-<arch> 下载，不走 GitHub
#
#   校验值不可省略——取不到或对不上即中止安装（供应链加固）。来源按优先级：
#   AGENT_SHA256        （可选）直接给出本机架构二进制的 sha256（64 位十六进制，大小写均可）
#   AGENT_SHA256_BASE   （可选）自建分发时校验文件所在的目录；不设则与二进制同目录。
#                        先找 ${AGENT_SHA256_BASE}/SHA256SUMS-agent.txt（每个架构一行），
#                        没有再找按架构命名的 ${AGENT_SHA256_BASE}/<二进制名>.sha256
#   都没设              从 GitHub Release 取 SHA256SUMS-agent.txt
#
#   AGENT_INSTALL_TEST_ROOT （自动化测试用）非空时把安装前缀换到该目录，并跳过 root 检查与
#                        systemctl。只影响「写到哪」和「要不要注册服务」，下载与校验照常执行。
#                        不设即为正常安装。
set -e

AGENT_ID="${AGENT_ID:-}"
AGENT_SECRET="${AGENT_SECRET:-}"
DASHBOARD_URL="${DASHBOARD_URL:-}"
AGENT_REPO="${AGENT_REPO:-gntv456/pt-patronus}"
AGENT_DOWNLOAD_BASE="${AGENT_DOWNLOAD_BASE:-}"
AGENT_SHA256_BASE="${AGENT_SHA256_BASE:-}"
AGENT_SHA256="${AGENT_SHA256:-}"
TEST_ROOT="${AGENT_INSTALL_TEST_ROOT:-}"
# 测试模式：所有写操作关进指定目录，不注册服务。设了它也只可能写进该目录本身——
# 普通用户本来就没有 /etc 与 /opt 的写权限，所以跳过 root 检查不扩大任何权限。
if [ -n "$TEST_ROOT" ]; then
  INSTALL_DIR="${TEST_ROOT}/opt/ptpatronus-agent"
  ENV_FILE="${TEST_ROOT}/etc/ptpatronus-agent.env"
  UNIT_DIR="${TEST_ROOT}/etc/systemd/system"
else
  INSTALL_DIR="/opt/ptpatronus-agent"
  ENV_FILE="/etc/ptpatronus-agent.env"
  UNIT_DIR="/etc/systemd/system"
fi
SERVICE="ptpatronus-agent"
SUMS_NAME="SHA256SUMS-agent.txt"

err() { echo "[install] 错误：$*" >&2; exit 1; }

# 统一成小写并去掉空白，再和 sha256sum 的输出比较：十六进制校验值不区分大小写，
# 而 sha256sum 只输出小写，直接比较会把大写写法的正确值判成不通过
# （Windows 的 certutil / Get-FileHash 输出大写，人工把校验值写进校验文件时也常是大写）。
# 不是 64 位十六进制的值原样保留——它随后比较必然不等，不会被当成有效校验值。
norm_sha() { printf '%s' "$1" | tr -d '[:space:]' | tr 'A-F' 'a-f'; }

[ -z "$AGENT_ID" ] && err "缺少 AGENT_ID"
[ -z "$AGENT_SECRET" ] && err "缺少 AGENT_SECRET"
[ -z "$DASHBOARD_URL" ] && err "缺少 DASHBOARD_URL"
if [ -z "$TEST_ROOT" ]; then
  [ "$(id -u)" -ne 0 ] && err "请用 root 运行（需写 systemd unit 到 /etc/systemd/system）"
fi

# 架构映射（仅支持 amd64/arm64）
case "$(uname -m)" in
  x86_64|amd64)  GOARCH=amd64 ;;
  aarch64|arm64) GOARCH=arm64 ;;
  *) err "不支持的架构 $(uname -m)（仅支持 amd64/arm64）" ;;
esac

ASSET="ptpatronus-agent-linux-${GOARCH}"

# 候选下载地址，按顺序尝试，每个源占一行：
#   二进制地址|校验文件地址,标记|校验文件地址,标记…
# 校验文件必须和二进制取自同一个源——否则 GitHub 不通时二进制从镜像下载成功，
# 校验值却取不到，安装照样失败。地址里没有逗号也没有竖线，可以放心当分隔符。
#
# 校验文件有两种，解析方式不同，由标记指明：
#   merged   合并的校验文件 SHA256SUMS-agent.txt（GitHub Release 的产物）。
#            每个架构一行，只按文件名取本机架构那一行。
#   single   按架构单独命名的 <二进制名>.sha256（自建分发常用
#            `sha256sum 文件 > 文件.sha256`）。文件名已经指明了架构，
#            取文件里第一个校验值即可。
checksum_urls() { # $1=一个候选源（上面格式的一行）；逐行输出「校验文件地址,标记」
  case "$1" in
    *"|"*) ;;
    *) return ;; # 没有校验文件地址。不能让二进制地址顶替它
  esac
  local rest="${1#*|}" part
  while [ -n "$rest" ]; do
    part="${rest%%|*}"
    [ -n "$part" ] && printf '%s\n' "$part" # 空字段跳过（连续或尾随的分隔符）
    [ "$rest" = "${rest#*|}" ] && break
    rest="${rest#*|}"
  done
}

# 取本机架构的校验值。kind 是校验文件的类型（merged / single，见上），content 是它的内容。
# 合并文件按文件名取；按架构命名的文件取第一个校验值。
checksum_of() { # $1=类型 $2=校验文件内容
  case "$1" in
    merged) sums_lookup "$2" "$ASSET" ;;
    single) bare_sha "$2" ;;
  esac
}

# 一个候选源的全部下载地址：自建分发只给它一个；否则 GitHub 加两个镜像站。
# 按架构单独命名的校验文件是 AGENT_SHA256_BASE 最初的含义，自建分发按它配置过，
# 不能因为面板升级就失效，所以自建分发两种校验文件都找。
build_sources() {
  if [ -n "$AGENT_DOWNLOAD_BASE" ]; then
    # 自建分发只有一个源。校验文件默认和二进制放在同一个目录，
    # AGENT_SHA256_BASE 可以把它指到别处。
    local base="${AGENT_DOWNLOAD_BASE%/}"
    local sums_base="${AGENT_SHA256_BASE:-$base}"
    echo "${base}/${ASSET}|${sums_base%/}/${SUMS_NAME},merged|${sums_base%/}/${ASSET}.sha256,single"
    return
  fi
  local gh="https://github.com/${AGENT_REPO}/releases/latest/download"
  # GitHub Release 只有合并的校验文件，没有按架构命名的——不列，省一次必然 404 的请求。
  echo "${gh}/${ASSET}|${gh}/${SUMS_NAME},merged"
  # GitHub 不通时的镜像兜底（镜像站把原地址接在域名后面，二进制与校验文件同一前缀）
  echo "https://ghfast.top/${gh}/${ASSET}|https://ghfast.top/${gh}/${SUMS_NAME},merged"
  echo "https://ghproxy.com/${gh}/${ASSET}|https://ghproxy.com/${gh}/${SUMS_NAME},merged"
}

# 从合并的校验文件里取指定文件的那一行。必须严格按文件名匹配：里面每个架构一行，
# 取错行等于用别的架构的校验值去比，校验就形同虚设。所以这里没有「找不到就取第一行」
# 的退路——文件里没有本机架构的条目，就是这份校验文件用不了。
# 兼容 sha256sum 的两种输出（「值␠␠文件名」与二进制模式的「值␠*文件名」）和 CRLF 换行。
# 结果必须是 64 位十六进制，否则视为取不到。
sums_lookup() { # $1=校验文件内容 $2=文件名
  printf '%s\n' "$1" | tr -d '\r' \
    | awk -v f="$2" '{ name = $2; sub(/^\*/, "", name) } name == f { print $1; exit }' \
    | grep -E -x '[0-9a-fA-F]{64}' || true
}

# 从按架构单独命名的校验文件里取校验值：第一个非空行的第一列。可以是
# `sha256sum 文件 > 文件.sha256` 的输出（带文件名），也可以只有值。
# 只用于这种文件——文件名已经指明了架构，不必再看文件里的文件名。
bare_sha() { # $1=校验文件内容
  printf '%s\n' "$1" | tr -d '\r' | awk 'NF { print $1; exit }' \
    | grep -E -x '[0-9a-fA-F]{64}' || true
}

mkdir -p "$INSTALL_DIR"
echo "[install] 下载 agent（linux-${GOARCH}）..."
# 候选源先存进数组再逐个遍历（格式见上，一行里没有空白）。
SOURCES=()
while IFS= read -r line; do [ -n "$line" ] && SOURCES+=("$line"); done < <(build_sources)
# 先下到临时文件、校验通过后再放进安装目录。失败的安装不能动机器上已有的 agent：
# 否则重新执行安装命令时网络不好，会把正在运行的服务对应的二进制删掉；而直接往
# 正在运行的程序文件里写，在 Linux 上会被拒绝（Text file busy），升级中的机器装不了。
TMP_BIN="$(mktemp "$INSTALL_DIR/.agent.tmp.XXXXXX")"
DOWNLOADED=0
for entry in "${SOURCES[@]}"; do
  bin_url="${entry%%|*}"
  if ! curl -fsSL "$bin_url" -o "$TMP_BIN"; then
    echo "[install] 源失败，换下一个：${bin_url}"
    continue
  fi
  # 校验值来源：AGENT_SHA256 > 同源的校验文件（上面列出的顺序）。哪个来源都统一成小写再比较。
  EXPECT_SHA=""
  if [ -n "$AGENT_SHA256" ]; then
    EXPECT_SHA="$(norm_sha "$AGENT_SHA256")"
  else
    while IFS= read -r sums; do
      content="$(curl -fsSL "${sums%,*}" 2>/dev/null || true)"
      EXPECT_SHA="$(checksum_of "${sums#*,}" "$content")"
      [ -n "$EXPECT_SHA" ] && break
    done < <(checksum_urls "$entry")
    EXPECT_SHA="$(norm_sha "$EXPECT_SHA")"
  fi
  if [ -z "$EXPECT_SHA" ]; then
    echo "[install] 该源取不到 ${ASSET} 的校验值，换下一个源：${bin_url}"
    continue
  fi
  GOT_SHA="$(sha256sum "$TMP_BIN" | cut -d' ' -f1)"
  if [ "$GOT_SHA" != "$EXPECT_SHA" ]; then
    echo "[install] 校验不通过（期望 ${EXPECT_SHA}，实际 ${GOT_SHA}），换下一个源：${bin_url}"
    continue
  fi
  DOWNLOADED=1
  break
done
if [ "$DOWNLOADED" != "1" ]; then
  rm -f "$TMP_BIN"
  err "安装失败：没有可用的下载源，或下载内容校验不通过。可手动下载 ${ASSET} 与 ${SUMS_NAME} 核对后，用 AGENT_SHA256=<校验值> 重试"
fi
# 同一目录内改名是原子替换：systemd 拉起服务时不会读到写了一半的文件。
mv -f "$TMP_BIN" "$INSTALL_DIR/agent"
# 755 与此前一致：mktemp 建的文件是 600，不改的话装出来是 711，别的账号读不了这个文件
# （想核对哈希或看版本都做不到）。二进制本来就是公开的，没有藏着掖着的必要。
chmod 755 "$INSTALL_DIR/agent"

# 把后面要写入的两个位置准备好。真实安装时 /etc 与 /etc/systemd/system 本就存在；
# 测试模式下根目录是全新的，这一步让脚本不依赖「目录恰好已经在」。
mkdir -p "$(dirname "$ENV_FILE")" "$UNIT_DIR"

# secret 写独立 env 文件（umask 077 即时 600，避免进 systemd unit 明文被 systemctl show 泄露）
OLD_UMASK=$(umask); umask 077
cat > "$ENV_FILE" <<EOF
DASHBOARD_URL=${DASHBOARD_URL}
AGENT_ID=${AGENT_ID}
AGENT_SECRET=${AGENT_SECRET}
REPORT_INTERVAL=5
EOF
umask "$OLD_UMASK"

# systemd unit（开机自启 + 崩溃自动重启）
cat > "${UNIT_DIR}/${SERVICE}.service" <<EOF
[Unit]
Description=PTPatronus Monitor Agent
After=network-online.target
Wants=network-online.target

[Service]
ExecStart=${INSTALL_DIR}/agent
EnvironmentFile=${ENV_FILE}
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
EOF

# 测试模式不碰系统的 systemd
if [ -z "${AGENT_INSTALL_TEST_ROOT:-}" ]; then
  systemctl daemon-reload
  systemctl enable --now ${SERVICE}
  echo "[install] 完成！agent 已启动并设为开机自启。"
else
  echo "[install] 测试模式：文件已就位，未注册服务。"
fi

cat <<EOF

  查看状态：systemctl status ${SERVICE}
  查看日志：journalctl -u ${SERVICE} -f
  停止/卸载：systemctl disable --now ${SERVICE} && rm -rf ${INSTALL_DIR} ${ENV_FILE} ${UNIT_DIR}/${SERVICE}.service
EOF
