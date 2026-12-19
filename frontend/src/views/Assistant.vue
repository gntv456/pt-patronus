<!--
  SPDX-License-Identifier: AGPL-3.0-or-later
  Copyright (C) 2026 The PTPatronus Authors
-->

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { agentApi, type AgentConfig, type ToolCatalogEntry, type AgentStats } from '@/api/agent'
import { useAgentChat, type Unit } from '@/composables/useAgentChat'
import { useAuthStore } from '@/stores/auth'
import EmptyState from '@/components/EmptyState.vue'
import SptIcon from '@/components/SptIcon.vue'
import { useQueryState } from '@/composables/useUrlState'
import { useFeedback } from '@/composables/useFeedback'
import { allowAllToggleBlocked, cfgReadFailText, toolsReadFailText } from './assistantHelpers'

const { t, locale } = useI18n()
// /agent/* 除 GET /config 外全是 RequireAdmin：非管理员进这个页只会拿到满屏 403，
// 故按 auth.isAdmin 收口入口（与 Workflow/NasServer 的页内守卫同一惯例）。
const auth = useAuthStore()
const scroller = ref<HTMLElement | null>(null)
// 会话与流式聊天逻辑抽出为 composable（useAgentChat）。
const {
  conversations,
  convWindow,
  activeId,
  messages,
  loadingMsgs,
  units,
  input,
  sending,
  pending,
  loadConversations,
  selectConversation,
  newConversation,
  send,
  stop,
} = useAgentChat(() => scroller.value)

const feedback = useFeedback()
const cfgTab = ref('settings')
// 配置表单的五个英文标签按当前语言统一文案（审查 Medium；不新增 i18n key）。
const cfgLabels = computed(() =>
  locale.value.startsWith('zh')
    ? { provider: '服务商', apiKey: 'API 密钥', baseUrl: '接口地址', temperature: '随机度', maxTokens: '最大 Token 数' }
    : { provider: 'Provider', apiKey: 'API Key', baseUrl: 'Base URL', temperature: 'Temperature', maxTokens: 'Max Tokens' },
)
// 会话 ID 写回 URL query（c），支持刷新 / 分享恢复。
const convQuery = useQueryState('c', '')
let restoringConv = true
watch(activeId, (id) => {
  if (restoringConv) return
  convQuery.value = id == null ? '' : String(id)
})

function onKey(e: KeyboardEvent) {
  // 中文输入法组合期按 Enter 是选字，不是发送（审查 Medium）。
  if (e.isComposing || (e as KeyboardEvent & { keyCode?: number }).keyCode === 229) return
  if (e.key === 'Enter' && !e.shiftKey) {
    e.preventDefault()
    send()
  }
}

// 删除会话：确认 + 8s 撤销。撤销窗口内只做乐观移除，真正删除延后到窗口结束，
// 这样「撤销」能真实恢复，而不是对着已删除的后端数据撒谎。
async function onDeleteConversation(id: number) {
  const conv = conversations.value.find((c) => c.id === id)
  const name = conv?.title || t('assistant.untitledChat')
  const ok = await feedback.confirm({
    title: t('common.confirm'),
    detail: `${t('common.delete')}「${name}」？`,
    danger: true,
  })
  if (!ok) return
  const snapshot = [...conversations.value]
  conversations.value = conversations.value.filter((c) => c.id !== id)
  if (activeId.value === id) newConversation()
  let undone = false
  feedback.undo(`${t('common.delete')}「${name}」`, () => {
    undone = true
    conversations.value = snapshot
    void selectConversation(id)
  })
  await new Promise((r) => setTimeout(r, 8000))
  if (undone) return
  try {
    await agentApi.deleteConversation(id)
  } catch (e: unknown) {
    conversations.value = snapshot
    feedback.error((e as Error).message)
    return
  }
  await loadConversations()
}

