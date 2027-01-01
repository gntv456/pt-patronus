<!--
  SPDX-License-Identifier: AGPL-3.0-or-later
  Copyright (C) 2026 The PTPatronus Authors
-->

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { ref, watch } from 'vue'
import type { UploadFile } from 'element-plus'
import { downloaderApi, type Downloader, type DownloaderResult } from '@/api/downloader'

const { t } = useI18n()
const props = defineProps<{ downloader: Downloader }>()
const emit = defineEmits<{ added: [] }>()

const mode = ref<'url' | 'file'>('url')
const url = ref('')
const files = ref<File[]>([])
const showAdvanced = ref(false)
const category = ref('')
const tags = ref<string[]>([])
const savePath = ref('')
const upLimit = ref<number | undefined>(undefined) // KB/s
const dlLimit = ref<number | undefined>(undefined)
const paused = ref(false)
const cats = ref<string[]>([])
const tagOpts = ref<string[]>([])
const loading = ref(false)

async function loadOpts() {
  const [c, t] = await Promise.all([
    downloaderApi.categories(props.downloader.id).catch(() => null),
    downloaderApi.tags(props.downloader.id).catch(() => null),
  ])
  cats.value = c?.categories ?? []
  tagOpts.value = t?.tags ?? []
}
// 切换下载器时重载分类/标签选项
watch(() => props.downloader.id, loadOpts, { immediate: true })

function kbToBytes(kb?: number): number {
  return kb && kb > 0 ? Math.round(kb * 1024) : 0
}

function ok(r: DownloaderResult, msg: string): boolean {
  if (r.ok) {
    ElMessage.success(msg)
    return true
  }
  ElMessage.warning(r.error || t('common.failed'))
  return false
}

async function submit() {
  if (loading.value) return
  const id = props.downloader.id
  let n = 0
  const ul = kbToBytes(upLimit.value)
  const dl = kbToBytes(dlLimit.value)
  const common = {
    category: category.value, tags: [...tags.value],
    save_path: savePath.value, paused: paused.value,
  }
  loading.value = true
  try {
    if (mode.value === 'url') {
      const link = url.value.trim()
      if (!link) {
        ElMessage.warning(t('atp.urlRequired'))
        return
      }
      const r = await downloaderApi.add(id, link, {
        ...common,
        upload_limit: ul,
        download_limit: dl,
      })
      if (ok(r, t('common.added'))) {
        if (url.value.trim() === link) url.value = ''
        emit('added')
      }
    } else {
      if (!files.value.length) {
        ElMessage.warning(t('atp.pickFile'))
        return
      }
      for (const f of [...files.value]) {
        const form = new FormData()
        form.append('file', f)
        if (common.category) form.append('category', common.category)
        if (common.save_path) form.append('save_path', common.save_path)
        if (common.tags.length) form.append('tags', common.tags.join(','))
        if (common.paused) form.append('paused', 'true')
        if (ul) form.append('upload_limit', String(ul))
        if (dl) form.append('download_limit', String(dl))
        const r = await downloaderApi.upload(id, form)
        if (!r.ok) {
          ElMessage.warning(r.error || t('common.failed'))
          break
        }
        n++
        files.value = files.value.filter((item) => item !== f)
      }
    }
  } catch (e: unknown) {
    ElMessage.error((e as Error).message || t('common.requestFailed'))
  } finally {
    loading.value = false
    if (n) {
      ElMessage.success(t('atp.addedN', { n }))
      emit('added')
    }
  }
}

function onUploadChange(file: UploadFile) {
  if (file.raw) files.value = [...files.value, file.raw]
}
function removeFile(i: number) {
  files.value.splice(i, 1)
}
</script>

