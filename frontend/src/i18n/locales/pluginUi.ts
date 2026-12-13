// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// 插件界面改版的文案（独立模块，不塞进两张主翻译表；原因见 locales/opsStatus.ts）。
//
// 键名沿用主表约定：
//   plu.status.*  → 已安装列表每行的主状态
//   plu.row.*     → 行上的入口与提示
//   plu.cfg.*     → 配置表单
export default {
  zh: {
    plu: {
      status: {
        on: '运行中',
        off: '未启用',
        blocked: '不可用',
        error: '运行异常',
        exited: '已退出',
        stopped: '已停止',
        scheduleHint: '定时任务未配置，不会自动运行',
      },
      row: {
        views: '页面',
        actions: '操作',
        more: '更多',
        needsSetup: '需要配置',
        searchHint: '按名称、作者或描述搜索',
        countEnabled: '{on} / {total} 个启用',
        selectAll: '批量操作',
        emptyTitle: '还没有安装插件',
        emptyHint: '到「插件市场」挑几个装上，或者刷新看看已装的。',
        emptyFiltered: '没有符合当前筛选的插件。',
      },
      cfg: {
        modified: '有未保存的修改',
        modifiedCount: '{n} 项已修改',
        discard: '放弃修改',
        keepEditing: '继续编辑',
        closeTitle: '有未保存的修改',
        closeDetail: '关闭后这次改动会丢失。',
        secretSet: '已设置，留空则不修改',
        secretUnset: '尚未设置',
        reset: '恢复默认',
        resetDone: '已恢复为默认值（尚未保存）',
        groupCount: '{n} 项',
        requiredMissing: '请填写必填项：{names}',
      },
      mk: {
        available: '可安装',
        installed: '已安装',
        updatable: '可升级',
        incompatible: '不兼容',
        prereq: '缺少前置',
        trustVerified: '已验证',
        trustSigned: '已签名',
        trustPublisher: '发布者已验证',
        trustUnsigned: '未签名',
        installs: '{n} 次安装',
        readFail: '市场读不出来',
        readFailWhy: '这不代表市场里没有插件。{reason}',
        retry: '重试',
      },
    },
  },
  en: {
    plu: {
      status: {
        on: 'Running',
        off: 'Off',
        blocked: 'Unavailable',
        error: 'Failing',
        exited: 'Exited',
        stopped: 'Stopped',
        scheduleHint: 'No schedule set, will not run automatically',
      },
      row: {
        views: 'Pages',
        actions: 'Actions',
        more: 'More',
        needsSetup: 'Needs setup',
        searchHint: 'Search by name, author or description',
        countEnabled: '{on} / {total} enabled',
        selectAll: 'Bulk edit',
        emptyTitle: 'No plugins installed',
        emptyHint: 'Pick some from the Marketplace, or refresh to reload.',
        emptyFiltered: 'No plugins match the current filter.',
      },
      cfg: {
        modified: 'Unsaved changes',
        modifiedCount: '{n} changed',
        discard: 'Discard',
        keepEditing: 'Keep editing',
        closeTitle: 'Unsaved changes',
        closeDetail: 'Closing now will lose these changes.',
        secretSet: 'Set, leave empty to keep',
        secretUnset: 'Not set',
        reset: 'Reset to default',
        resetDone: 'Reset to defaults (not saved yet)',
        groupCount: '{n} items',
        requiredMissing: 'Please fill in required fields: {names}',
      },
      mk: {
        available: 'Available',
        installed: 'Installed',
        updatable: 'Update available',
        incompatible: 'Incompatible',
        prereq: 'Prerequisite missing',
        trustVerified: 'Verified',
        trustSigned: 'Signed',
        trustPublisher: 'Publisher verified',
        trustUnsigned: 'Unsigned',
        installs: '{n} installs',
        readFail: 'Market unavailable',
        readFailWhy: 'This does not mean the market is empty. {reason}',
        retry: 'Retry',
      },
    },
  },
}
