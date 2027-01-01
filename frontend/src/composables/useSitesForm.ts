// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

import { ref, computed, type Ref } from 'vue'
import { i18n } from '@/i18n'
import { siteApi, type Site, type SiteDef } from '@/api/site'
import { dashboardApi } from '@/api/dashboard'
import { siteDefSearchQueries, siteDefSearchText, sortSiteDefsBySearchRelevance } from '@/utils/siteDefSearch'

export interface SiteForm {
  name: string
  definition: string
  base_url: string
  cookie: string
  api_key: string
  passkey: string
  username: string
  password: string
  is_active: boolean
}


const t = (k: string) => i18n.global.t(k)

export function defUrls(d?: SiteDef) {
  return Array.from(new Set((d?.urls || []).map((u) => u.trim()).filter(Boolean)))
}

// 取定义默认地址：首个真实 URL（馒头 urls[0] 即 api.m-team.cc），无则回退占位。
export function defUrl(d?: SiteDef) {
  const urls = defUrls(d)
  if (urls.length) return urls[0]
  return d?.schema === 'mteam' ? 'https://api.m-team.cc' : 'https://www.hxpt.org'
}

export function useSitesForm(
  defs: Ref<SiteDef[]>,
  operationsMatrixReload: () => Promise<void>,
  reload: () => Promise<void>,
) {
  const dialogVisible = ref(false)
  // 编辑态：null=新建，否则持有正在编辑的站点 id
  const editingId = ref<number | null>(null)
  const isEdit = computed(() => editingId.value !== null)
  const dialogTitle = computed(() =>
    t(isEdit.value ? 'sites.edit' : 'sites.create'),
  )
  // 提交防双击：请求在途时忽略重复提交。
  const submitting = ref(false)
  const form = ref<SiteForm>({
    name: '',
    definition: '',
    base_url: '',
    cookie: '',
    api_key: '',
    passkey: '',
    username: '',
    password: '',
    is_active: true,
  })

  // 当前选中的站点定义（据其 schema 决定表单形态：API 型站点无需 cookie/账密）
  const currentDef = computed(() => defs.value.find((d) => d.id === form.value.definition))
  const needsApiKey = computed(
    () =>
      currentDef.value?.schema === 'mteam' ||
      currentDef.value?.schema === 'yemapt' ||
      currentDef.value?.schema === 'fluxtorrent' ||
      currentDef.value?.schema === 'stageabove' ||
      currentDef.value?.schema === 'cbg',
  )
  // 显示与必填校验分离：BitPorn 的 API Token 选填（Cookie 兜底），字段仍要展示
  const showsApiKey = computed(
    () => needsApiKey.value || currentDef.value?.schema === 'bitporn',
  )
  // FluxTorrent 的 passkey 可自动发现（首次用户信息抓取回写），手填仅作兜底
  const needsPasskey = computed(() => currentDef.value?.schema === 'fluxtorrent')
  const apiKeyPlaceholder = computed(() => {
    if (isEdit.value) return t('sites.keepIfEdit')
    if (currentDef.value?.schema === 'mteam') return 'M-Team x-api-key（控制台 → 实验室 → 存储令牌）'
    if (currentDef.value?.schema === 'yemapt') return 'YemaPT API Auth Key（个人面板 → 详情 → 安全设定）'
    if (currentDef.value?.schema === 'fluxtorrent') return 'FluxTorrent API Token（fxo_ 开头，网页端 我的 → API Token 签发）'
    if (currentDef.value?.schema === 'stageabove')
      return 'StageAbove API Token（sta_ 开头，站点 个人资料 → API Token 签发）'
    if (currentDef.value?.schema === 'cbg')
      return '藏宝阁 API Token（个人主页 → 安全设置 → API Token 创建）'
    if (currentDef.value?.schema === 'bitporn')
      return 'BitPorn API Token（选填，Settings → API token 生成；留空用 Cookie）'
    return 'API Key'
  })
  // Cookie 占位：MyAnonamouse 按 MAM 规则 1.7 只认 mam_id 会话（普通浏览器登录态对 API 无效）
  const cookiePlaceholder = computed(() => {
    if (isEdit.value) return t('sites.keepIfEdit')
    if (currentDef.value?.id === 'myanonamouse')
      return 'MAM mam_id 会话值（Preferences → Security 生成，可粘整段 Cookie）'
    return t('sites.cookiePlaceholder')
  })
  const baseUrlPlaceholder = computed(() => defUrl(currentDef.value))
  const baseUrlOptions = computed(() => defUrls(currentDef.value))
  // 占位优先取当前定义真实地址。

  // 选站下拉排序：可用站在前、死站在后（死站保留可选，仅标注「已关站」）。
  const sortedDefs = computed(() => [...defs.value].sort((a, b) => (a.dead === b.dead ? 0 : a.dead ? 1 : -1)))
  const definitionQuery = ref('')
  const filteredDefs = computed(() => {
    const raw = definitionQuery.value.trim()
    const q = raw.toLowerCase()
    if (!q) return sortedDefs.value
    const queries = siteDefSearchQueries(q)
    const matches = sortedDefs.value.filter((d) => {
      const text = siteDefSearchText(d)
      return queries.some((term) => text.includes(term))
    })
    return sortSiteDefsBySearchRelevance(matches, raw)
  })

  function filterDefinitionOptions(query: string) {
    definitionQuery.value = query
  }

  // 已知默认值集合：切定义时若名称/地址仍等于任一定义默认值（或为空）则跟随当前定义更新，
  // 用户手填的自定义值不覆盖；编辑态既有非默认值同样保留。
  const knownNames = computed(() => defs.value.map((d) => d.name))
  const knownUrls = computed(() => defs.value.flatMap((d) => defUrls(d)))

  // 切换定义时：名称/地址跟随当前定义（仅在仍是默认值或为空时），馒头无需特判。
  function onDefChange() {
    const d = currentDef.value
    if (!d) return
    if (!form.value.name || knownNames.value.includes(form.value.name)) form.value.name = d.name
    const url = defUrl(d)
    if (!form.value.base_url || knownUrls.value.includes(form.value.base_url)) {
      form.value.base_url = url
    }
  }

  async function loadDefinitions() {
    try {
      defs.value = await siteApi.definitions()
    } catch {
      if (!defs.value.length) {
        ElMessage.error(t('opusesitesform.k1'))
        return false
      }
      ElMessage.warning(t('opusesitesform.k2'))
    }
    return true
  }

  async function openCreate() {
    if (!(await loadDefinitions())) return
    editingId.value = null
    definitionQuery.value = ''
    form.value = {
      name: '',
      definition: '',
      base_url: '',
      cookie: '',
      api_key: '',
      passkey: '',
      username: '',
      password: '',
      is_active: true,
    }
    dialogVisible.value = true
  }

  async function openEdit(s: Site) {
    if (!(await loadDefinitions())) return
    editingId.value = s.id
    definitionQuery.value = ''
    form.value = {
      name: s.name,
      definition: s.definition,
      base_url: s.base_url,
      cookie: '', // 留空=不修改（后端 Update 仅在非空时覆写）
      api_key: '', // 留空=不修改（馒头 x-api-key）
      passkey: '', // 留空=不修改
      username: s.username || '',
      password: '', // 留空=不修改
      is_active: s.is_active,
    }
    dialogVisible.value = true
  }

  async function submit() {
    if (submitting.value) return
    if (!form.value.name || !form.value.base_url) {
      ElMessage.warning(t('opusesitesform.k3'))
      return
    }
    // API 型站点鉴权：新建必填 API Key，否则后续连接测试/搜索全部 401
    if (needsApiKey.value && !isEdit.value && !form.value.api_key.trim()) {
      ElMessage.warning(`${currentDef.value?.name || t('opusesitesform.k4')}需填写 API Key`)
      return
    }
    // 根据定义自动推断 platform
    const def = defs.value.find((d) => d.id === form.value.definition)
    submitting.value = true
    try {
      if (editingId.value !== null) {
        await siteApi.update(editingId.value, {
          name: form.value.name,
          definition: form.value.definition,
          platform: def?.schema || 'nexusphp',
          base_url: form.value.base_url,
          cookie: form.value.cookie,
          api_key: form.value.api_key,
          passkey: form.value.passkey,
          username: form.value.username,
          password: form.value.password,
          is_active: form.value.is_active,
        })
        ElMessage.success(t('common.updated'))
      } else {
        const created = await siteApi.create({
          name: form.value.name,
          definition: form.value.definition,
          platform: def?.schema || 'nexusphp',
          base_url: form.value.base_url,
          cookie: form.value.cookie,
          api_key: form.value.api_key,
          passkey: form.value.passkey,
          username: form.value.username,
          password: form.value.password,
          is_active: form.value.is_active,
        })
        ElMessage.success(t('common.added'))
        // 只抓取本次新增的启用站点，避免每加一站都触发全量同步。
        if (created.is_active) {
          void dashboardApi
            .syncOne(created.id)
            .then(() => operationsMatrixReload())
            .catch(() => {})
        }
      }
      dialogVisible.value = false
      await reload()
      await operationsMatrixReload()
    } catch (e: unknown) {
      const msg = (e as { response?: { data?: { error?: string } } })?.response?.data?.error
      ElMessage.error(msg || (isEdit.value ? t('common.updateFailed') : t('opusesitesform.k5')))
    } finally {
      submitting.value = false
    }
  }

  return {
    dialogVisible,
    editingId,
    isEdit,
    dialogTitle,
    submitting,
    form,
    currentDef,
    needsApiKey,
    showsApiKey,
    needsPasskey,
    apiKeyPlaceholder,
    cookiePlaceholder,
    baseUrlPlaceholder,
    baseUrlOptions,
    sortedDefs,
    definitionQuery,
    filteredDefs,
    filterDefinitionOptions,
    onDefChange,
    openCreate,
    openEdit,
    submit,
  }
}
