# Changelog

所有对外发布版本的用户可读变更记录。格式约定：
- **版本标题**：`## <版本号> — <YYYY-MM-DD>`，新版本写在上面；副标题写在标题下一行
  （加粗的引言），不进标题。早期没有 tag 的版本写 `## <版本号> — 日期未记录`，
  不留空也不臆造。由 `node scripts/check-changelog.mjs` 校验（CI 必跑）。
- **升级注意**：标注需要用户干预（改配置/改挂载/重登）的破坏性变更
- 完整历史 releaseNotes 见 `update-manifest.json` 各版本条目

## 1.03.36 — 2027-01-02

**站点适配升级：拾刻 / 藏宝阁 / BitPorn 迁移新接口，站点定义库对齐上游**

**升级注意**：
- **用拾刻（PTSKIT）的**：站点已改走全新 API，需要把站点地址改成 `www.stageabove.top`，
  并在「API Key」里填站点「个人资料 → API Token」签发的 `sta_` 令牌；原来的 Cookie 不再生效
- **用藏宝阁的**：站点已改走官方 API，需要在「API Key」里填「个人主页 → 安全设置 → API Token」
  创建的令牌；娱乐游戏（转盘 / 老虎机 / 骰宝）不受影响，仍用浏览器 Cookie
- **用 MyAnonamouse 的**：按站点规则，自动化只能走官方 API——请在「Cookie」里填 `mam_id`
  会话值（站点 Preferences → Security 生成，可直接粘贴整段 Cookie），普通浏览器登录态不再有效
- 以上站点更新凭据后，到站点详情跑一次「连接测试」确认通畅

### 站点
- **站点定义库更新到 353 份**：新增 38 个站点（0dayfiles、animecove、danishbytes、
  racing4everyone、skipthecommercials 等）；28 个站的等级表和 5 个站的分类按上游对齐
  （如 NicePT 等级从 9 级扩到 17 级）；合并彩虹岛 / 猫站 / 春天三对同域名的重复定义
- **下载更稳**：拾刻 / 藏宝阁 / BitPorn / MAM 的种子下载改由后端带凭据拉取后再交给下载器，
  下载器不再需要站点登录态

### 修复
- **登录限流不再误报停机**：登录检查遇到 429 限流时可保留输入重试，不再显示「服务停机」
- **下载器加载失败不再显示零值**：读取失败时不再把空数据当 0 展示
- **娱乐与监护室读取失败后有持续提示**：不再静默失败
- **版本检查更严格**：镜像标签与更新清单不一致时拒绝升级，防止装错版本

### 部署
- 部署文档更新：先另存 compose 模板为 docker-compose.yml、改好管理员密码再启动

## 1.03.35 — 2026-12-20

**界面按 Apple 设计规范复核 · 入口补齐 · 三处缺陷修复**

**升级注意**：
- 不需要改配置、不需要改挂载，已登录的账号也不会被登出
- 网页版左侧栏多了 9 个入口（RSS、整理、过滤规则、云盘·STRM、字幕、Trakt、媒体质量、备份、诊断）。
  它们以前只在命令面板里，现在按内容归到「内容获取」「基础设施」等分组下，位置变化不影响原有功能
- 手机端新增「求种」「适配器健康」「运维」三个页面，入口在侧边菜单里；
  「运维」需要管理员账号才能看到数据

### 网页版
- **左侧栏入口补齐**：9 个只能靠命令面板搜到的页面，现在都出现在对应分组里。不知道关键词也能找到
- **同一屏不再有两个一样的图标**：运维、整理、适配器健康换了各自的图标，之前和相邻入口长得一样

### 手机端
- **新增「求种」页**：按站点汇总求种请求，可只看已满足的；点进去直接打开站点上的原帖
- **新增「适配器健康」页**：看各站点最近一次连通性检测的结果，以及站点定义有没有失效。
  出错时先说人话（例如「域名解析失败：确认站点域名是否变更，或检查 DNS / 代理设置」），
  英文原始报错收在小字里，需要排查时再看
- **新增「运维」页**：本机 CPU / 内存 / 负载、各磁盘占用、监控告警。非管理员会直接看到「仅管理员可访问」

### 修复
- **保存后端地址后进不去**：在登录页点底部「后端：…」改地址，保存成功后页面仍停在配置页，
  必须杀掉应用重开才能进去。现在保存后立即返回登录页
- **AI 助手输入框点不准**：输入框的可点区域只有 34dp，低于 44dp 的触摸目标下限，容易点空。
  现在为 50dp，外观高度不变
- **筛选面板标题重复**：开关类筛选项上下各出现一次同样的标题，看着像两行不同的设置。现在只出现一次

### 工程
- 界面巡检补了两处盲区：列表末尾被屏幕边缘截断的行，不再被误报成「点击区域太小」；
  布局溢出（内容放不下被裁掉）现在会指出是哪一页，不再埋在日志里看不出位置

## 1.03.34 — 2026-12-13

**修复监控 Agent 无法安装**

**升级注意**：
- 这一版只修了一件事：监控 Agent 的一键安装命令。用 1.03.22 到 1.03.33 的面板时，这条命令会失败，
  报「缺少 agent sha256 校验值」。升级面板后，到「设备监控 → Agent 管理」重新复制安装命令即可
- 已经装好并在运行的 Agent 不受影响，不需要重装，也不需要改配置
- 暂时不能升级面板时，可以在安装命令里手动带上校验值，做法见仓库的《发布与在线更新》
  「监控 Agent 的更新 → 全新安装」

### 监控 Agent
- **修复一键安装失败**：安装脚本去找的校验文件名，和发版实际产出的对不上，所以取不到校验值，
  只能拒绝安装。现在从发版产出的 `SHA256SUMS-agent.txt` 里按本机架构取对应的那一行
- **安装失败不再影响已有的 Agent**：此前重新执行安装命令时如果网络不好，会把机器上已有的 Agent
  文件删掉；现在先下载到临时文件，校验通过后才替换。机器上已有 Agent 在运行时也能直接装
