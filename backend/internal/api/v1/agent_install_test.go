// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package v1

// 监控 Agent 一键安装脚本（agent_install.sh）的测试，分两层：
//
//   - 函数层（TestAgentInstallFunc_*）：在 bash 里直接调用脚本中的校验函数。
//     「按文件名取校验值」「候选源行没有分隔符」这类分支，端到端用例碰不全，
//     只有函数层能守住。做法是把主流程的第一条语句换成 return 再 source 整份脚本，
//     TestAgentInstallFunc_LoadedWithoutSideEffects 负责确认这样加载不会执行主流程。
//   - 端到端（TestAgentInstall_*）：真的执行脚本。下载地址指向本地 HTTP 服务，
//     安装前缀指到临时目录，不联网、不写系统目录、不碰 systemd。
//
// 起因：发版产出的是合并的校验文件 SHA256SUMS-agent.txt，而脚本自 2026-08-30（v1.03.22）
// 起去找按架构命名的 <文件>.sha256——发版从来没产出过这种文件（404）。脚本此前没有
// 任何测试，所以从 GitHub 全新安装一直是失败的，2026-12-13 核对文档时才发现。
//
// 两层都只在 Linux 上跑：需要 bash / curl / sha256sum，且路径语义要与被监控机一致。
// CI 的 go test 带 -short，这些用例不识别 -short——它们只用本地回环，不是时序型用例。

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

const (
	installAssetAmd = "ptpatronus-agent-linux-amd64"
	installAssetArm = "ptpatronus-agent-linux-arm64"
	installSumsName = "SHA256SUMS-agent.txt"
	// TestAgentInstall_ReplacesRunningBinary 启动的占位进程只在这个变量设置时才阻塞。
	installBusyEnv = "PTPATRONUS_AGENT_INSTALL_BUSY"
)

// systemAgentPaths 是正常安装（非测试模式）会写的系统位置。
var systemAgentPaths = []string{
	"/opt/ptpatronus-agent/agent",
	"/etc/ptpatronus-agent.env",
	"/etc/systemd/system/ptpatronus-agent.service",
}

// installServer 顶替 GitHub / 镜像站 / 自建分发。content 为空表示该文件不存在（404）。
type installServer struct {
	*httptest.Server
	mu      sync.Mutex
	hits    []string          // 收到的请求路径，按先后顺序
	content map[string]string // 文件名 -> 内容
}

func newInstallServer(t *testing.T) *installServer {
	t.Helper()
	s := &installServer{content: map[string]string{
		installAssetAmd: "fake-agent-amd64\n",
		installAssetArm: "fake-agent-arm64\n",
	}}
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		s.hits = append(s.hits, r.URL.Path)
		body, ok := s.content[filepath.Base(r.URL.Path)]
		s.mu.Unlock()
		if !ok || body == "" {
			http.NotFound(w, nil)
			return
		}
		_, _ = w.Write([]byte(body))
	})
	s.Server = httptest.NewServer(mux)
	t.Cleanup(s.Close)
	return s
}

// sumsOf 按两个二进制当前的内容生成 sha256sum 格式的合并校验文件，amd64 在前。
func (s *installServer) sumsOf() string {
	return s.sumsInOrder(installAssetAmd, installAssetArm)
}

// sumsInOrder 按给定顺序，用各二进制当前的内容生成 sha256sum 格式的合并校验文件。
func (s *installServer) sumsInOrder(names ...string) string {
	var b strings.Builder
	for _, n := range names {
		fmt.Fprintf(&b, "%s  %s\n", sha256Hex(s.content[n]), n)
	}
	return b.String()
}

func (s *installServer) requested() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.hits...)
}

// deadServer 对任何请求都回 404，用来模拟不可达的源。
func deadServer(t *testing.T) *httptest.Server {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.NotFound(w, nil)
	}))
	t.Cleanup(s.Close)
	return s
}

