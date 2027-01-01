<!--
  SPDX-License-Identifier: AGPL-3.0-or-later
  Copyright (C) 2026 The PTPatronus Authors
-->

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { FilterRule, FilterRuleGroup, FilterTorrent } from '@/api/filter'
import LoadFailure from '@/components/LoadFailure.vue'
import EmptyState from '@/components/EmptyState.vue'
import FilterRuleDialogs from '@/components/FilterRuleDialogs.vue'
import { useFilterRules } from '@/views/useFilterRules'
import { useMobileViewport } from '@/composables/useMobileViewport'

const { t } = useI18n()
const { isMobileViewport } = useMobileViewport(760)

const props = withDefaults(defineProps<{ embedded?: boolean }>(), { embedded: false })

const {
  activeTab,
  builtins,
  loadingBuiltins,
  failedBuiltins,
  loadBuiltins,
  customs,
  loadingCustom,
  failedCustom,
  loadCustom,
  showCustomForm,
  editingCustom,
  savingCustom,
  customForm,
  openCreateCustom,
  openEditCustom,
  saveCustom,
  deleteCustom,
  groups,
  loadingGroups,
  failedGroups,
  loadGroups,
  showGroupForm,
  editingGroup,
  savingGroup,
  groupForm,
  openCreateGroup,
  openEditGroup,
  saveGroup,
  deleteGroup,
  testRuleString,
  testTitles,
  testing,
  testResult,
  fillTest,
  runTest,
  bindings,
  savingBindings,
  saveBindings,
} = useFilterRules()
</script>