- **校验值不区分大小写**：手动提供的校验值写成大写也可以
- **自建分发**：按架构单独命名的校验文件仍然可用；同一个源既有合并文件又有单独文件时，以合并文件为准

### 工程
- 安装脚本补上了自动化测试，在 amd64 和 arm64 两个架构上真实执行；CI 里单独成步，逐条显示结果
- 修正发版工作流和 Android 构建配置里写反的注释：未配置签名时构建是直接失败，不会回退到调试签名
- 发版公告脚本：未配置公告用的两个仓库变量时跳过公告，不再让发版的最后一步报错

## 1.03.33 — 2026-12-13

**刷流与订阅增强 · 通知外发队列 · 插件页重排 · 安全加固**

**升级注意**：
- 外发通知里「警告 / 成功」（warning / success）级不再即时到达，改为延后约 2 分钟并按来源合并成一条
  摘要；「严重」（danger）级仍即时、逐条到达
- Telegram 机器人新增「谁可以使用这个机器人」。已有配置保持「允许所有人」不变，设置页会提示你确认
- 插件页的已安装列表由卡片网格改为单列列表；配置弹窗默认只展开第一个分组，密码框不再回显已保存的
  密码（留空即不修改）
- 站点抓取新增熔断：同一站点连续失败 5 次后暂停 10 分钟
- 插件分身：启动时自动合并同一插件下重复创建的分身，保留最先创建的那个

### 刷流
- **磁盘保护**：加种前检查下载器剩余空间，加完后至少保留 2 GiB（大包另按体积的 10% 留），放不下的
  种子跳过并记入任务错误；下载器不上报剩余空间时不拦
- **H&R 保护**（任务开关，默认关）：该站点还有考核未结束的种子时，本轮不删种（规则删种与体积淘汰
  都停）；读取考核列表失败、或站点不支持 H&R 时同样不删
- **促销优先**（任务开关，默认关）：选种先按促销档位排序（2X免费 > 免费 > 2X折扣 > 2X > 折扣 >
  无促销），同档位内仍按做种人数升序
- **修复**：手机端切换任务的启用开关时，会把任务的其它配置一并清空；现在只更新请求里带上的字段

### 订阅与整理
- **订阅去重**（非洗版剧集）：记录已获取的集，同一轮检查里每集只推一个候选、每季只推一个多集包，
  已全部获取的不再重复推送；已在下载器里的种子也算已获取
- **订阅进度**：订阅卡片显示已获取进度（已有集数、整季包数，以及已获取的集之间还缺的集）
- **集数识别**：新增 `E05-E06`、`EP05`、`第05集`、`第05-06集` 等写法；`S02E05-10bit` 里的色深
  不再被当成末集
- **识别择优**：整理识别不再直接取搜索结果的第一条，改按年份（相差 1 年内算吻合）和标题吻合度择优

### 通知与任务
- **外发通知队列**：外发通知先落库再投递，失败自动重试 6 次；通知中心显示待推送和始终发不出去的
  条数，管理员可立即投递，或把外发通知全部静默 1 分钟 / 1 小时 / 8 小时 / 1 天
- **定时任务状态**：设置 → 自动化新增只读清单，显示各任务的上次 / 下次执行、状态、耗时与累计跳过
  次数，需要留意的任务排在最前并写明原因

### 插件
- **已安装列表**：改为单列列表，每个插件给出一个状态结论并写明原因（运行中 / 未启用 / 不可用 /
  运行异常 / 已退出 / 已停止）；插件贡献的页面和操作直接显示在行上，批量启停需先点「批量操作」
- **市场卡片**：状态旁给出结论（可安装 / 已安装 / 可升级 / 不兼容 / 缺少前置）；市场读取失败时
  显示原因和重试按钮
- **配置弹窗**：显示「N 项已修改」与各分组的改动数，新增「放弃修改」；有未保存的修改时关闭会先
  询问，必填项缺失时列出字段名
- **修复**：配置弹窗里密码框留空不再抹掉已保存的密码；切换插件分身的启用状态不再清空该分身的配置

### 安全与稳定
- **Telegram 机器人鉴权**：新增「仅白名单用户 / 允许所有人」两种模式；白名单模式下名单为空则
  不响应任何人
- **登录失败限流**：10 分钟内同一账号密码连错 5 次、或同一 IP 累计失败 30 次，即暂时拒绝登录
- **站点批量删除**：改为两步确认，先预览实际将删除的数量
- **站点图标**：改由服务端代取并缓存 7 天，浏览器不再向第三方图标服务发请求
- **站点抓取熔断与限速**：同一站点连续 5 次失败（服务端错误、反爬、429）后冷却 10 分钟；各站点的
  放行间隔落库，重启后仍然生效；排队超过 2 分钟的请求直接拒发
- **内容安全策略**：页面以「仅上报」模式下发 Content-Security-Policy，违规只记日志、不拦截

### 站点适配与监护室
- **监护室探测**：改为后台异步执行，首屏不再被慢站点卡住；存活的站点每 10 轮才复探一次，省抓取额度
- **新增 11 个站点定义**：teamhd、nzbs-in、f1carreras、phoenixproject、uhd100、hdo、pixelhd、
  retrotoon、fhpt、simurg、yzyy
- **媒体图片反代**：补上内网地址守卫，此前 http 明文路径可以绕过校验
- **适配健康**：接入定义诊断，坏正则、未知键不再显示为「正常」
- hddolby.com 与 uhddolby.com 识别为同一站点，不再出现两张站点卡

### 体验修复
- **配置面板**：改了没保存就刷新或离开时会先确认；新增「放弃修改」，各面板互不影响。覆盖通知、OIDC、
  LLM、CookieCloud、定时、Telegram 六个配置面板
- **登录后回跳原页**：会话过期跳到登录页后，登录成功回到原来的页面
- **修复 OCR 识别页点击后整页白屏**：原因是 20 条含特殊字符的译文编译报错
- **修复「问题反馈」「更新日志」入口 404**
- **搜索页**：连按回车时只有最后一次请求生效，旧请求不再覆盖结果
- **浏览器扩展**：修复扩展版本号漂移导致的有新版却不提示，安装包已重打