func sha256Hex(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

// localAssetName 是本机架构对应的二进制名。
func localAssetName() string {
	if runtime.GOARCH == "arm64" {
		return installAssetArm
	}
	return installAssetAmd
}

// otherAssetName 是另一个架构的二进制名。
func otherAssetName() string {
	if runtime.GOARCH == "arm64" {
		return installAssetAmd
	}
	return installAssetArm
}

// installEnv 是执行脚本时用的环境变量：只保留查找命令要用的 PATH，其余由调用方给出。
// 不把宿主机的整个环境传进去——开发机上恰好导出了 AGENT_* 变量时，用例的行为会被改变。
func installEnv(extra ...string) []string {
	return append([]string{"PATH=" + os.Getenv("PATH")}, extra...)
}

func needTools(t *testing.T, tools ...string) {
	t.Helper()
	if runtime.GOOS != "linux" {
		t.Skip("安装脚本面向 Linux：需要 bash / curl / sha256sum 与一致的路径语义")
	}
	for _, tool := range tools {
		if _, err := exec.LookPath(tool); err != nil {
			// 在 Linux 上缺命令是失败，不是跳过：跳过会让整套用例静默消失，CI 照样是绿的。
			t.Fatalf("这个 Linux 环境缺少 %s，用例无法执行", tool)
		}
	}
}

func needInstallDeps(t *testing.T) {
	t.Helper()
	needTools(t, "bash", "curl", "sha256sum")
}

// installMainMark 是脚本主流程的第一条语句。它之前只有变量默认值、输入校验和函数定义，
// 没有任何写操作——所以「在它之前返回」得到的就只有定义和校验。
const installMainMark = `mkdir -p "$INSTALL_DIR"`

// installDefsOnly 返回「加载定义用」的脚本：把主流程的第一条语句换成 return。
//
// 标记在脚本里必须恰好出现一次，否则无法确定返回的位置，直接让测试失败。
// 调用方要带上必填参数和测试模式——脚本在定义完函数之前就检查它们，缺了会直接退出。
func installDefsOnly(t *testing.T) string {
	t.Helper()
	if n := strings.Count(agentInstallScript, installMainMark); n != 1 {
		t.Fatalf("主流程标记 %q 在脚本里出现了 %d 次，应当恰好 1 次", installMainMark, n)
	}
	at := strings.Index(agentInstallScript, installMainMark)
	return agentInstallScript[:at] + "return 0" + agentInstallScript[at+len(installMainMark):]
}

// installTestEnv 是在测试里加载脚本时用的环境：三个必填参数，加测试模式。
func installTestEnv(root string) []string {
	return installEnv("AGENT_ID=7", "AGENT_SECRET=x", "DASHBOARD_URL=ws://x",
		"AGENT_INSTALL_TEST_ROOT="+root)
}

// bashWithDefs 在一个 bash 进程里先 source defs、再执行 code。args 是 code 的 $1 $2 …
// 只取 stdout，进程以 0 退出，不管 code 的退出码。
func bashWithDefs(t *testing.T, defs, code string, args ...string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "defs.sh")
	if err := os.WriteFile(path, []byte(defs), 0o600); err != nil {
		t.Fatal(err)
	}
	shell := `source "$1" && shift; set +e; ` + code + `; exit 0`
	cmd := exec.Command("bash", append([]string{"-c", shell, "call-func", path}, args...)...)
	cmd.Env = installTestEnv(filepath.Join(t.TempDir(), "root"))
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("执行 %s 失败: %v", code, err)
	}
	return string(out)
}

// callFunc 加载脚本的定义后调用其中的一个函数。code 是调用语句，args 是它的 $1 $2 …
// 只取 stdout：函数以非零退出是正常情况（取不到校验值），不关心。
func callFunc(t *testing.T, code string, args ...string) string {
	t.Helper()
	needTools(t, "bash", "awk", "grep", "tr")
	return bashWithDefs(t, installDefsOnly(t), code, args...)
}

// TestAgentInstallFunc_LoadedWithoutSideEffects 防止函数层变成空壳。
//
// 函数层的用例都是「加载脚本的定义、再调用一个函数」。如果加载的方式失效了——比如
// 有人把一句写操作挪到了标记前面、或者标记改了字——用例可能「通过」却什么都没测。
// 这里确认两件事：加载不执行主流程；函数被调用时真的被执行。
func TestAgentInstallFunc_LoadedWithoutSideEffects(t *testing.T) {
	needTools(t, "bash")
	defs := installDefsOnly(t)

	root := t.TempDir()
	path := filepath.Join(root, "defs.sh")
	if err := os.WriteFile(path, []byte(defs), 0o600); err != nil {
		t.Fatal(err)
	}
	installRoot := filepath.Join(root, "install")

	// 加载之后安装目录必须不存在：主流程的第一条语句就是创建它。
	out, err := bashLoad(t, path, installRoot, `echo "加载完成"`)
	if err != nil {
		t.Fatalf("加载脚本的定义失败: %v\n%s", err, out)
	}
	if !strings.Contains(out, "加载完成") {
		t.Errorf("加载没有走到 return:\n%s", out)
	}
	if _, statErr := os.Stat(installRoot); !os.IsNotExist(statErr) {
		t.Errorf("加载脚本的定义时创建了安装目录：主流程被执行了")
	}

	// 函数被调用时真的被执行。err 行为确定：把收到的文字打到 stderr，以 1 退出。
	out, err = bashLoad(t, path, installRoot, `err "试金石"; echo "不应执行到这里"`)
	ee := (*exec.ExitError)(nil)
	if !errors.As(err, &ee) || ee.ExitCode() != 1 {
		t.Errorf("调用 err 应以 1 退出，实际 err=%v：定义没有被真正执行\n%s", err, out)
	}
	if !strings.Contains(out, "试金石") || strings.Contains(out, "不应执行到这里") {
		t.Errorf("err 的行为不对:\n%s", out)
	}
}

// bashLoad 在一个 bash 进程里 source path，然后执行 code。返回合并的输出与 bash 的退出状态。
func bashLoad(t *testing.T, path, installRoot, code string) (string, error) {
	t.Helper()
	cmd := exec.Command("bash", "-c", `source "$1"; set +e; `+code, "load", path)
	cmd.Env = installTestEnv(installRoot)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

type installRun struct {
	out  string
	code int
	root string
}

// installed 返回装下来的二进制内容；没装则为空串。
func (r installRun) installed() string {
	b, err := os.ReadFile(filepath.Join(r.root, "opt/ptpatronus-agent/agent"))
	if err != nil {
		return ""
	}
	return string(b)
}

// installDirEntries 返回安装目录里的文件名。
func (r installRun) installDirEntries(t *testing.T) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(r.root, "opt/ptpatronus-agent"))
	if err != nil {
		return nil
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}