<template>
  <div class="page" :class="{ embedded: props.embedded }">
    <header class="header">
      <div>
        <h1 v-if="!props.embedded">{{ t('filterrules.title') }}</h1>
        <h3 v-else class="title embedded-title">{{ t('filterrules.titleShort') }}</h3>
        <p v-if="!props.embedded" class="sub">{{ t('filterrules.subtitle') }}</p>
      </div>
    </header>

    <el-tabs v-model="activeTab" class="solid-card tabs">
      <!-- Tab1 内置规则 -->
      <el-tab-pane :label="t('filterrules.tab.builtin')" name="builtin">
        <LoadFailure
          v-if="failedBuiltins"
          :title="t('opusefilterrules.k1')"
          @retry="loadBuiltins"
        />
        <div
          v-else-if="isMobileViewport && (loadingBuiltins || builtins.length)"
          class="rules-list"
          v-loading="loadingBuiltins"
        >
          <details v-for="rule in builtins" :key="rule.id">
            <summary>
              {{ rule.name || rule.id }}
              <small v-if="rule.name && rule.name !== rule.id">
                {{ rule.id }}
              </small>
            </summary>
            <dl>
              <dt>{{ t('filterrules.col.includeFull') }}</dt>
              <dd>
                <code class="re">{{ rule.include?.join(' | ') || '—' }}</code>
              </dd>
              <dt>{{ t('filterrules.col.excludeFull') }}</dt>
              <dd>
                <code class="re">{{ rule.exclude?.join(' | ') || '—' }}</code>
              </dd>
              <dt>{{ t('filterrules.col.sizeMB') }}</dt>
              <dd>{{ rule.size_range || '—' }}</dd>
              <dt>{{ t('filterrules.col.minSeeders') }}</dt>
              <dd>{{ rule.seeders || '—' }}</dd>
            </dl>
          </details>
        </div>
        <el-table v-else-if="loadingBuiltins || builtins.length" :data="builtins" v-loading="loadingBuiltins" size="small" max-height="480" :empty-text="t('filterrules.noBuiltins')">
          <el-table-column prop="id" label="ID" width="120" />
          <el-table-column prop="name" :label="t('rss.f.name')" min-width="140" show-overflow-tooltip />
          <el-table-column :label="t('filterrules.col.includeFull')" min-width="220">
            <template #default="{ row }"
              ><code class="re">{{ (row as FilterRule).include?.join(' | ') || '—' }}</code></template
            >
          </el-table-column>
          <el-table-column :label="t('filterrules.col.excludeFull')" min-width="180">
            <template #default="{ row }"
              ><code class="re">{{ (row as FilterRule).exclude?.join(' | ') || '—' }}</code></template
            >
          </el-table-column>
          <el-table-column :label="t('filterrules.col.sizeMB')" width="120">
            <template #default="{ row }">{{ (row as FilterRule).size_range || '—' }}</template>
          </el-table-column>
          <el-table-column :label="t('filterrules.col.minSeeders')" width="90">
            <template #default="{ row }">{{ (row as FilterRule).seeders || '—' }}</template>
          </el-table-column>
        </el-table>
        <EmptyState
          v-else
          :title="t('filterrules.noBuiltins')"
          :description="t('filterrules.noBuiltinsDesc')"
        />
      </el-tab-pane>

      <!-- Tab2 自定义规则 -->
      <el-tab-pane :label="t('filterrules.tab.custom')" name="custom">
        <div class="toolbar">
          <span class="tip">{{ t('filterrules.customTip') }}</span>
          <el-button size="small" type="primary" @click="openCreateCustom">{{ t('filterrules.newRule') }}</el-button>
          <el-button size="small" @click="loadCustom" :loading="loadingCustom">{{ t('common.refresh') }}</el-button>
        </div>
        <LoadFailure
          v-if="failedCustom"
          :title="t('opusefilterrules.k2')"
          @retry="loadCustom"
        />
        <el-table v-else-if="loadingCustom || customs.length" :data="customs" v-loading="loadingCustom" size="small" max-height="480" :empty-text="t('filterrules.noCustoms')">
          <el-table-column prop="id" label="ID" width="120" />
          <el-table-column prop="name" :label="t('rss.f.name')" min-width="120" show-overflow-tooltip />
          <el-table-column :label="t('filterrules.col.include')" min-width="180">
            <template #default="{ row }"
              ><code class="re">{{ (row as FilterRule).include?.[0] || '—' }}</code></template
            >
          </el-table-column>
          <el-table-column :label="t('filterrules.col.exclude')" min-width="160">
            <template #default="{ row }"
              ><code class="re">{{ (row as FilterRule).exclude?.[0] || '—' }}</code></template
            >
          </el-table-column>
          <el-table-column :label="t('filterrules.col.sizeMB')" width="110">
            <template #default="{ row }">{{ (row as FilterRule).size_range || '—' }}</template>
          </el-table-column>
          <el-table-column :label="t('filterrules.col.seedersGte')" width="80">
            <template #default="{ row }">{{ (row as FilterRule).seeders || '—' }}</template>
          </el-table-column>
          <el-table-column :label="t('filterrules.col.publishMin')" width="100">
            <template #default="{ row }">{{ (row as FilterRule).publish_time || '—' }}</template>
          </el-table-column>
          <el-table-column :label="t('reseed.col.actions')" width="130" fixed="right">
            <template #default="{ row }">
              <el-button size="small" link @click="openEditCustom(row as FilterRule)">{{ t('common.edit') }}</el-button>
              <el-button size="small" link type="danger" @click="deleteCustom(row as FilterRule)">{{
                t('common.delete')
              }}</el-button>
            </template>
          </el-table-column>
        </el-table>
        <EmptyState
          v-else
          :title="t('filterrules.noCustoms')"
          :description="t('filterrules.noCustomsDesc')"
        />
      </el-tab-pane>

      <!-- Tab3 规则组 -->
      <el-tab-pane :label="t('filterrules.tab.group')" name="group">
        <div class="toolbar">
          <span class="tip">{{ t('filterrules.groupTip') }}</span>
          <el-button size="small" type="primary" @click="openCreateGroup">{{ t('filterrules.newGroup') }}</el-button>
          <el-button size="small" @click="loadGroups" :loading="loadingGroups">{{ t('common.refresh') }}</el-button>
        </div>
        <LoadFailure
          v-if="failedGroups"
          :title="t('opusefilterrules.k4')"
          @retry="loadGroups"
        />
        <el-table v-else-if="loadingGroups || groups.length" :data="groups" v-loading="loadingGroups" size="small" max-height="480" :empty-text="t('filterrules.noGroups')">
          <el-table-column prop="name" :label="t('filterrules.col.groupName')" min-width="120" show-overflow-tooltip />
          <el-table-column :label="t('filterrules.col.ruleExpr')" min-width="240">
            <template #default="{ row }"
              ><code class="re">{{ (row as FilterRuleGroup).rule_string }}</code></template
            >
          </el-table-column>
          <el-table-column :label="t('filterrules.col.mediaType')" width="100">
            <template #default="{ row }">{{
              (row as FilterRuleGroup).media_type || t('filterrules.generic')
            }}</template>
          </el-table-column>
          <el-table-column :label="t('rss.f.category')" width="100">
            <template #default="{ row }">{{ (row as FilterRuleGroup).category || '—' }}</template>
          </el-table-column>
          <el-table-column :label="t('reseed.col.actions')" width="180" fixed="right">
            <template #default="{ row }">
              <el-button size="small" link @click="fillTest(row as FilterRuleGroup)">{{
                t('filterrules.testRun')
              }}</el-button>
              <el-button size="small" link @click="openEditGroup(row as FilterRuleGroup)">{{
                t('common.edit')
              }}</el-button>
              <el-button size="small" link type="danger" @click="deleteGroup(row as FilterRuleGroup)">{{
                t('common.delete')
              }}</el-button>
            </template>
          </el-table-column>
        </el-table>
        <EmptyState
          v-else
          :title="t('filterrules.noGroups')"
          :description="t('filterrules.noGroupsDesc')"
        />

        <!-- 规则试算 -->
        <section class="solid-card test-panel">
          <h3 class="blk-title">{{ t('filterrules.testPanel') }}</h3>
          <el-input v-model="testRuleString" :placeholder="t('filterrules.f.exprPlaceholder')" />
          <el-input
            v-model="testTitles"
            type="textarea"
            :rows="4"
            :placeholder="t('filterrules.f.titlesPlaceholder')"
          />
          <div class="test-actions">
            <el-button size="small" type="primary" :loading="testing" @click="runTest">{{
              t('filterrules.testRun')
            }}</el-button>
          </div>
          <div v-if="testResult" class="test-result">
            <div class="tr-block">
              <span class="tr-label">{{ t('filterrules.hitLevels', { n: testResult.levels.length }) }}</span>
              <div class="levels">
                <el-tag v-for="(lv, i) in testResult.levels" :key="i" type="success" size="small">{{
                  (lv as unknown as FilterTorrent).title
                }}</el-tag>
              </div>
            </div>
            <div class="tr-block">
              <span class="tr-label">{{ t('filterrules.dropped', { n: testResult.dropped.length }) }}</span>
              <div class="dropped">
                <div v-for="(d, i) in testResult.dropped" :key="i" class="drop-item">
                  {{ (d as FilterTorrent).title }}
                </div>
                <span v-if="!testResult.dropped.length" class="muted">{{ t('filterrules.none') }}</span>
              </div>
            </div>
          </div>
        </section>

        <!-- 全局绑定 -->
        <section class="solid-card bind-panel">
          <h3 class="blk-title">{{ t('filterrules.bindPanel') }}</h3>
          <p class="tip">{{ t('filterrules.bindTip') }}</p>
          <el-form label-width="90px" size="small">
            <el-form-item :label="t('common.search')">
              <el-select
                v-model="bindings.search"
                multiple
                collapse-tags
                collapse-tags-tooltip
                :placeholder="t('filterrules.f.bindSearch')"
                style="width: 100%"
              >
                <el-option v-for="g in groups" :key="g.name" :label="g.name" :value="g.name" />
              </el-select>
            </el-form-item>
            <el-form-item :label="t('subscriptions.title')">
              <el-select
                v-model="bindings.subscribe"
                multiple
                collapse-tags
                collapse-tags-tooltip
                :placeholder="t('filterrules.f.bindSubscribe')"
                style="width: 100%"
              >
                <el-option v-for="g in groups" :key="g.name" :label="g.name" :value="g.name" />
              </el-select>
            </el-form-item>
            <el-form-item :label="t('subscriptions.bestVersion')">
              <el-select
                v-model="bindings.best_version"
                multiple
                collapse-tags
                collapse-tags-tooltip
                :placeholder="t('filterrules.f.bindBestVersion')"
                style="width: 100%"
              >
                <el-option v-for="g in groups" :key="g.name" :label="g.name" :value="g.name" />
              </el-select>
            </el-form-item>
            <el-form-item>
              <el-button size="small" type="primary" :loading="savingBindings" @click="saveBindings">{{
                t('filterrules.saveBindings')
              }}</el-button>
            </el-form-item>
          </el-form>
        </section>
      </el-tab-pane>
    </el-tabs>

    <!-- 对话框组 -->
    <FilterRuleDialogs
      v-model:show-custom-form="showCustomForm"
      v-model:editing-custom="editingCustom"
      v-model:custom-form="customForm"
      v-model:saving-custom="savingCustom"
      v-model:show-group-form="showGroupForm"
      v-model:editing-group="editingGroup"
      v-model:group-form="groupForm"
      v-model:saving-group="savingGroup"
      @save-custom="saveCustom"
      @save-group="saveGroup"
    />
  </div>
</template>

<style scoped src="./FilterRules.css"></style>