### 工程
- 新增四项门禁并接入 CI：包依赖方向、内嵌前端产物鲜度、CHANGELOG 格式、用户可见外链一致性
- 后端最低工具链固定到 go1.26.12：CI 与发版产物不再用带已知标准库漏洞的旧补丁版构建

## 1.03.32 — 2026-11-19

### 插件加固与数据安全

- **插件平台安全加固**：HTTP 协议健壮性（畸形 JSON 断连等 9 项深度测试缺陷修复）、
  配置型 URL 与定时提示加固、补齐 4 个插件缺失的宿主权限声明、18 项回归测试接入 CI
- **Agent 敏感工具二次确认**：对标 MoviePilot v3，敏感操作先确认再执行
- **数据库迁移前自动快照**：升级失败可回滚，防丢数据
- **浏览器扩展**：OCR 纠错词表、站点域名别名、备份恢复密钥、扩展自更新检查
  （24h 节流，有新版自动提示）；扩展版本号与扩展更新检查版本对齐 1.03.32
- **鸿蒙端接入 GitHub 构建**：自托管 runner 全自动构建+签名，产物随 Release 分发
- **UI**：主题配色染大面积（页面底/卡片/图表随 accent 换肤）、滚动条自动隐藏、
  站点页移动版重设计、仪表盘移动版收敛

## 1.03.31 — 2026-11-15

### 体验优化与扩展分发修复

- **侧栏行动角标**：站免/辅种/考核/订阅/站点/运维六类高频入口挂实时计数
  （纯 DB 聚合零抓取），info 蓝 / warning 橙 / danger 红语义色，999+ 封顶
- **下一最佳行动卡**：工作台按数据派生「加站点 → 接下载器 → 配订阅」引导，
  完成自动切换、可关闭
- **指标等宽数字**：仪表盘/表格数字列 tabular-nums，刷新不再跳动错位
- **侧栏分组再平衡**：站点活动拆出「站点趣味」（娱乐/勋章墙/后宫），折叠状态保留
- **浏览器扩展分发包过期修复**（重要）：1.03.21 后关于页下载的扩展 zip 一直是
  旧代码（12 文件过期）——已重打、扩展版本对齐 1.03.30、新增三处新鲜度门禁
  （pre-push ×2 + CI）。**装过扩展的请重新下载 zip 并在浏览器里重载**
- **恢复全端 GitHub 构建**：Android/macOS/Windows/iOS/Linux/Web 客户端回归
  tag 触发的 CI 构建（此前为省额度本地打包）；鸿蒙仍本地构建（CI 无 runner）

## 1.03.30 — 2026-11-15

### 插件平台：开源生态化（#34/#35/#36）

- **全站 UI/交互改版**（去 AI 感 · 大厂成熟感，详见本节末尾「全站 UI/交互改版」——本版随 1.03.30 一并发布）
- **MoviePilot 插件移植计划落地**（issue #36）：mp-bridge 系列 6 插件——站点签到助手、
  下载整理助手、订阅增强助手、媒体库刷新助手、做种规则编辑器、网盘 STRM 助手
- **核心功能出墙**（issue #34 二梯队收官）：trakt 同步（device-code OAuth）、目录监视
  （宿主 fsnotify 运行时删除，配置存储同源保留）、CookieCloud 同步（调度出墙、解密
  语义留宿主）、TG Bot 桥接（bot 本体留宿主，巡检/重载/AI 对话出墙）；市场 34 插件
- **宿主新增工具**：transfer_discovered / site_sync_cookies / site_sync_settings /
  agent_chat / tgbot_status / tgbot_reload（能力位新增 agent:read、notify:read）
- **KV 环回契约**：legacy POST /kv/{set,get,delete} 兼容垫 + deprecation 节流日志
  （下个 api_version 移除）；DEVGUIDE 补 wire format 标注
- **sdk 文档口径**：closed-source → AGPL-3.0 open source（伴随 1.03.29 开源）
- **清理**：已迁市场的 Go builtin 死代码删除（净 -8700 行）；宿主仅保留 3 个进程内
  builtin（mcp/wol/douban-chart）

### 修复
- mp-bridge 全系 KV 环回契约（legacy /kv/set 写不进、读不到）；安装接口
  accepted_permissions 与 manifest 不一致时 400 拒收的口径澄清

### 全站 UI/交互改版（去 AI 感 · 大厂成熟感）

**升级注意**：默认外观由「iOS 26 液态玻璃」切换为中性实色工具型外观。功能、路由、i18n key、
后端 API 与业务数据完全不变。存量用户若仍想查看旧观感，可在浏览器控制台执行
document.body.classList.add('classic-ui') 临时恢复（过渡期保留 1–2 个版本）。
主题色预设由 5 套（星紫/苍蓝/樱粉/薄荷绿/落橙）收敛为「默认蓝 / 石墨灰」；
壁纸、遮罩浓度、卡片风格与每日 Bing 壁纸设置下线，历史偏好值自动迁移，不丢用户数据。

### 设计系统
- 新增 frontend/src/styles/tokens.css 作为三端唯一语义 token 真源：中性 slate 表面、
  单一信任蓝交互色、对比度达标的语义前景色、--color-on-accent（暗色亮蓝底配深墨字）、
  图表系列色、8px 网格、36px 行高、240px 侧栏、56px 头栏、120–240ms 无回弹动效。
- 新增 frontend/src/styles/modern.css 覆盖层：把存量 --pt-* / --glass-* / --grad-* /
  --radius-* / --fs-* 别名映射到新 token，47 个页面 template 无需改动即整体换肤；
  去掉全屏渐变、磨砂模糊、rim 高光、spring 回弹、水波纹、stagger 入场与壁纸。