// snapshotSystemAgentFiles 记录系统位置上的 agent 文件当前的状态（不存在，或存在时的
// 大小、权限、修改时间），用来确认测试模式没有写到系统目录。
func snapshotSystemAgentFiles(t *testing.T) map[string]string {
	t.Helper()
	got := map[string]string{}
	for _, p := range systemAgentPaths {
		st, err := os.Stat(p)
		switch {
		case os.IsNotExist(err):
			got[p] = "不存在"
		case err != nil:
			t.Fatalf("无法读取 %s: %v", p, err)
		default:
			got[p] = fmt.Sprintf("size=%d mode=%v mtime=%d", st.Size(), st.Mode(), st.ModTime().UnixNano())
		}
	}
	return got
}

// runInstall 执行脚本，三个必填参数已带好。script 允许调用方先对脚本文本做替换
// （用于把各域名指向本地）。
func runInstall(t *testing.T, script string, env ...string) installRun {
	t.Helper()
	return runInstallWith(t, nil, script, env...)
}

// runInstallWith 同 runInstall；prep 在执行之前先执行，用来在安装前缀里预置文件。
func runInstallWith(t *testing.T, prep func(root string), script string, env ...string) installRun {
	t.Helper()
	before := snapshotSystemAgentFiles(t)
	t.Cleanup(func() {
		t.Helper()
		if after := snapshotSystemAgentFiles(t); !maps.Equal(before, after) {
			t.Errorf("测试模式下脚本写到了系统目录：\n之前 %v\n之后 %v", before, after)
		}
	})

	root := t.TempDir()
	// PATH 最前面放一个会留痕的假 systemctl。测试模式下脚本不该调用它；
	// 一旦被调用，下面的断言能发现「测试模式没有真正隔离 systemd」。
	binDir := filepath.Join(root, "fakebin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(root, "systemctl-was-called")
	fake := "#!/bin/sh\ntouch \"" + marker + "\"\nexit 0\n"
	if err := os.WriteFile(filepath.Join(binDir, "systemctl"), []byte(fake), 0o755); err != nil {
		t.Fatal(err)
	}
	scriptPath := filepath.Join(root, "agent_install.sh")
	if err := os.WriteFile(scriptPath, []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	if prep != nil {
		prep(root)
	}

	cmd := exec.Command("bash", scriptPath)
	cmd.Env = installEnv(append([]string{
		"AGENT_ID=7", "AGENT_SECRET=test-secret", "DASHBOARD_URL=ws://panel:8088",
		"AGENT_INSTALL_TEST_ROOT=" + root,
		"PATH=" + binDir + string(os.PathListSeparator) + os.Getenv("PATH"),
	}, env...)...)
	out, err := cmd.CombinedOutput()
	r := installRun{out: string(out), root: root}
	if err != nil {
		ee, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatalf("执行脚本失败: %v\n%s", err, out)
		}
		r.code = ee.ExitCode()
	}
	if _, statErr := os.Stat(marker); statErr == nil {
		t.Errorf("脚本调用了 systemctl：测试模式必须跳过服务注册\n%s", out)
	}
	return r
}

// expectRejected 断言一次失败的安装：非零退出，安装目录里什么都没留下。
func expectRejected(t *testing.T, r installRun, why string) {
	t.Helper()
	if r.code == 0 {
		t.Fatalf("%s：必须失败，实际成功了\n%s", why, r.out)
	}
	if got := r.installed(); got != "" {
		t.Errorf("%s：失败后不应留下二进制，实际留下了 %q", why, got)
	}
	if names := r.installDirEntries(t); len(names) > 0 {
		t.Errorf("%s：失败后安装目录应是空的，实际有 %v", why, names)
	}
}

// expectInstalled 断言一次成功的安装：装下的是 want，安装目录里只有 agent 一个文件，
// 它的权限是 755。
func expectInstalled(t *testing.T, r installRun, why, want string) {
	t.Helper()
	if r.code != 0 {
		t.Fatalf("%s：应安装成功，exit=%d\n%s", why, r.code, r.out)
	}
	path := filepath.Join(r.root, "opt/ptpatronus-agent/agent")
	if got := r.installed(); got != want {
		t.Errorf("%s：安装的二进制内容不对\n got  %q\n want %q", why, got, want)
	}
	if names := r.installDirEntries(t); len(names) != 1 || names[0] != "agent" {
		t.Errorf("%s：安装目录里应只有 agent，实际有 %v", why, names)
	}
	// 755：mktemp 建出来的文件是 600，不改权限的话别的账号读不了这个文件。
	// 只看权限位（低 9 位），umask 不影响显式 chmod 的结果。
	if st, err := os.Stat(path); err == nil && st.Mode().Perm() != 0o755 {
		t.Errorf("%s：agent 的权限应是 755，实际 %o", why, st.Mode().Perm())
	}
}

// ---- 函数层 ----

// TestAgentInstallFunc_SumsLookup 合并的校验文件必须按文件名取对应的那一行。
func TestAgentInstallFunc_SumsLookup(t *testing.T) {
	amd := strings.Repeat("a", 64)
	arm := strings.Repeat("b", 64)
	merged := fmt.Sprintf("%s  %s\n%s  %s\n", amd, installAssetAmd, arm, installAssetArm)
	cases := []struct {
		name string
		sums string
		file string
		want string
	}{
		{"按文件名取第一行", merged, installAssetAmd, amd},
		{"按文件名取第二行", merged, installAssetArm, arm},
		{"二进制模式的星号", amd + " *" + installAssetAmd + "\n", installAssetAmd, amd},
		{"CRLF 换行", amd + "  " + installAssetAmd + "\r\n", installAssetAmd, amd},
		{"大写十六进制", strings.ToUpper(amd) + "  " + installAssetAmd + "\n", installAssetAmd, strings.ToUpper(amd)},
		{"位数少一位", strings.Repeat("a", 63) + "  " + installAssetAmd, installAssetAmd, ""},
		{"位数多一位", amd + "a  " + installAssetAmd, installAssetAmd, ""},
		{"只有文件名", installAssetAmd, installAssetAmd, ""},
		{"HTML 报错页", "<html>404 Not Found</html>", installAssetAmd, ""},
		{"空内容", "", installAssetAmd, ""},
		{"文件名只是前缀相同", amd + "  " + installAssetAmd + ".bak", installAssetAmd, ""},
		{"要找的架构不在文件里", merged, "ptpatronus-agent-linux-riscv64", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := callFunc(t, `sums_lookup "$1" "$2"`, tc.sums, tc.file)
			if want := outLine(tc.want); got != want {
				t.Errorf("sums_lookup 结果不对\n got  %q\nwant %q", got, want)
			}
		})
	}
}

