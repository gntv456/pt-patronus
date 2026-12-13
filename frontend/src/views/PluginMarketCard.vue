<!--
  SPDX-License-Identifier: AGPL-3.0-or-later
  Copyright (C) 2026 The PTPatronus Authors

  插件市场的一张卡。
  - 与已安装列表共用一套状态语言（见 pluginMarketStatus.ts）：左上一个语义色点 + 一句结论。
  - 去掉不携带信息的彩色首字母头像——它比插件名还显眼，却什么都说明不了。
  - 元信息（信任、分类、安装数）降为一行灰字，不再用四个等权重的标签抢注意力；
    唯一的强调色留给主操作按钮。
  - 「分身」只在已安装的插件上才有意义，所以只在那时出现。
-->

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { Download, Setting, Star, StarFilled } from '@element-plus/icons-vue'
import type { PluginMarketItem } from '@/api/plugin'
import { marketInstallLabel, shortSource } from './pluginsHelpers'
import { canInstallMarketItem } from './pluginsHelpers'
import { marketCardStatus, trustKey } from './pluginMarketStatus'

const props = defineProps<{
  item: PluginMarketItem
  installing: string
}>()

const emit = defineEmits<{
  (e: 'install', id: string): void
  (e: 'toggle-favorite', item: PluginMarketItem): void
  (e: 'open-instances', id: string): void
}>()

const { t } = useI18n()

const status = computed(() => marketCardStatus(props.item, t))

const install = computed(() => ({
  disabled: !canInstallMarketItem(props.item),
  loading: props.installing === props.item.id,
  label: marketInstallLabel(props.item),
}))

const favKey = computed(() => (props.item.favorited ? 'pms.unfav' : 'pms.fav'))

/** 发布者优先用发布者名，其次作者，再退到来源仓库——总得说出这东西是谁给的。 */
const publisher = computed(() => {
  const it = props.item
  const named = it.publisher?.name || it.author || shortSource(it.source)
  return named || t('pms.unknown')
})

/** 元信息行：用「 · 」连起来的一行灰字，代替四个标签。 */
const meta = computed(() => {
  const it = props.item
  const parts = [`v${it.version}`, t(trustKey(it.trust_level))]
  if (it.category) parts.push(it.category)
  if (it.install_count) {
    parts.push(t('plu.mk.installs', { n: it.install_count }))
  }
  return parts.join(' · ')
})

const dotTitle = computed(() => t(trustKey(props.item.trust_level)))
const noteTitle = computed(() => status.value.note || '')
const toneCls = computed(() => `mcard--${status.value.tone}`)
const starOf = computed(() => (props.item.favorited ? StarFilled : Star))
</script>

<template>
  <article class="mcard solid-card solid-card-hover" :class="toneCls">
    <div class="mcard-head">
      <span class="mcard-dot" :title="dotTitle" aria-hidden="true" />
      <div class="mcard-title">
        <div class="mcard-name" :title="item.name">{{ item.name }}</div>
        <div class="mcard-publisher" :title="publisher">{{ publisher }}</div>
      </div>
      <el-button
        text
        size="small"
        class="mcard-fav"
        :aria-label="t(favKey)"
        :aria-pressed="item.favorited"
        @click="emit('toggle-favorite', item)"
      >
        <el-icon><component :is="starOf" /></el-icon>
      </el-button>
    </div>

    <p class="mcard-desc">{{ item.description || t('pms.noDesc') }}</p>

    <p v-if="status.note" class="mcard-note" :title="noteTitle">
      {{ status.note }}
    </p>

    <div class="mcard-meta">{{ meta }}</div>

    <div class="mcard-foot">
      <span class="mcard-state">{{ status.label }}</span>
      <el-button
        v-if="item.installed"
        size="small"
        text
        :icon="Setting"
        class="mcard-inst"
        @click="emit('open-instances', item.id)"
      >
        {{ t('pms.instances') }}
      </el-button>
      <el-button
        size="small"
        type="primary"
        :icon="Download"
        :disabled="install.disabled"
        :loading="install.loading"
        @click="emit('install', item.id)"
      >
        {{ install.label }}
      </el-button>
    </div>
  </article>
</template>

<style scoped src="./PluginMarketCard.css"></style>