<template>
  <div class="addpanel">
    <div class="top">
      <el-radio-group v-model="mode" size="small">
        <el-radio-button value="url">{{ t('atp.urlMode') }}</el-radio-button>
        <el-radio-button value="file">{{ t('atp.fileMode') }}</el-radio-button>
      </el-radio-group>
      <el-button text size="small" @click="showAdvanced = !showAdvanced">
        {{ showAdvanced ? t('atp.hideAdvanced') : t('atp.advanced') }}
      </el-button>
    </div>

    <div v-if="mode === 'url'" class="urlrow">
      <el-input
        id="atp-url-input"
        v-model="url"
        :placeholder="t('atp.urlPh')"
        :aria-label="t('atp.urlPh')"
        @keyup.enter="submit"
      />
      <el-button type="primary" :loading="loading" @click="submit">{{ t('common.add') }}</el-button>
    </div>
    <div v-else class="filerow">
      <el-upload :auto-upload="false" :show-file-list="false" accept=".torrent" multiple :on-change="onUploadChange">
        <el-button :loading="loading">{{ t('atp.pickFile') }}</el-button>
      </el-upload>
      <el-button type="primary" :loading="loading" :disabled="!files.length" @click="submit">
        {{ t('atp.uploadN', { n: files.length }) }}
      </el-button>
    </div>

    <div v-if="files.length" class="filelist">
      <div v-for="(f, i) in files" :key="f.name + i" class="file-item">
        <span class="fname">{{ f.name }}</span>
        <span class="fsize text-muted">{{ (f.size / 1024).toFixed(0) }} KB</span>
        <el-button text size="small" :disabled="loading" @click="removeFile(i)">
          {{ t('common.remove') }}
        </el-button>
      </div>
    </div>

    <el-collapse-transition>
      <div v-show="showAdvanced" class="advanced">
        <div class="grid2">
          <el-form-item :label="t('tw.catPh')">
            <el-select v-model="category" :placeholder="t('atp.none')" clearable filterable allow-create>
              <el-option v-for="c in cats" :key="c" :label="c" :value="c" />
            </el-select>
          </el-form-item>
          <el-form-item :label="t('ncd.tags')">
            <el-select
              v-model="tags"
              multiple
              filterable
              allow-create
              default-first-option
              :placeholder="t('atp.none')"
            >
              <el-option v-for="t in tagOpts" :key="t" :label="t" :value="t" />
            </el-select>
          </el-form-item>
          <el-form-item :label="t('atp.savePath')">
            <el-input v-model="savePath" :placeholder="t('atp.defaultPath')" />
          </el-form-item>
          <el-form-item :label="t('atp.paused')">
            <el-switch v-model="paused" />
          </el-form-item>
          <el-form-item :label="t('atp.upLimit')">
            <el-input-number v-model="upLimit" :min="0" controls-position="right" :placeholder="t('atp.unlimited')" />
          </el-form-item>
          <el-form-item :label="t('atp.dlLimit')">
            <el-input-number v-model="dlLimit" :min="0" controls-position="right" :placeholder="t('atp.unlimited')" />
          </el-form-item>
        </div>
      </div>
    </el-collapse-transition>
  </div>
</template>

<style scoped>
.addpanel {
  padding: 2px;
}
.top {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 10px;
}
.urlrow {
  display: flex;
  gap: var(--sp-2);
}
.filerow {
  display: flex;
  gap: var(--sp-2);
  align-items: center;
}
.filelist {
  margin-top: 8px;
  display: flex;
  flex-direction: column;
  gap: var(--sp-1);
}
.file-item {
  display: flex;
  align-items: center;
  gap: var(--sp-2);
  font-size: var(--fs-body);
}
.fname {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.fsize {
  font-size: var(--fs-xs);
}
.advanced {
  margin-top: 12px;
}
.grid2 {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: var(--sp-1) var(--sp-4);
}
@media (max-width: 560px) {
  .grid2 {
    grid-template-columns: 1fr;
  }
  .urlrow,
  .filerow {
    align-items: stretch;
    flex-direction: column;
  }
}
.grid2 :deep(.el-form-item) {
  margin-bottom: 8px;
}
</style>