// TestAgentInstallFunc_BareSha 单值校验文件：第一个非空行的第一列是校验值就取它。
func TestAgentInstallFunc_BareSha(t *testing.T) {
	amd := strings.Repeat("a", 64)
	cases := []struct {
		name string
		sums string
		want string
	}{
		{"带文件名", amd + "  " + installAssetAmd + "\n", amd},
		{"只有值", amd, amd},
		{"CRLF 与前导空行", "\n" + amd + "  " + installAssetAmd + "\r\n", amd},
		{"位数不对", amd + "a", ""},
		{"HTML 报错页", "<html>404</html>", ""},
		{"空内容", "", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := callFunc(t, `bare_sha "$1"`, tc.sums)
			if want := outLine(tc.want); got != want {
				t.Errorf("bare_sha 结果不对\n got  %q\nwant %q", got, want)
			}
		})
	}
}

// TestAgentInstallFunc_ChecksumUrls 候选源行里的校验文件地址按顺序取出；
// 行里没有分隔符时不能把二进制地址当成校验文件的地址。
func TestAgentInstallFunc_ChecksumUrls(t *testing.T) {
	cases := []struct {
		name string
		line string
		want string
	}{
		{"一个校验地址", "bin|u1", "u1\n"},
		{"两个校验地址", "bin|u1|u2", "u1\nu2\n"},
		{"没有校验地址", "bin", ""},
		{"尾随分隔符", "bin|u1|", "u1\n"},
		{"两个连续分隔符", "bin|u1||u2", "u1\nu2\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := callFunc(t, `checksum_urls "$1"`, tc.line); got != tc.want {
				t.Errorf("checksum_urls 结果不对\n got  %q\nwant %q", got, tc.want)
			}
		})
	}
}

// TestAgentInstallFunc_NormSha 校验值统一成小写并去掉空白。
func TestAgentInstallFunc_NormSha(t *testing.T) {
	lower := strings.Repeat("a", 64)
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"大写转小写", strings.ToUpper(lower), lower},
		{"去首尾空白", " " + lower + " ", lower},
		{"去中间换行", lower[:40] + "\n" + lower[40:], lower},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// norm_sha 用 printf '%s' 输出，不带换行。
			if got := callFunc(t, `norm_sha "$1"`, tc.in); got != tc.want {
				t.Errorf("norm_sha 结果不对\n got  %q\nwant %q", got, tc.want)
			}
		})
	}
}

// TestAgentInstallFunc_BuildSources 候选源的列表：校验文件的地址必须和二进制同源；
// GitHub Release 只有合并的校验文件，自建分发两种都给。
func TestAgentInstallFunc_BuildSources(t *testing.T) {
	const gh = "https://github.com/gntv456/pt-patronus/releases/latest/download"
	cases := []struct {
		name     string
		base     string
		sumsBase string
		want     []string
	}{
		{"默认：GitHub 加两个镜像", "", "", []string{
			gh + "/x|" + gh + "/" + installSumsName + ",merged",
			"https://ghfast.top/" + gh + "/x|https://ghfast.top/" + gh + "/" + installSumsName + ",merged",
			"https://ghproxy.com/" + gh + "/x|https://ghproxy.com/" + gh + "/" + installSumsName + ",merged",
		}},
		{"自建分发：目录带尾随斜杠", "https://example.com/agent/", "", []string{
			"https://example.com/agent/x|https://example.com/agent/" + installSumsName + ",merged" +
				"|https://example.com/agent/x.sha256,single",
		}},
		{"自建分发：校验文件在别的目录", "https://example.com/bin", "https://example.com/sums/", []string{
			"https://example.com/bin/x|https://example.com/sums/" + installSumsName + ",merged" +
				"|https://example.com/sums/x.sha256,single",
		}},
	}
	const call = `ASSET=x AGENT_REPO=gntv456/pt-patronus AGENT_DOWNLOAD_BASE="$1" AGENT_SHA256_BASE="$2" build_sources`
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := strings.Split(strings.TrimSuffix(callFunc(t, call, tc.base, tc.sumsBase), "\n"), "\n")
			if strings.Join(got, "\n") != strings.Join(tc.want, "\n") {
				t.Errorf("build_sources 结果不对\n got  %q\nwant %q", got, tc.want)
			}
		})
	}
}

