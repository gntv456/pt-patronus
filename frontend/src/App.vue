<!--
  SPDX-License-Identifier: AGPL-3.0-or-later
  Copyright (C) 2026 The PTPatronus Authors
-->

<script setup lang="ts">
// 根组件：路由出口。深浅色主题在 main.ts 之前可按 localStorage 切换。
import { useRoute } from 'vue-router'
import { computed, watchEffect } from 'vue'
import { useI18n } from 'vue-i18n'
import zhCn from 'element-plus/es/locale/lang/zh-cn'
import en from 'element-plus/es/locale/lang/en'

const { locale, t, te } = useI18n()
const route = useRoute()
// 语言包加载后再设置标题，首次直达和切换语言也与页面一致。
watchEffect(() => {
  const key = `nav.items.${String(route.name)}`
  document.title = te(key) ? `${t(key)} · PTPatronus` : 'PTPatronus'
})
// element-plus 内置组件文案跟随应用 locale（ElConfigProvider 只需挂根上一次）
const elLocale = computed(() => (locale.value === 'en-US' ? en : zhCn))

// 首帧兜底：优先读新偏好域 pref.ui.theme 的 auto/light/dark，
// 旧值 localStorage['theme']（light/dark）仍然兼容；auto 跟随系统，避免首帧闪白。
function prefersDarkEarly(): boolean {
  let mode: string | null = null
  try {
    const raw = localStorage.getItem('pref.ui')
    if (raw) {
      const parsed = (JSON.parse(raw) as Record<string, unknown>)?.theme
      mode = typeof parsed === 'string' ? parsed : null
    }
  } catch {
    /* 坏数据：沿用旧值 */
  }
  if (mode === 'dark') return true
  if (mode === 'light') return false
  if (mode === 'auto') {
    return typeof window !== 'undefined' && !!window.matchMedia
      ? window.matchMedia('(prefers-color-scheme: dark)').matches
      : false
  }
  return localStorage.getItem('theme') === 'dark'
}
if (prefersDarkEarly()) document.documentElement.classList.add('dark')
</script>

<template>
  <el-config-provider :locale="elLocale">
    <router-view />
  </el-config-provider>
</template>