// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// 安全收口的文案（独立模块，不塞进两张主翻译表；原因见 locales/opsStatus.ts：
// 主表在行数棘轮上，新文案放这里）。命名空间用全新的顶级键，不和主表打架。
export default {
  zh: {
    secTg: {
      modeTitle: '谁可以使用这个机器人',
      allowlist: '仅白名单用户',
      allowlistEmpty: '白名单为空时，机器人不响应任何人',
      open: '允许所有人',
      openWarn: '任何知道这个机器人用户名的人都能搜种、订阅、整理。',
      legacyTitle: '请确认机器人的使用权限',
      legacyDesc: '这是旧版配置：目前任何人都能够使用。请填写你的用户 ID 白名单，或确认允许所有人。保存后不再提示。',
      // 存储的 auth_mode 无法识别：后端已按白名单处理，名单为空时机器人不响应任何人
      invalidTitle: '保存的鉴权模式无法识别',
      invalidDesc: '配置里的值不是有效选项，已按「仅白名单用户」处理；白名单为空时机器人不响应任何人。请重新选择并保存。',
      insecure: '当前对所有人开放',
    },
    // 刷流任务的 H&R 保护开关（brushflow 表单用）
    secHr: {
      label: 'H&R 保护',
      hint: '站点还有考核未结束的种子时，本轮不删种（规则删种与体积淘汰都停）。',
    },
    // 刷流选种的促销优先开关（brushflow 表单用）
    secPromo: {
      label: '促销优先',
      hint: '选种先比促销（2X免费＞免费＞2X折扣＞2X＞折扣＞无促销），同档再按做种人数。',
    },
    // 订阅卡片的剧集进度（subscriptionEpisodes.ts 的数据）
    subEp: {
      progress: '{eps} 集{packs}',
      packs: ' · {n} 季整季',
      gaps: ' · 缺 {gaps}',
      more: ' 等 {n} 集',
      none: '暂无集记录',
    },
    // 破坏性操作两步确认（站点批量删除等）
    secRisk: {
      drift: '注意：选中 {picked} 个，现在只会删 {now} 个（其余已不存在）。',
    },
  },
  en: {
    secTg: {
      modeTitle: 'Who can use this bot',
      allowlist: 'Allowlisted users only',
      allowlistEmpty: 'With an empty list, the bot answers nobody',
      open: 'Allow everyone',
      openWarn: 'Anyone who knows this bot can search, subscribe and organise.',
      legacyTitle: 'Confirm who can use this bot',
      legacyDesc: 'Old config: open to all. Add user IDs, or keep it open.',
      invalidTitle: 'Saved permission mode is not recognised',
      invalidDesc: 'The stored value is not a valid option. It is treated as ' +
        '"Allowlisted users only"; with an empty list the bot answers ' +
        'nobody. Pick a mode and save.',
      insecure: 'Currently open to everyone',
    },
    secHr: {
      label: 'H&R protection',
      hint: 'Skip deleting while the site still has torrents under H&R review.',
    },
    secPromo: {
      label: 'Prefer promotions',
      hint: 'Rank by promotion (2X free, free, 2X discount, 2X, discount, ' +
        'none), then seeders.',
    },
    subEp: {
      progress: '{eps} episodes{packs}',
      packs: ' · {n} full seasons',
      gaps: ' · missing {gaps}',
      more: ' and {n} more',
      none: 'No episode records yet',
    },
    secRisk: {
      drift: 'Note: you picked {picked}; only {now} still exist and will go.',
    },
  },
}