// outLine 是 callFunc 对「输出一行」的函数应有的返回：空结果就是空串。
func outLine(s string) string {
	if s == "" {
		return ""
	}
	return s + "\n"
}

// ---- 端到端 ----

// TestAgentInstall_MergedSumsFile 主路径：从合并的校验文件取本机架构的校验值并安装成功。
// 这是此前一直失败的那条路径。本机架构不在第一行的情况也必须过——
// 一个「不看文件名、直接取第一行」的错误实现只能通过前一种。
func TestAgentInstall_MergedSumsFile(t *testing.T) {
	for name, order := range map[string][]string{
		"本机架构在第一行":  {localAssetName(), otherAssetName()},
		"本机架构不在第一行": {otherAssetName(), localAssetName()},
	} {
		t.Run(name, func(t *testing.T) {
			needInstallDeps(t)
			s := newInstallServer(t)
			s.content[installSumsName] = s.sumsInOrder(order...)

			r := runInstall(t, agentInstallScript, "AGENT_DOWNLOAD_BASE="+s.URL)
			expectInstalled(t, r, "合并的校验文件", s.content[localAssetName()])

			env, err := os.ReadFile(filepath.Join(r.root, "etc/ptpatronus-agent.env"))
			if err != nil {
				t.Fatalf("未写入 env 文件: %v", err)
			}
			for _, kv := range []string{"AGENT_ID=7", "AGENT_SECRET=test-secret", "DASHBOARD_URL=ws://panel:8088"} {
				if !strings.Contains(string(env), kv) {
					t.Errorf("env 文件缺少 %q:\n%s", kv, env)
				}
			}
			unit, err := os.ReadFile(filepath.Join(r.root, "etc/systemd/system/ptpatronus-agent.service"))
			if err != nil {
				t.Fatalf("未写入 systemd unit: %v", err)
			}
			for _, want := range []string{"ExecStart=", "Restart=always", "EnvironmentFile="} {
				if !strings.Contains(string(unit), want) {
					t.Errorf("systemd unit 缺少 %q:\n%s", want, unit)
				}
			}
		})
	}
}

// upperHex 把 sha256sum 格式的校验文件里的校验值转成大写，文件名不动。
func upperHex(sums string) string {
	lines := strings.Split(sums, "\n")
	for i, line := range lines {
		if fields := strings.Fields(line); len(fields) >= 2 {
			lines[i] = strings.ToUpper(fields[0]) + "  " + fields[len(fields)-1]
		}
	}
	return strings.Join(lines, "\n")
}

// TestAgentInstall_UppercaseSums 校验值是十六进制，不区分大小写：校验文件和 AGENT_SHA256
// 里写成大写都要能装（Windows 的 certutil / Get-FileHash 输出大写）。
func TestAgentInstall_UppercaseSums(t *testing.T) {
	needInstallDeps(t)
	s := newInstallServer(t)
	s.content[installSumsName] = upperHex(s.sumsOf())
	want := s.content[localAssetName()]

	r := runInstall(t, agentInstallScript, "AGENT_DOWNLOAD_BASE="+s.URL)
	expectInstalled(t, r, "校验文件里是大写", want)

	r = runInstall(t, agentInstallScript,
		"AGENT_DOWNLOAD_BASE="+s.URL, "AGENT_SHA256="+strings.ToUpper(sha256Hex(want)))
	expectInstalled(t, r, "AGENT_SHA256 是大写", want)
}

// TestAgentInstall_ChecksumMismatchRejects 二进制与校验文件对不上时必须拒绝，且不留残留。
func TestAgentInstall_ChecksumMismatchRejects(t *testing.T) {
	needInstallDeps(t)
	s := newInstallServer(t)
	s.content[installSumsName] = s.sumsOf()
	// 校验文件生成之后再把二进制换掉：模拟下载源被篡改。
	s.content[installAssetAmd] = "tampered amd64 binary\n"
	s.content[installAssetArm] = "tampered arm64 binary\n"

	r := runInstall(t, agentInstallScript, "AGENT_DOWNLOAD_BASE="+s.URL)
	expectRejected(t, r, "二进制与校验文件不符")
	if !strings.Contains(r.out, "校验不通过") {
		t.Errorf("应说明是校验不通过:\n%s", r.out)
	}
}

// TestAgentInstall_OtherArchLineIsNotUsed 合并的校验文件里只有另一个架构的条目时必须拒绝，
// 而且要按真实原因拒绝：这个源没有本机架构的校验值。不能去拿另一行的值来比——
// 那样报的是「校验不通过」，用户会以为下载被篡改了。
func TestAgentInstall_OtherArchLineIsNotUsed(t *testing.T) {
	needInstallDeps(t)
	s := newInstallServer(t)
	s.content[installSumsName] = s.sumsInOrder(otherAssetName())

	r := runInstall(t, agentInstallScript, "AGENT_DOWNLOAD_BASE="+s.URL)
	expectRejected(t, r, "本机架构的校验值缺失")
	if !strings.Contains(r.out, "该源取不到 "+localAssetName()+" 的校验值") {
		t.Errorf("应说明是取不到本机架构的校验值:\n%s", r.out)
	}
	// 「校验不通过（期望 … 实际 …）」是拿一个值去比过之后才会有的输出。最后那句汇总
	// 报错里也有「校验不通过」四个字（两种原因并列的固定提示），所以只认带期望值的那种。
	if strings.Contains(r.out, "校验不通过（期望") {
		t.Errorf("不能拿别的架构的校验值来比（会误报成校验不通过）:\n%s", r.out)
	}
}