- glass.css 标注为 LEGACY（保留类名兼容），dialog.css 去回弹并单独补 reduced-motion。
- 统一单色 Lucide 图标集 SptIcon.vue 扩展到 90+ 字形，替换全站 emoji 与彩虹渐变导航图标。
- Flutter 端 glass.dart 与扩展 theme.css 同步到同一套语义 token 命名；Flutter 去液态转场、
  去 BackdropFilter、正文 13→16、工具栏 44→48、入场动效默认关闭并尊重系统减少动效。

### 交互与可访问性
- 新增 useFeedback（确认 / 8s 撤销 / 带恢复路径的错误提示）、useQueryState（筛选/Tab/视图
  状态写回 URL，可分享、刷新与后退可恢复）、PtSkeleton（固定高度骨架防 CLS）。
- 全站对比度实测不达标的 10+ 组颜色组合（最低 2.10:1）改为 >=4.5:1 的语义 token；
  焦点环 outline:none 清除，图标按钮补 aria-label，小按钮提到 24px（移动 44px），
  10/11px 小字提到 12px（移动 16px）。
- 破坏性操作（删除、清空、重置、导入覆盖、一键修复、下注）统一「确认 + 撤销」；
  表格补粘性表头、36px 行高、批量操作条与横向滚动；表单补可见 label、就近行内错误与
  可聚焦错误摘要；每屏收敛为 1 个主 CTA；图表补键盘可达与数据表兜底。
- 主题明暗切换纳入 useUserPrefs 服务端同步（跨浏览器一致），旧 localStorage.theme 自动迁移。

### 工程门禁
- 新增 scripts/check-ui-a11y.mjs（emoji / outline:none / 小字号 / 渐变 / 装饰模糊 /
  无限动画 / transition:all / 裸 hex / 品牌色 / views 静态引入 element-plus 共 10 项棘轮门禁）。
- 新增 scripts/check-contrast.mjs（浅深色 token 前景/背景组合全部 >=4.5:1）。
- stylelint 规则扩展；package.json 新增 npm run lint:ui 与 npm run check:contrast。
- 完整审计与逐页修改方案见 design/ui-ux-redesign-plan.md。


## 1.03.29 — 2026-11-10

**本地账号升级无感**

**升级注意**：好学 VIP 账号体系已下线，登录改为本地用户名密码。存量实例升级后
**不需要迁移任何配置数据**——站点 / 下载器 / 订阅 / 通知是全局表，界面偏好按 User.ID 归属，
而升级保住 User.ID。务必保留 `./data` 卷：换了 `secret_key` 会让已加密的站点 Cookie / API Key
解不开（表现像「配置全丢」）。活跃 Web 用户升级后打开页面会自动弹「首次设置本地密码」，
不用敲任何命令；会话已过期或非 Web 端才需要 `ADMIN_PASSWORD` 或 `reset-admin --password` 兜底。

### 本地账号与升级迁移
- 新增 `ADMIN_USERNAME` / `ADMIN_PASSWORD` / `ADMIN_PASSWORD_FILE` compose 引导
  （`app/bootstrap_admin.go`）：空库启动即建管理员（堵首登抢注窗口）；存量账号无本地密码时
  原地补 `password_hash`，不改 User.ID / Username / HxptUID，不新建平行账号；已有密码一律忽略，
  绝不覆盖用户在 UI 改过的密码
- 零终端升级：`/auth/status` 返回 `has_local_password`，Web 主布局对存量账号自动弹
  「升级后首次设置本地密码」；`POST /auth/local/password` 在「有效 JWT + 无密码」时允许跳过
  旧密码首次设密（guarded 已证明身份，未登录者无法认领 admin）
- 密码规则统一到 `security.ValidatePassword`（bcrypt，≥8 位含字母数字）；
  `auth_password_not_set`(409) 文案改为直接指引设 `ADMIN_PASSWORD` 重启或跑 CLI

### compose 与配置清理
- 删除死配置 `AUTH_SITE_ENABLED` / `AUTH_SITE_URL` / `AUTH_VIP_LEVEL` 及后端
  `AuthSite*` / `VIPGraceDays` 字段与传递；`config.example.yaml` 同步
- 修正 SECRET_KEY / ACTIVATION_SECRET 注释（留空自动生成并持久化到 `./data`，非「必填否则退出」）；
  `docker-compose.example.yml` 锁版本 1.03.29、补 TZ / agent 自更新 env / 账号引导说明

### 文档与客户端
- README 主文件 / 快速开始 / 04-API参考 / 05-部署指南 / 07-开发指南 / mobile README /
  extension README 全量改为本地账号，删除好学 VIP/Cookie 登录、激活码应急通道等过时说明
- 浏览器扩展移除「好学账号（旧）/Cookie（旧）」Tab 与 `/auth/hxpt/*` 调用，续期兜底改走
  `localLogin`；修掉 `options.js` 在旧版就存在的 3 处语法错误（选项页原本整个模块加载不了）
  和「读不到凭据库」文案被无条件覆盖的问题
- 前端删除 VIP 403 会话分支与徽标占位注释；移动端 OIDC 引导死文案改为本地账号登录

### 质量
- 全量 `go test ./...` 全绿；`vue-tsc --noEmit` 通过；扩展 100 项测试全绿、全量 JS 语法
  扫描 0 失败；两份 compose `config --quiet` 通过

## 1.03.27 — 2026-11-08

**三站适配**

### 站点适配：自由农场（freefarm）n8 主题改版
- 首页换 n8 主题（info_block 消失）：用户统计改走 `.n8-deck-grid .n8-cell`
  卡片选择器（上传/下载/分享率/魔力值/当前活动做种与下载中）
- parse_number 支持中文数量级后缀：「102.2万」→ 1022000（万/亿通用，
  其它新主题站同样受益）
- 搜索列表（table.torrents）、userdetails/mybonus 的 rowhead 表未变，
  选择器沿用；登录页新增 Cloudflare Turnstile（cookie 登录不受影响）
- 已推送到站点定义远端仓库：现有实例手动同步/下个 cron 周期即生效，
  **无需升级程序**

### 站点定义远端源（站点适配不再绑发版）
- 新增官方站点定义仓库 `gntv456/ptpatronus-sites`：适配一个新站 = 提交一份
  YAML（同 schema 站点），实例每 6 小时自动拉取并热加载，**无需升级程序**
