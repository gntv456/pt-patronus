<!--
  SPDX-License-Identifier: AGPL-3.0-or-later
  Copyright (C) 2026 The PTPatronus Authors
-->

<script setup lang="ts">
// VirtualList — 零依赖定高虚拟列表（阶段 1）
//
// 把 O(n) DOM 降到 O(视口)：只渲染可见区间 + overscan 缓冲。
// 不引入 @tanstack/virtual，避免新依赖；范围计算抽成纯函数便于单测。
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { computeRange } from './virtualListRange'

const props = withDefaults(
  defineProps<{
    items: readonly unknown[]
    itemHeight?: number
    overscan?: number
    height?: number | string
    /** 视口的无障碍名称；调用方可传本地化文案，默认就地中文（不新增 i18n key）。 */
    ariaLabel?: string
  }>(),
  { itemHeight: 48, overscan: 6, height: '100%', ariaLabel: '可滚动列表，使用方向键浏览条目' },
)
const viewport = ref<HTMLElement | null>(null)
const scrollTop = ref(0)
const viewportH = ref(400)
let ro: ResizeObserver | null = null

function onScroll(e: Event) { scrollTop.value = (e.target as HTMLElement).scrollTop }

// 键盘可达：焦点落在视口后，Home/End/方向键/PageUp/PageDown 都能移动滚动位置，
// 从而把视口外条目带进 DOM（配合 list/listitem 语义，读屏可感知条目序号与总数）。
function onKeydown(e: KeyboardEvent) {
  const el = viewport.value
  if (!el) return
  const max = Math.max(0, totalHeight.value - el.clientHeight)
  let next: number | null = null
  switch (e.key) {
    case 'Home': next = 0; break
    case 'End': next = max; break
    case 'ArrowDown': next = el.scrollTop + props.itemHeight; break
    case 'ArrowUp': next = el.scrollTop - props.itemHeight; break
    case 'PageDown': next = el.scrollTop + el.clientHeight; break
    case 'PageUp': next = el.scrollTop - el.clientHeight; break
    default: return
  }
  e.preventDefault()
  const clamped = Math.min(max, Math.max(0, next))
  el.scrollTop = clamped
  scrollTop.value = clamped
}

const range = computed(() =>
  computeRange(scrollTop.value, viewportH.value, props.itemHeight, props.overscan, props.items.length),
)
const visible = computed(() =>
  props.items.slice(range.value.start, range.value.end).map((item, i) => ({ item, index: range.value.start + i })),
)
const totalHeight = computed(() => props.items.length * props.itemHeight)
const heightStyle = computed(() => (typeof props.height === 'number' ? `${props.height}px` : props.height))

onMounted(() => {
  if (!viewport.value) return
  viewportH.value = viewport.value.clientHeight || 400
  if (typeof ResizeObserver !== 'undefined') {
    ro = new ResizeObserver(() => { viewportH.value = viewport.value?.clientHeight || 400 })
    ro.observe(viewport.value)
  }
})
onBeforeUnmount(() => ro?.disconnect())

// 数据变短时把滚动位置夹回合法范围，避免空白区
watch(() => props.items.length, (n) => {
  if (viewport.value && scrollTop.value > n * props.itemHeight) {
    scrollTop.value = Math.max(0, n * props.itemHeight - viewportH.value)
    viewport.value.scrollTop = scrollTop.value
  }
})
</script>

<template>
  <div
    ref="viewport"
    class="virtual-list"
    :style="{ height: heightStyle }"
    tabindex="0"
    role="region"
    :aria-label="ariaLabel"
    @scroll.passive="onScroll"
    @keydown="onKeydown"
  >
    <div :style="{ height: totalHeight + 'px', position: 'relative' }">
      <div :style="{ transform: `translateY(${range.padTop}px)` }" role="list">
        <div
          v-for="row in visible"
          :key="row.index"
          role="listitem"
          :aria-posinset="row.index + 1"
          :aria-setsize="items.length"
          :style="{ height: itemHeight + 'px', boxSizing: 'border-box' }"
        >
          <slot :item="row.item" :index="row.index" />
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.virtual-list { overflow-y: auto; overflow-x: hidden; -webkit-overflow-scrolling: touch; }
.virtual-list:focus-visible { outline: 2px solid var(--color-primary); outline-offset: -2px; }
</style>