// TestAgentInstall_NoSumsNoInstall 取不到校验文件就拒绝安装：404 页面不能被当成校验值。
func TestAgentInstall_NoSumsNoInstall(t *testing.T) {
	needInstallDeps(t)
	s := newInstallServer(t) // 没有任何校验文件

	r := runInstall(t, agentInstallScript, "AGENT_DOWNLOAD_BASE="+s.URL)
	expectRejected(t, r, "没有校验文件")
}

// TestAgentInstall_BadSumsRejected 校验文件内容不是合法的 sha256sum 格式时拒绝。
func TestAgentInstall_BadSumsRejected(t *testing.T) {
	for name, sums := range map[string]string{
		"HTML 报错页": "<html><body>404 Not Found</body></html>",
		"校验值位数不对":  strings.Repeat("a", 63) + "  " + installAssetAmd + "\n",
		"只有文件名":    installAssetAmd + "\n",
		"空文件":      "\n",
	} {
		t.Run(name, func(t *testing.T) {
			needInstallDeps(t)
			s := newInstallServer(t)
			s.content[installSumsName] = sums
			r := runInstall(t, agentInstallScript, "AGENT_DOWNLOAD_BASE="+s.URL)
			expectRejected(t, r, "校验文件格式不合法")
		})
	}
}

// TestAgentInstall_ExplicitChecksum 没有校验文件时，AGENT_SHA256 显式给出校验值可以装；
// 给错则拒绝，且不会因为给了显式校验值就跳过比较。
func TestAgentInstall_ExplicitChecksum(t *testing.T) {
	needInstallDeps(t)
	s := newInstallServer(t) // 没有校验文件
	want := s.content[localAssetName()]

	ok := runInstall(t, agentInstallScript, "AGENT_DOWNLOAD_BASE="+s.URL, "AGENT_SHA256="+sha256Hex(want))
	expectInstalled(t, ok, "显式给出正确校验值", want)

	bad := runInstall(t, agentInstallScript, "AGENT_DOWNLOAD_BASE="+s.URL, "AGENT_SHA256="+strings.Repeat("0", 64))
	expectRejected(t, bad, "显式给出的校验值不对")
}

// TestAgentInstall_SumsFromSeparateBase 自建分发：二进制与校验文件可以在不同目录。
func TestAgentInstall_SumsFromSeparateBase(t *testing.T) {
	needInstallDeps(t)
	s := newInstallServer(t)
	s.content[installSumsName] = s.sumsOf()

	r := runInstall(t, agentInstallScript,
		"AGENT_DOWNLOAD_BASE="+s.URL+"/bin", "AGENT_SHA256_BASE="+s.URL+"/sums")
	expectInstalled(t, r, "从 AGENT_SHA256_BASE 取校验文件", s.content[localAssetName()])
}

// TestAgentInstall_PerArchShaFile 自建分发常见的形式：`sha256sum 文件 > 文件.sha256`，
// 每个架构一个文件。合并的校验文件不存在时用它。
func TestAgentInstall_PerArchShaFile(t *testing.T) {
	want := ""
	for name, content := range map[string]func(name, sha string) string{
		"带文件名": func(name, sha string) string { return sha + "  " + name + "\n" },
		"只有值":  func(_, sha string) string { return sha },
	} {
		t.Run(name, func(t *testing.T) {
			needInstallDeps(t)
			s := newInstallServer(t)
			local := localAssetName()
			want = s.content[local]
			s.content[local+".sha256"] = content(local, sha256Hex(want))

			r := runInstall(t, agentInstallScript, "AGENT_DOWNLOAD_BASE="+s.URL)
			expectInstalled(t, r, "按架构命名的校验文件", want)
		})
	}
}

// TestAgentInstall_MergedSumsWins 合并的校验文件和按架构命名的校验文件都在时，
// 以前者为准；后者即使内容不对也不该让安装失败或被采用。
func TestAgentInstall_MergedSumsWins(t *testing.T) {
	needInstallDeps(t)
	s := newInstallServer(t)
	s.content[installSumsName] = s.sumsOf()
	want := s.content[localAssetName()]
	s.content[localAssetName()+".sha256"] = strings.Repeat("0", 64) + "\n"

	r := runInstall(t, agentInstallScript, "AGENT_DOWNLOAD_BASE="+s.URL)
	expectInstalled(t, r, "合并的校验文件优先", want)
}

// pointSourcesAt 把脚本里的三个下载域名换成本地地址，脚本本身一个字都不用为测试改。
// 脚本的地址形如 https://ghfast.top/https://github.com/<repo>/...：镜像站把原地址接在
// 自己域名后面。替换之后按路径前缀就能分辨请求打到了哪个「源」。
// 替换不完整时直接让测试失败，免得用例悄悄去访问真实的网络。
func pointSourcesAt(t *testing.T, script, github, ghfast, ghproxy string) string {
	t.Helper()
	for from, to := range map[string]string{
		"https://ghfast.top/":  ghfast,
		"https://ghproxy.com/": ghproxy,
		"https://github.com/":  github,
	} {
		if !strings.Contains(script, from) {
			t.Fatalf("脚本里找不到 %s，下载源的写法可能变了，这个用例的替换需要跟着改", from)
		}
		script = strings.ReplaceAll(script, from, to)
	}
	if strings.Contains(script, "https://github.com") || strings.Contains(script, "ghfast.top") ||
		strings.Contains(script, "ghproxy.com") {
		t.Fatalf("替换后脚本里仍有真实的下载域名:\n%s", script)
	}
	return script
}