- 手动同步入口：`POST /api/v1/sites/definitions/sync`（管理员）——加站不用等
- 定义加载叠加顺序：内置（随版本发布）→ 远端缓存（DATA_DIR/site-definitions，
  自动热更）→ DEFINITIONS_DIR（用户手动挂载的私有定义）；同 ID 后者覆盖
- 定义新增 `min_app_version` 字段：用到新 schema/能力的定义标注最低版本，
  旧程序加载期跳过并在诊断面板提示「需要升级」，而不是抓取报错
- 失败保底：远端拉取失败保留上次缓存（离线可用）；tarball 20MB/单文件 1MB
  大小上限；落地整目录原子替换

### 新增站点：猪猪（piggo.me）
- 站点已从 NexusPHP 改版为自研引擎（Laravel + Vite SPA），旧定义与刮削选择器作废，
  重写为 schema: piggo（definitions/piggo.yaml），抓取全走 /v1/web JSON API
- 新增 Piggo 适配器（schemas/piggo.go + piggo_srp.go）：
  - SRP-6a 加密登录（RFC5054 2048-bit 群 + PBKDF2 21 万轮派生；失败自动回退明文登录）
  - 全请求 HMAC-SHA256 签名（X-Spa-Nonce/X-Spa-Hmac，sign 每会话由 /auth/sign 下发）；
    token 与设备指纹 visitorId 绑定，会话进程内缓存 12h、401 自动重登
  - 搜索（含免费/全局促销识别与上传因子）/ 用户资料（格式化大小串解析）/ 下载
    （POST download-link 换签名直链取 .torrent）三链路真机验证通过
- 站点凭据使用「用户名 + 密码」（站点无 Cookie/passkey 通道）；chain 凭据打包与
  .torrent 下载分流（site_torrent.go piggo 分支，sunnypt 同款 API 直连模式）
- 注意：新账号首次使用需在网页端完成一次「Wiki 已读确认」，否则种子端点 403

### 新增站点：ColaPT（colapt.com）
- 新增站点定义 colapt.yaml：站点提供 M-Team 协议兼容面（api.colapt.com，
  x-api-key 鉴权，rcapi_ 开放 API Key），复用 mteam 适配器
- mteam 适配器兼容性扩展：
  - 下载票 genDlToken 在 multipart 被拒（400/415）时自动改用 JSON 体重试
    （ColaPT 兼容面只收 JSON，实测 200）
  - 搜索结果 DetailURL 支持站点自定义 web 前缀（extra_param.web_detail，
    ColaPT 详情页为 /torrents/<id>）；该参数不会进搜索请求体
- 已实测：搜索（含 FREE 促销识别）/ 用户资料 / 下载票三链路全通；
  兼容面未覆盖的端点（做种统计/每小时魔力/公告/站免）按定义关闭或降级为 0
- 接入步骤见 definitions/colapt.yaml 头注释（站内「Key 管理 → API Key」
  勾「兼容面（MoviePilot）」创建 rcapi_ Key，填入站点 API Key 即可）


**升级注意**：好学站点已改版（NexusPHP → FluxTorrent 引擎）。站点抓取凭据
需换新：网页端「我的 → API Token」签发 fxo_ 开放 API Token（180 天），
到 PTPatronus 站点设置里更新 API Key 即可；旧站 cookie 对新站兼容层无效。

### 好学改版适配
- 好学站点定义切换到 FluxTorrent 适配器（`schema: fluxtorrent`）：搜索/
  用户信息/下载/HR/做种/信箱全部走 `/api/v1/compat` JSON 兼容层，
  `Authorization: Token <fxo_>` 鉴权（凭据打包解析见 schemas/fluxtorrent.go）
- 旧站点登录链路随改版下线删除：`/auth/hxpt/{captcha,login,cookie-login}`
  三端点、verifyAccess.php VIP 校验（新站无公开 VIP API）、演示登录原实现
  迁至本地登录文件（行为不变）
- 删除守护神名片（hxcard）：新站无 receive.php 接收端点，推送链路整体移除
  （设置页「守护神名片」Tab、自动推送钩子、加密 cookie 读取）
- Web 登录页移除「好学账号（旧）/Cookie（旧）」双 Tab；移动端同步移除
  （含 APP 内浏览器取 cookie 页）；登录方式仅剩本地密码 / OIDC / 演示
- 娱乐模块（大小游戏/卡牌等）暂未适配新站游戏系统（casino/farm 全新 API），
  后续专项跟进

## 1.03.26 — 2026-11-04

**本地密码登录**

**升级注意**：好学站点关闭后登录方式切换为本地用户名密码。存量实例首次升级
后请用 `ptpatronus reset-admin --password <新密码>` 给实例主人初始化密码，
再到登录页用该账号登录（好学账号/Cookie 旧入口保留一版兼容）。

### 登录方式改造（本版主线）
- 新增本地用户名密码登录 `POST /auth/local/login`：空库首次登录自动创建
  账号（首位登录者即管理员）；实例已有主人时拒绝第二账号（单用户硬限制）
- 密码规则：至少 8 位且需包含字母和数字（bcrypt 加密存储）
- 存量好学/OIDC 账号未设密码登录时返回明确引导（409），不静默建平行账号
- 新增改密入口：Web 顶栏用户菜单「修改密码」（校验旧密码）
- `reset-admin` CLI 支持 `--password` 参数：给实例主人设置本地密码，
  作为站点关闭后的迁移入口
- 好学 VIP 准入闸门（RequireVIP）移除：登录身份即完整授权，不再有
  VIP 宽限期锁死风险；VIP 定期重验任务退役
- 三端登录页新增「账号登录」主入口，好学账号/Cookie 降为「旧」入口
  （保留一版兼容，下版删除）；E2E 改走本地密码空库首登
- 顺手：登录页错误文案补进 i18n（中英双语）、侧栏「好学 VIP」徽标移除、
  移动端 VIP 过期文案改通用会话提示

