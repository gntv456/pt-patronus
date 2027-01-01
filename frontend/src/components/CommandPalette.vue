<!--
  SPDX-License-Identifier: AGPL-3.0-or-later
  Copyright (C) 2026 The PTPatronus Authors
-->

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import SptIcon from '@/components/SptIcon.vue'

const { t } = useI18n()

// 键位按平台显示，与顶栏保持一致。
const isMac = /Mac|iP(hone|ad|od)/.test(
  typeof navigator === 'undefined' ? '' : navigator.userAgent || navigator.platform,
)
const shortcutKey = isMac ? '⌘K' : 'Ctrl K'

export interface PaletteItem {
  name: string
  label: string
  icon?: string
  group?: string
  /** 额外别名（PT 黑话等），参与 fuzzy */
  aliases?: string[]
  desc?: string
  /** 自定义动作；无则 router.push({ name }) */
  action?: () => void
  /** 仅在用户搜索或最近访问过时显示 */
  sidebar?: boolean
}

const props = defineProps<{
  modelValue: boolean
  items: PaletteItem[]
  settingsOnly?: boolean
  recent?: string[]
}>()

const emit = defineEmits<{
  'update:modelValue': [boolean]
}>()

const placeholder = computed(() => t(props.settingsOnly ? 'cpa.findSettings' : 'cpa.placeholder'))
const router = useRouter()
const query = ref('')
const active = ref(0)
const inputRef = ref<HTMLInputElement | null>(null)
const dialog = ref<HTMLDialogElement>()
const list = ref<HTMLElement>()
let followSelection = false

function revealSelection() {
  if (followSelection) list.value?.querySelector('.active')?.scrollIntoView({ block: 'nearest' })
}

function stopFollowing() {
  followSelection = false
}

// 字号、换行或视口改变时，第一次滚动后的选项位置可能已经过期。
watch(list, (el, _, onCleanup) => {
  followSelection = false
  if (!el || typeof ResizeObserver === 'undefined') return
  const observer = new ResizeObserver(revealSelection)
  observer.observe(el)
  const options = el.querySelector('ul')
  if (options) observer.observe(options)
  onCleanup(() => observer.disconnect())
})

const open = computed({
  get: () => props.modelValue,
  set: (v: boolean) => emit('update:modelValue', v),
})

/** 简易 fuzzy：子序列匹配 + 前缀/包含加权；返回 score（越大越好），0=不匹配 */
function score(text: string, q: string): number {
  if (!q) return 1
  const t = text.toLowerCase()
  const s = q.toLowerCase().trim()
  if (!s) return 1
  if (t === s) return 1000
  if (t.startsWith(s)) return 800 - s.length
  if (t.includes(s)) return 500 - t.indexOf(s)
  // 子序列
  let ti = 0
  let gaps = 0
  let last = -1
  for (const ch of s) {
    const found = t.indexOf(ch, ti)
    if (found < 0) return 0
    if (last >= 0) gaps += found - last - 1
    last = found
    ti = found + 1
  }
  return Math.max(1, 200 - gaps * 3)
}

function itemScore(item: PaletteItem, q: string): number {
  if (!q.trim()) {
    // 空查询：最近访问靠前
    const ri = (props.recent || []).indexOf(item.name)
    if (ri >= 0) return 1000 - ri
    return 1
  }
  let best = score(item.label, q)
  // Internal IDs can contain unrelated subsequences (e.g. SSH in settings-schedule).
  if (item.name.toLowerCase().includes(q.trim().toLowerCase())) {
    best = Math.max(best, score(item.name, q))
  }
  if (item.group) best = Math.max(best, score(item.group, q) * 0.4)
  if (item.desc) best = Math.max(best, score(item.desc, q) * 0.5)
  for (const a of item.aliases || []) {
    best = Math.max(best, score(a, q))
  }
  return best
}

