# 对标 MoviePilot v3 的产品差距分析

日期：2026-11-19
参照：jxxghp/MoviePilot 分支 v3（v3.2.8），一手资料来自其 GitHub 仓库 `README.md`、`docs/v2-to-v3-overview.md`、`docs/mcp-api.md`；本地另有 v2.14.1 源码与插件仓库（v1 142 / v2 91 插件）交叉印证。
说明：MP 是「影视自动化」赛道，PTPatronus 是「PT 站点管理+插件生态」赛道，定位不同。本报告只提取**机制层面**可借鉴点，不盲目对标功能数量。

---

## 一、我们已具备、无需改（避免重复造轮子）

| MP v3 机制 | 我们的对应 | 结论 |
|---|---|---|
| 网页首启创建管理员、不写初始密码到环境变量 | docker-compose 模板 `CHANGE_ME_BEFORE_DEPLOY` 强制改密 + 首启向导 | 已覆盖 |
| 可靠事件（重启不漏通知） | notice 状态机 LastSince/Recover + 外发重试 | 已覆盖（前几轮整改） |
| 数据保留期设置 | 签到/站点快照/插件日志/通知四类 TTL 清理已接线 cron | 已覆盖 |
| 媒体来源统一 `media_source+id` | `MediaSourceProvider` + media_source_id 错误码 | 已有雏形 |
| MCP 端点 | 我们有 Agent/MCP 相关能力（见 agent 包） | 已有 |
| Redis/PostgreSQL 可选 | SQLite(纯Go) + PostgreSQL 双驱动 | 已覆盖 |

## 二、对标发现的真实差距

### D1（已整改）迁移前自动备份 —— 高

MP v3：「数据库结构迁移前可以自动创建备份」「备份管理、恢复校验」。我们：`db.Open` 直接 AutoMigrate + RunMigrations，**迁移前无任何物理快照**；而项目反复强调 `./data` 目录删除即丢失全部站点 Cookie/凭据。这是数据资产安全的实质缺口。

**整改**：新增 `backend/internal/db/migration_snapshot.go`，在 AutoMigrate 前用 SQLite `VACUUM INTO` 生成事务一致性物理快照到 `data/backups/pre-migration/`，保留最近 5 份；空库跳过、快照失败仅告警不阻断启动。3 项单测覆盖（空库跳过 / 快照含迁移前数据且不被后续变更污染 / trim 保留 5 份）。

### D2（复核：部分具备，运行时尚未接通）插件虚拟分身 / 来源绑定 —— 中

MP v3：同一插件源码可创建多个独立实例（配置/数据/事件隔离），记录来源市场、支持换源。

**现状（更正）**：此前的复核结论是「能力已覆盖，无需整改」，依据是 `CreatePluginInstance / DeletePluginInstance / SavePluginInstanceConfig / ReorderPluginInstances` 四个 API 与 `Plugins.vue` 的分身管理界面都已存在。该结论把「增删改查的入口存在」等同于「能力具备」，不成立：

- **数据层已具备**：`plugin_instances` 表承载每个分身独立的配置，`(plugin_id, instance_key)` 由唯一索引 `uk_plugin_inst` 在库侧兜底（此前只有应用层先查后建，并发下会落下同名分身）。
- **运行时未接通**：运行路径只读 `plugin_states.config_json`，没有任何代码读取分身配置。建出来的分身目前只是库里的一行——`Manager.runtime(id, cfg)` 按插件 ID 取配置，定时任务名、事件订阅、进程槽位、Host API 寻址、KV 命名空间全部以插件 ID 为键，没有实例维度。
- **对照 MP v3 的三项隔离**：配置隔离只到存储层（运行时不读）；数据（KV）与事件完全没有实例维度——`plugin_kvs` 唯一键是 `(plugin_id, key)`，两个分身共用一个 key 空间。

**剩余工作**（未做，需要先定运行时模型）：一实例一进程还是单进程内多实例、实例标识用自增 ID 还是 `instance_key`、`plugin_kvs` 唯一键是否加实例列（涉及存量数据归属）。这三项定了才谈得上接通。

顺带修掉的两个分身缺陷：切换启用态此前会把分身配置覆盖成空对象（契约已改为「没传 config = 不改配置」）；同名校验改为库侧唯一索引兜底，老库升级前先去重。

### D3（已整改）Agent 敏感设置二次确认 —— 中

MP v3：「读取敏感设置时需要宿主二次确认，避免模型直接获取密钥」。

**差距**：我们的 MCP 风险模型原只有 `read/write/destructive`，确认闸门仅由 destructive 驱动；若工具读取私信/Cookie/密钥等敏感数据，无法要求二次确认。

**整改**：新增 `mcp.RiskSensitive` 风险级别；`ToolRegistry.confirmMeta` 同时识别 destructive 与 sensitive；agent 执行层确认事件携带对应风险等级。将 `site_messages`（读 PT 站私信正文）标为 sensitive。新增 2 项单测：拒绝后 handler 不执行、批准后执行且确认事件带 sensitive 级别——全通过。

### D4（复核：不适配，不盲改）分类策略 revision 版本化 —— 低

MP v3 的「自动分类策略」是影视自动化特有概念（把媒体按规则归入目录）。我们对应的是种子过滤器规则（filter rules），无「发布前影响分析」的使用场景，且规模较小。判定不适配，不盲目移植。

## 三、结论

对标 v3 后整改两项：①迁移前数据库快照（数据资产安全）；②Agent 敏感读取二次确认（D3）。复核两项：插件分身（D2）只有数据层、运行时尚未接通，此前「已完整具备」的结论不成立，已更正；分类策略版本化（D4）属 MP 影视自动化特有概念与我不适配。逐项都有证据与结论，不盲目移植功能数量。