## 1.03.25 — 2026-10-29

**Agent 链路修复 + 全域文案中文化**

自 1.03.24 累计 24 个提交（22 项修复），主线是 agent 连接链路与 MCP 可用性
两处「功能不可用」级修复，其余为错误信封、通知、备份、订阅等全域修复。

### 监控 Agent（0.3.2+）
- hello 体鉴权不再连上即断：agent 握手成功即被 Close，表现为每秒重连、
  面板 online 恒 false（心跳字段仍刷新）；改为鉴权通过后原子换手并踢旧连接，
  换手/断开不再闪断面板、误发离线告警

### 插件与 MCP
- MCP 功能整体可用性修复：`/api/v1/mcp` 的 Bearer 是插件配对 token，过去被
  当 JWT 解析后一律 401，MCP 完全不可用
- MCP 接入地址归一：base_url 填完整地址不再拼成 `/api/v1/mcp/api/v1/mcp`
- MCP/Agent 工具面 13 处英文原文裸透传改走统一错误出口
- 插件实例已被删除时保存不再静默报「已保存」

### 站点与凭据
- CookieCloud 首次推送不再被云端 404 拦死（404=云端尚无数据，视为空后正常
  推送）；解密失败按「密码不对/密文损坏」分类给可操作提示
- 站点 Cookie 不再按目录重复存一份（请求头同一 cookie 出现两遍、旧值可能
  被服务端采纳）
- 签到未登录原因中文化；站点定义加载失败不再静默跳过（诊断面可见）
- 建会话入口跳过脏 cookie：残留 httpOnly cookie 不再把正在登录的用户拦在 401

### 通知与错误提示
- 逐通道通知错误中文化并脱敏（bot token/密钥不出现在结果里）；日志保留
  底层原文（no such host 等）便于排障
- 错误信封带 specific 标记：请求专属原因不再被前端固定译文覆盖；绑定失败
  点名到具体字段（嵌套结构折成 JSON 路径），缩写复数不再拆成 i_ds
- RSS 推种失败不再静默：进账面、发站内通知、条目回滚重试；订阅异常改用
  独立通知来源
- 体检 TMDB 探活跟随运行时镜像域名（配镜像的部署不再常驻「出网受限」假红）

### 整理与备份
- 动漫识别支持「标题 - 12」绝对集数与开头 [fansub] 发布组提取（不再集数=0/
  标题残留 [SubsPlease]），Death Race 2 类电影标题不误判
- 加密封包损坏不再 panic 成 500 空响应（前置校验并归「文件损坏」）；同一份
  备份重复导入下载器幂等（不再 2 条变 4 条）
- Plex 表单回调标题按 urlencoded 解码（不再显示 Foo+Bar/百分号编码）

### 移动端与扩展
- 移动端站点诊断补 load_failed 文案
- 浏览器扩展后台消息出口补齐异常回包（页面不再「点了没反应」）、注入
  汇总带回 tried/injected/failed 明细

## 1.03.22 — 2026-09-30

**全链路深度审计加固**

本版包含五轮递进式深度审计（安全 → 链路完整性 → 下载器适配 → 并发与资源 →
改动复审 + 运行时黑盒）的全部修复，累计 98 项（P0×7 / P1×26 / P2×58 / P3×7）。

### 安全加固
- STRM 直链签名体系重构：HMAC-SHA256 限时签名（7 天）绑定网盘+路径，签名位置
  修正至行尾（修复签名 URL 畸形导致 302 直链 404 的 P0）；媒体代理校验签名后回源
- 站点同域去重升级为数据库唯一索引兜底（registered_domain 列 + 迁移自动去重回填），
  并发建站不再产生仪表盘上传/做种双计
- 本机 Docker 破坏性操作（删卷/prune/compose down）与站点删除统一要求二次确认
  （confirm_risk），与远程 SSH 版对齐；扩展 popup 修掉一处特权页 XSS 注入点
- SSH 命令输出/容器日志/镜像拉取进度/agent 解压全部加上限（防 `yes` 类命令与
  zip bomb 撑爆内存/磁盘）

### 稳定性（并发与数据完整性）
- 停机链路：WS 广播器（下载完成→媒体整理钩子）与云上传兜底路径纳入优雅停机，
  进程退出不再硬杀在途整理/上传（此前会留半写 NFO/硬链/云端孤儿分片）
- 本机 Docker 客户端修复 Transport 泄漏（此前每次 API 调用净泄漏 1 FD +
  2 goroutine，运维面板轮询数小时后接口批量失败）
- 站点 Cookie/连通性统计改原子列级更新（CookieCloud 同步与手动编辑并发时不再
  互相覆盖丢数据）；删网盘级联清理入事务；工作流防双跑；监控三源并发写串行化
- .strm/备份/compose 文件落盘全部改原子写（崩溃/并发不再产生半截文件被媒体
  服务器扫入库）

### 功能修复
- 移动端：站点矩阵瞬时回显（POST→GET 契约修正，此前一直 404）；401 续期不再
  把写请求静默降级成 GET；VIP 失效专门提示；WS ticket 403 停止无限重连
- 非 qb 下载器（TR/Deluge/Flood/ruTorrent/uTorrent）标签/分类补齐——整理白名单
  不再漏识别；TR 重复添加改幂等命中
- Web 前端：异步竞态守卫（快速切页不再串数据）、双击提交守卫（站点/下载器/
  RSS/云盘/整理按钮）、通知铃铛 WS 实时合并修复、任务轮询失败自动停止

### 升级注意
- 首次启动自动执行 schema 迁移 v3/v4：**同注册域的重复站点会被自动去重
  （保留最先创建的一条）**，日志有 WARN 计数；如有自建镜像/脚本直接 DELETE
  站点的习惯请注意
- Docker 本机模式的删除/清理接口现在要求 confirm_risk（Web UI 已适配；
  自写脚本调用的需在 body 加 `"confirm_risk": true`）
- 直链签名密钥与 SECRET_KEY 同源：更换 SECRET_KEY 会使既有 .strm 内签名失效，
  需到云盘页执行一次「重签全部 STRM」