const filtered = computed(() => {
  const q = query.value
  const empty = !q.trim()
  const scored = props.items
    .filter((it) => !empty || !it.sidebar || props.recent?.includes(it.name))
    .map((it) => ({ it, sc: itemScore(it, q) }))
    .filter((x) => x.sc > 0)
    .sort((a, b) => b.sc - a.sc)
  return scored.slice(0, 30).map((x) => x.it)
})

// listbox / combobox 的 aria-activedescendant 指向当前高亮选项。
const activeOptionId = computed(() => (filtered.value.length ? `cp-option-${active.value}` : undefined))

watch(filtered, () => {
  followSelection = false
  active.value = 0
  if (list.value) list.value.scrollTop = 0
})

watch(open, async (visible) => {
  if (!visible) {
    dialog.value?.close()
    return
  }
  query.value = ''
  active.value = 0
  await nextTick()
  if (!open.value) return
  dialog.value?.showModal()
  inputRef.value?.focus()
})

function description(item: PaletteItem) {
  if (!query.value.trim() && props.recent?.includes(item.name)) return t('cpa.recent')
  const prefix = `${item.label} · `
  const detail = item.desc?.startsWith(prefix)
    ? item.desc.slice(prefix.length)
    : item.desc
  return [item.sidebar && item.group, detail].filter(Boolean).join(' · ')
}

function close() {
  open.value = false
}

function clear() {
  query.value = ''
  inputRef.value?.focus()
}

function search(mode: 'media' | 'torrent' = 'torrent') {
  const keyword = query.value.trim()
  if (props.settingsOnly || !keyword) return
  close()
  router.push({ name: 'search', query: { q: keyword, keyword, mode } })
}

function run(item: PaletteItem) {
  close()
  if (item.action) item.action()
  else router.push({ name: item.name })
}

// WebKit 在候选词确认时可能先结束 composition，再发送键码 229。
function composing(e: KeyboardEvent) {
  return e.isComposing || e.keyCode === 229
}

async function onKeydown(e: KeyboardEvent) {
  if (composing(e)) return
  if (e.key === 'Tab') {
    const controls = dialog.value?.querySelectorAll<HTMLElement>('input,button')
    if (!controls?.length) return
    const index = Array.from(controls).indexOf(e.target as HTMLElement)
    const n = controls.length
    e.preventDefault()
    controls[(index + (e.shiftKey ? -1 : 1) + n) % n]?.focus()
    return
  }
  if (e.key === 'Escape') {
    e.preventDefault()
    close()
    return
  }
  if (e.target !== inputRef.value) return
  const n = filtered.value.length
  if (e.key === 'Enter') {
    e.preventDefault()
    const item = filtered.value[active.value]
    if (item) run(item)
    else search()
  } else if (n && (e.key === 'ArrowDown' || e.key === 'ArrowUp')) {
    e.preventDefault()
    followSelection = true
    active.value = (active.value + (e.key === 'ArrowDown' ? 1 : -1) + n) % n
    await nextTick()
    revealSelection()
  }
}

function onGlobalKey(e: KeyboardEvent) {
  if (props.settingsOnly) return
  if (e.defaultPrevented || composing(e) || e.altKey || e.shiftKey) return
  if (!(e.metaKey || e.ctrlKey) || e.key.toLowerCase() !== 'k') return
  e.preventDefault()
  // 保留正在编辑的表单及确认框的焦点和 Escape 行为。
  if (!open.value) {
    const modals = document.querySelectorAll('[aria-modal="true"],dialog[open]')
    if (Array.from(modals).some(el => el.getClientRects().length)) return
  }
  if (!e.repeat) open.value = !open.value
}

onMounted(() => window.addEventListener('keydown', onGlobalKey))
onUnmounted(() => window.removeEventListener('keydown', onGlobalKey))
</script>