// —— 配置 ——
const showConfig = ref(false)
const cfg = ref<AgentConfig>(emptyCfg())
const apiKeyInput = ref('')
const savingCfg = ref(false)
// 用量统计（配置弹窗展示；本次运行以来累计，重启清零）。
const stats = ref<AgentStats | null>(null)
// 读不出来的原因：stats=null 会让整块用量消失，和「这次运行还没有调用」同形（#297）。
const statsError = ref('')
const toolSuccessRate = computed(() => {
  if (!stats.value || stats.value.tool_calls === 0) return '—'
  return Math.round((1 - stats.value.tool_errors / stats.value.tool_calls) * 100)
})
// 工具白名单：toolAllowAll=true → enabled_tools=[]（全开，新增工具自动可用）；false → 仅勾选的可用。
const allTools = ref<ToolCatalogEntry[]>([])
// 目录读取失败的原因：非空时「启用全部工具」开关锁死（空目录会被存成全开）。
const toolsError = ref('')
const toolAllowAll = ref(true)
const enabledSet = ref<Set<string>>(new Set())
const toolSections = computed(() => {
  const destructive: ToolCatalogEntry[] = []
  const write: ToolCatalogEntry[] = []
  const read: ToolCatalogEntry[] = []
  for (const t of allTools.value) {
    if (t.risk === 'destructive') destructive.push(t)
    else if (t.risk === 'read') read.push(t)
    else write.push(t)
  }
  return [
    { title: t('assistant.tools.destructive'), cls: 'danger', items: destructive },
    { title: t('assistant.tools.write'), cls: '', items: write },
    { title: t('assistant.tools.read'), cls: '', items: read },
  ].filter((s) => s.items.length > 0)
})
function toggleTool(name: string, checked: boolean) {
  const s = new Set(enabledSet.value)
  if (checked) s.add(name)
  else s.delete(name)
  enabledSet.value = s
}
function onToggleAllowAll(v: boolean) {
  // 目录没读出来时这一改会把白名单存成全开（见 assistantHelpers 里的说明）。
  if (allowAllToggleBlocked(toolsError.value)) return
  toolAllowAll.value = v
  // 从「全开」切到「自选」时，默认全部勾上，让用户从全启用开始按需收窄。
  if (!v && enabledSet.value.size === 0) enabledSet.value = new Set(allTools.value.map((t) => t.name))
}
function emptyCfg(): AgentConfig {
  return {
    enabled: false,
    provider: 'openai',
    base_url: 'https://api.openai.com/v1',
    model: 'gpt-4o-mini',
    temperature: 0.3,
    max_tokens: 2048,
    enable_thinking: true,
    max_iterations: 12,
    system_prompt: '',
    enabled_tools: [],
    api_key_configured: false,
  }
}
async function openConfig() {
  try {
    cfg.value = await agentApi.getConfig()
  } catch (e: unknown) {
    ElMessage.error(cfgReadFailText((e as Error).message))
    return
  }
  apiKeyInput.value = ''
  toolsError.value = ''
  try {
    allTools.value = await agentApi.tools()
  } catch (e: unknown) {
    allTools.value = []
    toolsError.value = (e as Error).message || t('common.unknownReason')
  }
  try {
    stats.value = await agentApi.stats()
    statsError.value = ''
  } catch (e: unknown) {
    stats.value = null
    statsError.value = (e as Error).message || t('common.unknownReason')
  }
  // enabled_tools 为空 = 全开；否则按显式清单勾选。
  if (cfg.value.enabled_tools.length === 0) {
    toolAllowAll.value = true
    enabledSet.value = new Set(allTools.value.map((t) => t.name))
  } else {
    toolAllowAll.value = false
    enabledSet.value = new Set(cfg.value.enabled_tools)
  }
  showConfig.value = true
}
async function saveConfig() {
  savingCfg.value = true
  try {
    const payload: any = { ...cfg.value, enabled_tools: toolAllowAll.value ? [] : [...enabledSet.value] }
    if (apiKeyInput.value.trim()) payload.api_key = apiKeyInput.value.trim()
    await agentApi.setConfig(payload)
    ElMessage.success(t('assistant.configSaved'))
    showConfig.value = false
  } catch (e: unknown) {
    ElMessage.error((e as Error).message || t('common.saveFailed'))
  } finally {
    savingCfg.value = false
  }
}

onMounted(async () => {
  if (auth.isAdmin) await loadConversations()
  const c = convQuery.value
  if (c && /^\d+$/.test(c)) await selectConversation(Number(c))
  restoringConv = false
})
</script>