## 1.03.21 — 2026-09-06

**站点数据大修 + 蓝影论坛适配**

### 站点数据（Site）
- **魔力/统计抓取大修（真值校准）**：青蛙（蝌蚪）、下水道（金币）、
  唐门（星焱）、财神（金元宝）、PT分享站、SpringSunday、ZRPT、ilolicon 等 8 站
  货币改名导致的选择器失效逐站修复；新增 NexusPHP 框架级兜底（color_bonus+[使用]
  锚，与货币名无关）与 userdetails.php 统计行自动合并（魔力/上传/下载/分享率），
  后续站点货币再改名也大概率自动兼容
- PT监护室：详情缓存污染与并发探测数据竞争修复；跨年倒计时站庆不再空窗；
  站名边界误命中（HD→HDHome）修复

### 新功能（Features）
- **蓝影论坛适配**：改版后的蓝影（hdblue.cc，Next.js 自建论坛）接入娱乐中心——
  五子棋人机对战（内置 AI 自动弈完，免费局 +20 影币）+ 阴阳契对赌（智能应战/挂单）
- **守护神名片**：各站上传/下载/做种/魔力聚合数据定时推送到好学论坛
  「PT Patronus 守护神」名片（HMAC 签名，设置页可配）

### 升级注意
- 蓝影 session 绑定登录 IP：换网络后需重新导出 cookie 更新
- 掉线站（PlayLet/SoulVoice/Sunny/慕雪阁/海胆/财神）请更新 cookie 后刷新数据

## 1.03.20 — 2026-09-01

**安全加固 + 实时推送稳定性**

### 安全（Security）
- **数据库控制台改为只读**：运维中心 → 数据库 的 SQL 查询仅允许 SELECT；
  UPDATE/DELETE/CREATE 等写语句一律 403（曾可通过 confirm_risk 执行任意写 SQL）
- **移除误提交的浏览器 Profile**：`.tmp/ext-profile6`（含 Chrome Cookie/Login Data）
  已从仓库清除。**升级注意**：若你 clone 过旧版本，请重新 clone；曾登录该
  profile 的站点建议重置口令
- JWT 与静态加密密钥 HKDF 域分隔：轮换其中一个不再影响另一个；旧密文自动兼容解密
- JWT 滑动续期加 7 天绝对寿命上限：到期须重新登录（曾可无限自续）
- Agent WS：secret 不再走 URL query（明文 ws 部署下会进反代日志）；
  增加读写超时与应用层心跳，半开连接不再假死 15 分钟
- Agent 一键安装脚本强制 sha256 校验：任一下载源（GitHub/镜像/网盘）被篡改
  即中止安装；agent 升级同样拒绝无校验下载
- Docker compose 默认不再挂载 `docker.sock` 与宿主根目录：需要运维中心
  Docker 管理/文件管理器的用户手动取消注释（详见 compose 内安全提示）
- 浏览器扩展：站点 Cookie 读写改用 optional_host_permissions 动态授权
  （同步白名单时弹窗申请）；移除豆瓣/IMDb 死代码注入脚本
- **扩展敏感凭据加密落盘**：好学账号密码、WebDAV、CookieCloud 密码全部接入
  PBKDF2+AES-GCM 密封存储（原明文自动迁移）；TOTP/凭据库解锁后 10 分钟
  无操作自动清空会话缓存（chrome.alarms）
- release 模式下 CORS 未配置白名单时 fail-closed（与 WS 通道策略对齐）；
  容器 exec 终端 WS 的 Origin 同步收敛（命令执行级能力不再全放行）
- 前端全部 5 处流式请求（SSE/NDJSON/Agent 对话）统一 401 语义：
  会话失效清 user/跳登录并带 redirect，错误文案走 i18n
- GitHub Actions 全部按 commit SHA 固定（16 个 action，防 tag 劫持）；
  trivy-action 从已失效的 0.24.0 tag 升至 v0.36.0
- 新增 CodeQL 静态安全分析（Go + JS/TS，每周 + 主干 push）

### 移动端（Mobile）
- **WebView 登录痕迹清理**：站点/好学 WebView 提取 cookie 上传成功后自动
  清除该站 cookie 与缓存（共用设备不留 HttpOnly 登录态）
- 401 接入 /auth/refresh 滑动续期（后端早已实现，此前直接踢登录页）
- 裸数组响应不再 crash；HTTP 连接池复用 + 幂等请求重试
- Android release 构建签名缺失直接报错（不再静默回退 debug 签名）+ R8 收缩；
  networkSecurityConfig 按域禁公网明文

### 重构（Refactor，行为不变）
- **三端超限文件全量清零（对标「单文件 ~400 行」规范）**：
  - 移动端 34 个 >400 行 .dart 清零（dashboard_page 2331→474、api_client 635→321、
    adaptive 973→340、entertainment 976→233 等，part/extension/mixin 三模式），
    flutter analyze 0 issue、44 测试绿
  - 前端 30+ 个超标 .vue/.ts 清零（TorrentTable 460→368、SiteMatrixTable 480→173、
    Subscriptions 461→336、usePlugins 663→396、OpsDocker 482→374、Cloud 902→345 等，
    拆为子组件/组合式函数/纯工具模块三类），vue-tsc 0 错、build 绿、98 单测绿、
    eslint 0 error
  - 后端 10 个超标 .go 清零（chain/cloud 588→362、auth 480→226、cloud 494→224、
    rousi 525→208、aliyun/quark 上传链路独立文件等），全量 go test 绿
  - **行数门禁升级为三端棘轮**：`scripts/check_file_length.sh` 纳入 mobile/lib
    （.g.dart 豁免），任何非数据文件新增 >400 或登记文件回涨即红；
    baseline 仅剩 i18n locales 翻译表（4160/4121 行，数据阈值 2000 豁免）
- **i18n 翻译表懒加载**：zh-CN / en-US 改动态 import 按需载入——首屏只载用户
  当前语言一张（index chunk 264KB → 24KB，减约 100KB gzip），切换语言时再取
  另一张；载入前 t() 走兜底文案不白屏，挂载等表就绪保证首帧完整