<template>
  <Teleport to="body">
    <dialog
      v-if="open"
      ref="dialog"
      class="cp-backdrop"
      :aria-label="settingsOnly ? placeholder : t('cpa.aria')"
      @click.self="close"
      @cancel.prevent="close"
      @keydown="onKeydown"
    >
      <div class="cp-panel">
        <div class="cp-input-row">
          <div class="cp-field">
            <SptIcon name="search" :size="19" aria-hidden="true" />
            <input
              ref="inputRef"
              v-model="query"
              class="cp-input"
              type="text"
              inputmode="search"
              enterkeyhint="search"
              role="combobox"
              aria-controls="cp-list"
              aria-autocomplete="list"
              :aria-expanded="!!filtered.length"
              :aria-activedescendant="activeOptionId"
              :aria-label="placeholder"
              :placeholder="placeholder"
              autocomplete="off"
              spellcheck="false"
            />
            <button
              v-if="query"
              class="cp-clear"
              type="button"
              :aria-label="t('common.clear')"
              @click="clear"
            >
              <SptIcon name="x" :size="18" aria-hidden="true" />
            </button>
          </div>
          <button type="button" class="cp-close" @click="close">
            {{ t('common.cancel') }}
          </button>
        </div>
        <div v-if="!settingsOnly && query.trim() && filtered.length" class="cp-scopes">
          <button type="button" :aria-label="t('cpa.torrents')" @click="search()">
            <SptIcon name="search" :size="16" aria-hidden="true" />
            {{ t('cpa.torrentAction') }}
          </button>
          <button type="button" :aria-label="t('cpa.media')" @click="search('media')">
            <SptIcon name="film" :size="16" aria-hidden="true" />
            {{ t('cpa.mediaAction') }}
          </button>
        </div>
        <div
          ref="list"
          class="cp-list"
          @pointerdown="stopFollowing"
          @mousemove="stopFollowing"
          @wheel.passive="stopFollowing"
        >
          <ul id="cp-list" role="listbox" :aria-label="settingsOnly ? placeholder : t('cpa.aria')">
            <li
              v-for="(item, i) in filtered"
              :id="'cp-option-' + i"
              :key="item.name"
              class="cp-item"
              :class="{ active: i === active }"
              role="option"
              :aria-selected="i === active"
              @mousemove="active = i"
              @click="run(item)"
            >
              <GlassIcon
                v-if="item.icon"
                :name="item.icon"
                :size="28"
                class="cp-icon"
                aria-hidden="true"
              />
              <div class="cp-meta">
                <div class="cp-label">{{ item.label }}</div>
                <div v-if="item.desc || item.group" class="cp-sub">
                  {{ description(item) }}
                </div>
              </div>
              <SptIcon name="chevron-right" :size="16" aria-hidden="true" />
            </li>
          </ul>
          <div v-if="settingsOnly && !filtered.length" class="cp-empty">
            <p role="status">{{ t('cpa.noSetting') }}</p>
          </div>
          <div v-else-if="!filtered.length" class="cp-empty">
            <p role="status">{{ t('cpa.noMatch') }}</p>
            <button type="button" @click="search()">
              <SptIcon name="search" :size="18" aria-hidden="true" />
              {{ t('cpa.torrents') }}
            </button>
            <button type="button" @click="search('media')">
              <SptIcon name="film" :size="18" aria-hidden="true" />
              {{ t('cpa.media') }}
            </button>
          </div>
        </div>
        <div class="cp-footer">
          <span v-if="filtered.length"><kbd>↑↓</kbd> {{ t('cpa.select') }}</span>
          <span v-if="!settingsOnly || filtered.length">
            <kbd>Enter</kbd> {{ t(filtered.length ? 'cpa.open' : 'cpa.torrents') }}
          </span>
          <span><kbd>Esc</kbd> {{ t('common.close') }}</span>
          <span v-if="!settingsOnly" class="cp-foot-right">
            <kbd>{{ shortcutKey }}</kbd> {{ t('cpa.toggle') }}
          </span>
        </div>
      </div>
    </dialog>
  </Teleport>
</template>

<style scoped src="./CommandPalette.css"></style>