// TestAgentInstall_InstallsFromGitHub 默认路径：GitHub 可用时直接从它装上，两个镜像站都不碰。
// 这是用户照着面板的命令做时真正走的那条路。
func TestAgentInstall_InstallsFromGitHub(t *testing.T) {
	needInstallDeps(t)
	s := newInstallServer(t)
	s.content[installSumsName] = s.sumsOf()
	mirror := newInstallServer(t) // 两个镜像站都指向它：只要被请求过就会留下记录

	script := pointSourcesAt(t, agentInstallScript, s.URL+"/github/", mirror.URL+"/mirror/", mirror.URL+"/mirror/")

	r := runInstall(t, script)
	expectInstalled(t, r, "从 GitHub 安装", s.content[localAssetName()])

	if hits := mirror.requested(); len(hits) > 0 {
		t.Errorf("GitHub 可用时不应请求镜像站，实际请求了：%v", hits)
	}
	var bin, sums bool
	for _, h := range s.requested() {
		if !strings.HasPrefix(h, "/github/") {
			t.Errorf("有不经过 GitHub 前缀的请求：%s", h)
			continue
		}
		switch filepath.Base(h) {
		case installSumsName:
			sums = true
		case installAssetAmd, installAssetArm:
			bin = true
		case localAssetName() + ".sha256":
			t.Errorf("GitHub Release 没有按架构命名的校验文件，脚本不该去找它：%s", h)
		}
	}
	if !bin || !sums {
		t.Errorf("二进制与校验文件都应取自 GitHub（二进制=%v 校验文件=%v），请求：\n%s",
			bin, sums, strings.Join(s.requested(), "\n"))
	}
}

// TestAgentInstall_FallsBackToMirror GitHub 整体不可达时退到镜像站，且二进制与校验文件
// 取自同一个镜像。
func TestAgentInstall_FallsBackToMirror(t *testing.T) {
	needInstallDeps(t)
	s := newInstallServer(t)
	s.content[installSumsName] = s.sumsOf()
	githubDead := deadServer(t)

	script := pointSourcesAt(t, agentInstallScript, githubDead.URL+"/", s.URL+"/mirror/", s.URL+"/second-mirror/")

	r := runInstall(t, script)
	expectInstalled(t, r, "GitHub 不可达时退到镜像", s.content[localAssetName()])
	var bin, sums bool
	for _, h := range s.requested() {
		if !strings.HasPrefix(h, "/mirror/") {
			continue
		}
		switch filepath.Base(h) {
		case installSumsName:
			sums = true
		case installAssetAmd, installAssetArm:
			bin = true
		}
	}
	if !bin || !sums {
		t.Errorf("二进制与校验文件都应取自同一个镜像（二进制=%v 校验文件=%v），请求：\n%s",
			bin, sums, strings.Join(s.requested(), "\n"))
	}
	for _, h := range s.requested() {
		if strings.HasPrefix(h, "/second-mirror/") {
			t.Errorf("第一个镜像可用时不应再试第二个镜像，请求：\n%s", strings.Join(s.requested(), "\n"))
		}
	}
}

// TestAgentInstall_MirrorIsSkippedWhenItsSumsCannotBeTrusted 一个源的校验文件取不到、
// 或与它的二进制对不上时，整个源作废、换下一个——不能留在这个源上找别的源要校验值。
func TestAgentInstall_MirrorIsSkippedWhenItsSumsCannotBeTrusted(t *testing.T) {
	for name, setup := range map[string]func(t *testing.T, first *installServer){
		"镜像没有校验文件": func(*testing.T, *installServer) {},
		"镜像的校验文件与它的二进制对不上": func(t *testing.T, first *installServer) {
			first.content[installSumsName] = strings.Repeat("0", 64) + "  " + localAssetName() + "\n"
		},
	} {
		t.Run(name, func(t *testing.T) {
			needInstallDeps(t)
			first := newInstallServer(t) // 第一个「镜像」：二进制能下，校验值用不了
			first.content[installAssetAmd] = "first mirror's amd64 binary\n"
			first.content[installAssetArm] = "first mirror's arm64 binary\n"
			setup(t, first)
			second := newInstallServer(t) // 第二个「镜像」：完整
			second.content[installSumsName] = second.sumsOf()
			want := second.content[localAssetName()]
			githubDead := deadServer(t)

			script := pointSourcesAt(t, agentInstallScript, githubDead.URL+"/", first.URL+"/", second.URL+"/")

			r := runInstall(t, script)
			expectInstalled(t, r, name, want)
			if hits := second.requested(); len(hits) == 0 {
				t.Errorf("第一个镜像的校验值用不了时应换到第二个镜像，请求：\n%s", strings.Join(first.requested(), "\n"))
			}
		})
	}
}

// TestAgentInstall_AllSourcesDead 所有源都不可达时失败，且不留残留。
func TestAgentInstall_AllSourcesDead(t *testing.T) {
	needInstallDeps(t)
	dead := deadServer(t)

	r := runInstall(t, agentInstallScript, "AGENT_DOWNLOAD_BASE="+dead.URL)
	expectRejected(t, r, "所有源都不可达")
	if !strings.Contains(r.out, "AGENT_SHA256") {
		t.Errorf("失败时应提示可以用 AGENT_SHA256 重试:\n%s", r.out)
	}
}