- **zh/en 翻译表 key 一致性测试**：两表递归展开为点分 key 全集做双向 diff +
  结构错位检查——新增文案只改一张表时 CI 红（此前英文用户会静默回落中文）
- **移动端巨型文件拆分**：dashboard_page.dart 2998 → 2331 行，抽出
  TotalDashboardConfig 模型 / 设置面板 / 分享图模型 / 历史数据浮层四个文件
- **浏览器扩展 options.js 拆分**：1535 → 1080 行，站点数据 / 下载任务 /
  两步验证器三个页面模块化（新文件纳入 innerHTML XSS 静态审计门禁）
- **OpsDocker.vue 拆分**：750 → 548 行，数据刷新/监控轮询与容器动作/批量
  操作分别抽为 useDockerData / useContainerActions 组合式函数
- **移动端框架组件文案语言固定 zh-CN**（flutter_localizations）：非中文系统
  下日期选择器等 Material 组件不再与中文业务文案混杂

### 修复（Fixed）
- **WS 增量协议丢帧自愈**：慢消费者丢一帧 diff 后原需等 30 帧周期 full
  重同步（约 60s）才能恢复，期间任务列表静默停滞——现在丢帧即主动断开
  重连（防抖 1s、跳过退避），由 Serve 首帧的 torrents_full 立即对齐；
  任务抽屉在 WS 不可达窗口内增加 REST 兜底拉取（打开即拉一次）
- GORM `ErrRecordNotFound` 判定 3 处改用 `errors.Is`（转移历史/考核/勋章
  not-found 误报为真实错误的缺陷）
- 媒体代理无超时挂起：补 60s 总超时 + 30s 响应头超时
- 前端 http 层错误文案接入 i18n（英文界面不再混中文）；401 处理补
  redirect 回跳、并发去重、user 快照清理；SSE 流 401 与拦截器同语义
- llm_gateway/notification/servarr 5 处内部错误信息泄漏收敛

### 数据 / 可观测性（Data & Ops）
- RSS 条目与插件日志补 30 天 TTL 清理（原先无限膨胀）
- 新增 readiness 探针 `GET /api/v1/system/health/ready`（DB 连通检查，
  不可用返 503；liveness `/health` 行为不变）
- 日志级别支持 `LOG_LEVEL` 环境变量（debug|info|warn|error）
- **备份导出加密**：导出时可设口令（PBKDF2-SHA256×310k + AES-256-GCM 信封），
  导入自动识别加密备份并提示输口令；旧明文备份兼容导入

### 可访问性（Accessibility）
- **全站可点击 div 补齐键盘可达**：24 个组件/页面 37 处 `<div @click>` 接入
  `v-a11y-button` 全局指令（role=button + tabindex=0 + Enter/Space 触发 click），
  键盘与读屏用户此前完全无法操作的卡片/列表项全部可用

### 测试（Testing）
- E2E 从 3 条扩到 8 条：登录失败、登出（TokenVersion 失效链路）、
  i18n 切换持久化、订阅建档-列表-UI 删除（含确认框）
- **修复 mock qB 的 rid 协议 bug**：曾用 torrents.length 当 rid，添加种子后
  长度恰好等于上一轮返回值时被误判"无增量"→ 任务永不出现（全量套件必现、
  单跑碰不到的经典顺序依赖）；改为状态变化单调 +1，对齐真实 qB 语义
- 数据库迁移升级为版本化框架：`schema_migrations` 表 + 按序执行恰好一次 +
  失败事务回滚；历史订阅布尔回填收编为迁移 0001（老库 SystemConfig 标记兼容），
  新增 4 个迁移行为测试（幂等/兼容/版本递增/失败原子性）
- 首批 Fuzz 测试落地（ParseBytes / ParseClaimPair，281 万+ 执行 0 crash）；
  **顺带修复真实溢出**：`ParseBytes("999… TB")` 超大数值经 float64×单位
  换算转 int64 翻转为负数（体积显示为负、做差异常），现钳制到 MaxInt64；
  附 ParseBytes / SumBytes 基准（~3.1µs / ~4.5µs 留档对比）
- 前端 lint 升级：ESLint 9 flat config 接入 @typescript-eslint（no-explicit-any
  等 5 条 warn）+ Prettier（printWidth 120），存量 0 error、231 warn 渐进清零；
  `npm run format` / `format:check` 一键格式化

### CI/CD
- CI 加并发去重（同分支新 push 取消旧运行）、全 job 超时、最小权限声明
- 新增 Dependabot（gomod/npm/pub/docker/actions 每周依赖更新 PR）
- Agent 二进制回归 CI 构建发布（此前为本机构建，供应链不可审计）
- update-manifest 校验新增：PENDING 占位符拦截 + 多端同 URL 拦截已生效
- 鸿蒙构建 chewie 本地 checkout 路径参数化（-ChewieOhosPath /
  PTP_CHEWIE_OHOS_PATH），换机器不再需要手改仓库文件
- 镜像供应链收尾：docker build-push-action 开启 SBOM + provenance(mode=max)
  输出，cosign keyless 签名（digest 级），Trivy 扫描不再限 tag 构建——
  dev 镜像同样被扫；`make test-frontend` 实跑 npm test + typecheck，
  sdk-release 发布前先过 npm test（发布门禁前移）

### 文档（Docs）
- 新增《快速开始》用户指南（取 Cookie 图解步骤、FAQ、反馈渠道）

## 1.03.19 — 日期未记录

浏览器扩展改为好学账号登录（与 Web/移动端同一账号体系）；JWT Bearer +
/auth/refresh 滑动续期；插件 2.6.0 Cookie 自动同步保活闭环。详见 manifest。

## 1.03.18 — 日期未记录

云盘 STRM 一条龙补齐 + 自动化链路修复；补鸿蒙 hap + iOS ipa 发布产物。

（更早版本见 update-manifest.json 历史 releaseNotes）