<template>
  <div class="page">
    <!-- 非管理员：入口收成一句说明，不给「暂无会话」的死胡同，也不发必然 403 的请求 -->
    <EmptyState
      v-if="!auth.isAdmin"
      :title="t('assistant.adminOnly')"
      :description="t('assistant.adminOnlyDesc')"
    />
    <div v-else class="layout">
      <!-- 会话侧栏 -->
      <aside class="solid-card sidebar">
        <div class="side-head">
          <span>{{ t('assistant.conversations') }}</span>
          <div class="side-actions">
            <el-button size="small" type="primary" @click="newConversation">{{ t('assistant.newChat') }}</el-button>
            <el-button size="small" :aria-label="t('assistant.configTitle')" @click="openConfig">
              <SptIcon name="gear" :size="16" aria-hidden="true" />
            </el-button>
          </div>
        </div>
        <div class="conv-list">
          <div v-if="convWindow.truncated" class="conv-note">
            {{
              convWindow.total == null
                ? t('assistant.convsTruncatedUnknown', { n: convWindow.shown })
                : t('assistant.convsTruncated', { n: convWindow.shown, total: convWindow.total })
            }}
          </div>
          <div
            v-a11y-button
            v-for="c in conversations"
            :key="c.id"
            class="conv-item"
            :class="{ active: c.id === activeId }"
            @click="selectConversation(c.id)"
          >
            <span class="conv-title">{{ c.title || t('assistant.untitledChat') }}</span>
            <el-button
              class="conv-del"
              size="small"
              link
              :aria-label="t('common.delete')"
              @click.stop="onDeleteConversation(c.id)"
            >
              <SptIcon name="trash" :size="14" aria-hidden="true" />
            </el-button>
          </div>
          <EmptyState v-if="!conversations.length" :title="t('assistant.noConversations')" />
        </div>
      </aside>

      <!-- 对话区 -->
      <section class="solid-card chat">
        <div ref="scroller" class="msg-list">
          <template v-if="!units.length && !pending">
            <EmptyState :title="t('assistant.chatTitle')" :description="t('assistant.chatSub')" />
          </template>
          <template v-for="u in units" :key="u.id">
            <!-- 用户 -->
            <div v-if="u.data.kind === 'user'" class="row user">
              <div class="bubble user-bubble">{{ u.data.content }}</div>
            </div>
            <!-- 助手 -->
            <div v-else-if="u.data.kind === 'assistant'" class="row assistant">
              <div class="bubble assistant-bubble">
                <details v-if="u.data.reasoning" class="reasoning">
                  <summary><SptIcon name="brain" :size="14" aria-hidden="true" /> {{ t('assistant.reasoning') }}</summary>
                  <pre>{{ u.data.reasoning }}</pre>
                </details>
                <div class="content">{{ u.data.content }}</div>
              </div>
            </div>
            <!-- 工具步骤 -->
            <div v-else class="row assistant">
              <div class="tool-step">
                <details>
                  <summary><SptIcon name="wrench" :size="14" aria-hidden="true" /> {{ t('assistant.toolCalls', { n: (u.data as any).calls.length }) }}</summary>
                  <div v-for="(t, i) in (u.data as any).calls" :key="i" class="tool-item">
                    <div class="tool-name">{{ t.name }}</div>
                    <pre class="tool-args">{{ t.arguments }}</pre>
                    <pre v-if="t.result" class="tool-result">{{ t.result }}</pre>
                  </div>
                </details>
              </div>
            </div>
          </template>
          <!-- 实时 -->
          <div v-if="pending" class="row assistant">
            <div class="bubble assistant-bubble">
              <details v-if="(pending.data as any).reasoning" class="reasoning">
                <summary><SptIcon name="brain" :size="14" aria-hidden="true" /> {{ t('assistant.reasoning') }}</summary>
                <pre>{{ (pending.data as any).reasoning }}</pre>
              </details>
              <div class="content">{{ (pending.data as any).content || '…' }}</div>
            </div>
          </div>
        </div>
        <div class="composer">
          <textarea
            v-model="input"
            class="input"
            rows="2"
            :placeholder="t('assistant.inputPlaceholder')"
            :aria-label="t('assistant.inputPlaceholder')"
            @keydown="onKey"
          />
          <el-button v-if="!sending" type="primary" @click="send" :disabled="!input.trim()">{{
            t('assistant.send')
          }}</el-button>
          <el-button v-else type="danger" @click="stop">{{ t('assistant.stop') }}</el-button>
        </div>
      </section>
    </div>

    <!-- 配置 -->
    <el-dialog v-model="showConfig" :title="t('assistant.configTitle')" width="min(560px, 92vw)">
      <el-form :model="cfg" label-width="120px" size="small">
        <el-tabs v-model="cfgTab">
          <el-tab-pane :label="t('assistant.configTitle')" name="settings">
        <el-form-item :label="t('rss.f.enabled')"><el-switch v-model="cfg.enabled" /></el-form-item>
        <el-form-item :label="cfgLabels.provider">
          <el-select v-model="cfg.provider" style="width: 100%">
            <el-option :label="t('assistant.providerOpenAI')" value="openai" />
            <el-option :label="t('assistant.providerAnthropic')" value="anthropic" />
          </el-select>
        </el-form-item>
        <el-form-item :label="cfgLabels.apiKey">
          <el-input
            v-model="apiKeyInput"
            type="password"
            show-password
            :placeholder="cfg.api_key_configured ? t('assistant.apiKeySet') : t('assistant.apiKeyPrompt')"
          />
        </el-form-item>
        <el-form-item :label="cfgLabels.baseUrl"
          ><el-input v-model="cfg.base_url" placeholder="https://api.openai.com/v1"
        /></el-form-item>
        <el-form-item :label="t('assistant.model')"
          ><el-input v-model="cfg.model" placeholder="gpt-4o-mini / deepseek-chat / claude-sonnet-5"
        /></el-form-item>
        <el-form-item :label="t('assistant.deepThinking')"
          ><el-switch v-model="cfg.enable_thinking" /><span class="hint">{{
            t('assistant.deepThinkingHint')
          }}</span></el-form-item
        >
        <el-form-item :label="cfgLabels.temperature"
          ><el-input-number v-model="cfg.temperature" :min="0" :max="2" :step="0.1"
        /></el-form-item>
        <el-form-item :label="cfgLabels.maxTokens"
          ><el-input-number v-model="cfg.max_tokens" :min="256" :step="256"
        /></el-form-item>
        <el-form-item :label="t('assistant.maxIterations')"
          ><el-input-number v-model="cfg.max_iterations" :min="1" :max="30"
        /></el-form-item>
        <el-form-item :label="t('assistant.systemPrompt')"
          ><el-input v-model="cfg.system_prompt" type="textarea" :rows="4"
        /></el-form-item>
          </el-tab-pane>
          <el-tab-pane :label="t('assistant.toolPerms')" name="tools">
            <el-form-item :label="t('assistant.toolPerms')">
          <div class="tool-perms">
            <el-switch
              :model-value="toolAllowAll"
              :disabled="allowAllToggleBlocked(toolsError)"
              @update:model-value="(v: any) => onToggleAllowAll(v as boolean)"
            />
            <span class="hint" :class="{ 'hint-warn': !!toolsError }">{{
              toolsReadFailText(toolsError, t('assistant.allToolsHint'))
            }}</span>
            <div v-if="!toolAllowAll" class="tool-groups">
              <div v-for="(sec, i) in toolSections" :key="i" class="tool-group">
                <div class="tool-group-title" :class="sec.cls">{{ sec.title }}</div>
                <el-checkbox
                  v-for="t in sec.items"
                  :key="t.name"
                  :model-value="enabledSet.has(t.name)"
                  @update:model-value="(v: any) => toggleTool(t.name, v as boolean)"
                >
                  <span class="tool-label">{{ t.name }}</span>
                  <span class="tool-desc">{{
                    t.risk === 'destructive' ? t.risk_note || t.description : t.description
                  }}</span>
                </el-checkbox>
              </div>
            </div>
          </div>
        </el-form-item>
          </el-tab-pane>
          <el-tab-pane :label="t('assistant.stats.usage')" name="stats">
            <el-form-item v-if="!stats && statsError" :label="t('assistant.stats.usage')">
          <span class="stat-warn">{{ t('assistant.stats.readFailed', { reason: statsError }) }}</span>
        </el-form-item>
        <el-form-item v-if="stats" :label="t('assistant.stats.usage')">
          <div class="stats-grid">
            <div class="stat">
              <span class="stat-num">{{ stats.total_requests }}</span
              ><span class="stat-label">{{ t('assistant.stats.requests') }}</span>
            </div>
            <div class="stat">
              <span class="stat-num">{{ stats.total_input_tokens + stats.total_output_tokens }}</span
              ><span class="stat-label">Token</span>
            </div>
            <div class="stat">
              <span class="stat-num">${{ stats.total_cost_usd.toFixed(4) }}</span
              ><span class="stat-label">{{ t('assistant.stats.cost') }}</span>
            </div>
            <div class="stat">
              <span class="stat-num">{{ stats.avg_latency_ms }}ms</span
              ><span class="stat-label">{{ t('assistant.stats.avgLatency') }}</span>
            </div>
            <div class="stat">
              <span class="stat-num">{{ stats.error_count }}</span
              ><span class="stat-label">{{ t('assistant.stats.errors') }}</span>
            </div>
            <div class="stat">
              <span class="stat-num">{{ stats.rate_limit_count }}</span
              ><span class="stat-label">{{ t('assistant.stats.rateLimited') }}</span>
            </div>
            <div class="stat">
              <span class="stat-num">{{ stats.tool_calls }}</span
              ><span class="stat-label">{{ t('assistant.stats.toolCalls') }}</span>
            </div>
            <div class="stat">
              <span class="stat-num">{{ toolSuccessRate }}%</span
              ><span class="stat-label">{{ t('assistant.stats.toolSuccess') }}</span>
            </div>
          </div>
        </el-form-item>
          </el-tab-pane>
        </el-tabs>
      </el-form>
      <template #footer>
        <el-button @click="showConfig = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" :loading="savingCfg" @click="saveConfig">{{ t('common.save') }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped src="./Assistant.css"></style>