// TestAgentInstall_FailureKeepsExistingBinary 安装失败不能动机器上已有的 agent：
// 用户重跑安装命令时网络不好，正在用的服务文件不能被删掉或改坏。
func TestAgentInstall_FailureKeepsExistingBinary(t *testing.T) {
	needInstallDeps(t)
	const existing = "the agent that is already installed\n"
	dead := deadServer(t)

	r := runInstallWith(t, func(root string) {
		dir := filepath.Join(root, "opt/ptpatronus-agent")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "agent"), []byte(existing), 0o755); err != nil {
			t.Fatal(err)
		}
	}, agentInstallScript, "AGENT_DOWNLOAD_BASE="+dead.URL)

	if r.code == 0 {
		t.Fatalf("所有源都不可达时必须失败，实际成功了\n%s", r.out)
	}
	if got := r.installed(); got != existing {
		t.Errorf("安装失败后已有的 agent 被改动了\n got  %q\nwant %q", got, existing)
	}
	if names := r.installDirEntries(t); len(names) != 1 || names[0] != "agent" {
		t.Errorf("安装失败后不应留下临时文件，安装目录里有 %v", names)
	}
}

// TestAgentInstallBusyProcess 不是测试：TestAgentInstall_ReplacesRunningBinary 把测试程序
// 自己复制到 agent 的位置，并以这个用例为入口让副本持续运行，从而占住那个文件。
func TestAgentInstallBusyProcess(t *testing.T) {
	if os.Getenv(installBusyEnv) != "1" {
		t.Skip("只作为占位进程的入口")
	}
	time.Sleep(10 * time.Minute)
}

// TestAgentInstall_ReplacesRunningBinary 机器上已有 agent 在运行时也要能装。Linux 不允许
// 往正在运行的程序文件里写（Text file busy），所以必须先下到别的文件、校验通过后再替换；
// 替换后正在运行的旧进程不受影响，下次启动才是新版本。
func TestAgentInstall_ReplacesRunningBinary(t *testing.T) {
	needInstallDeps(t)
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("取不到测试程序自己的路径: %v", err)
	}
	body, err := os.ReadFile(exe)
	if err != nil {
		t.Fatalf("读不了测试程序: %v", err)
	}
	s := newInstallServer(t)
	s.content[installSumsName] = s.sumsOf()
	want := s.content[localAssetName()]

	var running *exec.Cmd
	exited := make(chan error, 1)
	r := runInstallWith(t, func(root string) {
		old := filepath.Join(root, "opt/ptpatronus-agent/agent")
		if err := os.MkdirAll(filepath.Dir(old), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(old, body, 0o755); err != nil {
			t.Fatal(err)
		}
		running = exec.Command(old, "-test.run=^TestAgentInstallBusyProcess$", "-test.timeout=0")
		running.Env = installEnv(installBusyEnv + "=1")
		running.Dir = root
		if err := running.Start(); err != nil {
			t.Fatalf("无法启动占位进程: %v", err)
		}
		t.Cleanup(func() {
			_ = running.Process.Kill()
			<-exited
		})
		go func() { exited <- running.Wait() }()

		// 等内核开始拒绝写入这个文件：前提成立了，后面的断言才有意义。
		deadline := time.Now().Add(15 * time.Second)
		for {
			f, openErr := os.OpenFile(old, os.O_WRONLY, 0)
			if openErr != nil {
				if !strings.Contains(openErr.Error(), "text file busy") {
					t.Skipf("这个环境里文件被占用时不是以 Text file busy 拒绝写入: %v", openErr)
				}
				break
			}
			_ = f.Close()
			if time.Now().After(deadline) {
				t.Skip("这个环境里正在运行的文件仍可被写入，用例的前提不成立")
			}
			time.Sleep(50 * time.Millisecond)
		}
	}, agentInstallScript, "AGENT_DOWNLOAD_BASE="+s.URL)

	expectInstalled(t, r, "已有 agent 正在运行", want)
	select {
	case err := <-exited:
		t.Errorf("替换文件不应影响正在运行的旧进程，它已退出: %v", err)
	default:
	}
}

// TestAgentInstall_MissingRequiredArgs 缺必填参数时不做任何下载。
func TestAgentInstall_MissingRequiredArgs(t *testing.T) {
	for _, missing := range []string{"AGENT_ID", "AGENT_SECRET", "DASHBOARD_URL"} {
		t.Run("缺 "+missing, func(t *testing.T) {
			needInstallDeps(t)
			s := newInstallServer(t)
			s.content[installSumsName] = s.sumsOf()
			var env []string
			for _, kv := range []string{"AGENT_ID=7", "AGENT_SECRET=x", "DASHBOARD_URL=ws://x"} {
				if !strings.HasPrefix(kv, missing+"=") {
					env = append(env, kv)
				}
			}
			cmd := exec.Command("bash", "-c", agentInstallScript)
			cmd.Env = installEnv(append(env, "AGENT_INSTALL_TEST_ROOT="+t.TempDir())...)
			out, err := cmd.CombinedOutput()
			if err == nil {
				t.Fatalf("缺少 %s 必须失败\n%s", missing, out)
			}
			if hits := s.requested(); len(hits) > 0 {
				t.Errorf("参数校验应在下载之前失败，实际发出了请求：%v", hits)
			}
		})
	}
}
