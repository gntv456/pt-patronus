<!--
  SPDX-License-Identifier: AGPL-3.0-or-later
  Copyright (C) 2026 The PTPatronus Authors
-->

<script setup lang="ts">
import { nextTick, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import { authApi } from '@/api/auth'

// 修改本地密码对话框（本地密码主路径）。顶栏用户菜单触发；校验旧密码，成功后提示
// （不改 token，会话不中断）。
// setupMode：升级后的存量好学账号没有本地密码，此时隐藏「当前密码」、改走首次设密，
// 让用户在网页上点一下完成迁移，不用在终端跑 CLI / 改 compose。
const visible = defineModel<boolean>({ default: false })
const props = withDefaults(
  defineProps<{ setupMode?: boolean }>(),
  { setupMode: false },
)
const emit = defineEmits<{ setupDone: [] }>()

const { t } = useI18n()
const form = ref<{ $el: HTMLFormElement }>()
const oldPwd = ref('')
const newPwd = ref('')
const confirmPwd = ref('')
const saving = ref(false)
// 校验错误落在字段旁（role=alert + aria-invalid/aria-describedby），
// 不再只走瞬时吐司——读屏与慢速用户能拿到错误与关联字段。
const errors = ref<{ old?: string; new?: string; confirm?: string }>({})

function reset() {
  oldPwd.value = ''
  newPwd.value = ''
  confirmPwd.value = ''
  errors.value = {}
}

async function submit() {
  errors.value = {}
  if (!props.setupMode && !oldPwd.value)
    errors.value.old = t('pwdDialog.err.fill')
  if (!newPwd.value) errors.value.new = t('pwdDialog.err.fillNew')
  else if (newPwd.value !== confirmPwd.value)
    errors.value.confirm = t('pwdDialog.err.mismatch')
  else if (
    !/[a-zA-Z]/.test(newPwd.value) ||
    !/\d/.test(newPwd.value) ||
    newPwd.value.length < 8
  )
    errors.value.new = t('login.localForm.passwordRule')
  if (Object.keys(errors.value).length) {
    await nextTick()
    const field = form.value?.$el.querySelector<HTMLInputElement>(
      'input[aria-invalid="true"]',
    )
    field?.focus()
    return
  }
  saving.value = true
  try {
    const old = props.setupMode ? '' : oldPwd.value
    await authApi.changePassword(old, newPwd.value)
    ElMessage.success(t(props.setupMode ? 'pwdDialog.setupOk' : 'pwdDialog.ok'))
    visible.value = false
    reset()
    if (props.setupMode) emit('setupDone')
  } catch (e: unknown) {
    const r = (
      e as { response?: { data?: { message?: string; error?: string } } }
    )?.response?.data
    ElMessage.error(r?.message || r?.error || t('pwdDialog.err.failed'))
  } finally {
    saving.value = false
  }
}

function onClose() {
  reset()
}
</script>

<template>
  <el-dialog
    v-model="visible"
    :title="t(setupMode ? 'pwdDialog.setupTitle' : 'pwdDialog.title')"
    class="pt-entry-dialog"
    width="380px"
    :close-on-click-modal="!setupMode"
    @closed="onClose"
  >
    <el-form ref="form" label-position="top" @submit.prevent="submit">
      <el-form-item v-if="!setupMode" :label="t('pwdDialog.old')">
        <el-input
          v-model="oldPwd"
          type="password"
          show-password
          autocomplete="current-password"
          :aria-invalid="!!errors.old"
          aria-describedby="pwd-old-err"
          @input="errors.old = undefined"
        />
      </el-form-item>
      <p
        v-if="!setupMode"
        id="pwd-old-err"
        class="pwd-error"
        role="alert">{{ errors.old || '' }}</p>
      <p v-else class="rule-hint">{{ t('pwdDialog.setupHint') }}</p>
      <el-form-item :label="t('pwdDialog.new')">
        <el-input
          v-model="newPwd"
          type="password"
          show-password
          autocomplete="new-password"
          :aria-invalid="!!errors.new"
          aria-describedby="pwd-new-err"
          @input="errors.new = undefined"
        />
      </el-form-item>
      <p
        id="pwd-new-err"
        class="pwd-error"
        role="alert">{{ errors.new || '' }}</p>
      <el-form-item :label="t('pwdDialog.confirm')">
        <el-input
          v-model="confirmPwd"
          type="password"
          show-password
          autocomplete="new-password"
          :aria-invalid="!!errors.confirm"
          aria-describedby="pwd-confirm-err"
          @input="errors.confirm = undefined"
        />
      </el-form-item>
      <p
        id="pwd-confirm-err"
        class="pwd-error"
        role="alert">{{ errors.confirm || '' }}</p>
      <p class="rule-hint">{{ t('login.localForm.passwordRule') }}</p>
    </el-form>
    <template #footer>
      <el-button @click="visible = false">
        {{ t('pwdDialog.cancel') }}
      </el-button>
      <el-button
        type="primary"
        :loading="saving"
        @click="submit">{{ t('pwdDialog.submit') }}</el-button>
    </template>
  </el-dialog>
</template>

<style scoped>
.rule-hint {
  margin: 0 0 8px;
  font-size: 0.875rem;
  color: var(--el-text-color-secondary);
}
.pwd-error:empty {
  display: none;
}
.pwd-error {
  margin: -12px 0 16px;
  font-size: 0.875rem;
  color: var(--pt-danger-fg);
}
</style>
