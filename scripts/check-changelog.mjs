#!/usr/bin/env node
// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors
// 校验 CHANGELOG.md 的版本标题格式、版本号顺序与日期。
//
// 格式约定（见 CHANGELOG.md 文件头）：
//   ## <版本号> — <YYYY-MM-DD>          正常发布
//   ## <版本号> — 日期未记录            早期无 tag 的版本：显式说明，不留空也不臆造
//
// 副标题（如「本地密码登录版」）不写在标题里，放标题下一行作引言——标题保持
// 可被脚本稳定解析。本脚本只管可机械确定的格式，不判断内容。
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const root = path.resolve(__dirname, '..');
const lines = fs.readFileSync(path.join(root, 'CHANGELOG.md'), 'utf8').split(/\r?\n/);

const VER = /^\d+\.\d+\.\d+$/;
const DATE = /^\d{4}-\d{2}-\d{2}$/;
const NO_DATE = '日期未记录';
const EM = '—';

// 版本号 → 可比较的数值（1.03.32 → 10332）。
function verNum(v) {
  return v.split('.').reduce((n, p) => n * 1000 + Number(p), 0);
}

function validDate(s) {
  const d = new Date(`${s}T00:00:00Z`);
  return !Number.isNaN(d.getTime()) && d.toISOString().slice(0, 10) === s;
}

let bad = 0;
const fail = (n, msg) => {
  console.error(`[changelog] 第 ${n} 行：${msg}`);
  bad++;
};

const heads = [];
// 代码块里以 ## 开头的行同样按版本标题处理——这是有意的：发版脚本
// （extract-changelog.sh）遇到任何 ## 行就截断，版本说明里只要出现这种行，
// release note 就会缺一截。所以不放行，只在报错里点明原因与改法。
let inFence = false;
let fenceChar = '';
lines.forEach((line, i) => {
  const fence = line.match(/^\s*(`{3,}|~{3,})/);
  if (fence) {
    if (!inFence) {
      inFence = true;
      fenceChar = fence[1][0];
    } else if (fence[1][0] === fenceChar) {
      inFence = false;
    }
  }
  if (!line.startsWith('## ')) return;
  const n = i + 1;
  const title = line.slice(3).trim();
  if (inFence) {
    fail(n, `代码块内有以「## 」开头的行（"${title}"）。发版脚本遇到任何 ## 行都会截断，` +
      `release note 会缺一截：请去掉行首的 ##（如改用 # 注释或改写说明）`);
    return;
  }
  const parts = title.split(EM).map((s) => s.trim());
  if (parts.length !== 2) {
    // 最常见的错法是破折号写成了别的横线，肉眼看报错里的两个例子几乎一样。
    const lookAlike = /[–―-]/.test(title)
      ? `（标题里的横线不是约定的 em dash「${EM}」：请复制这个字符）`
      : '';
    fail(n, `版本标题应为「版本 ${EM} 日期」，got "${title}"${lookAlike}`);
    return;
  }
  const [ver, date] = parts;
  if (!VER.test(ver)) {
    fail(n, `版本号应为 x.y.z，got "${ver}"`);
    return;
  }
  if (date !== NO_DATE) {
    if (!DATE.test(date)) {
      fail(n, `日期应为 YYYY-MM-DD 或「${NO_DATE}」，got "${date}"`);
      return;
    }
    if (!validDate(date)) {
      fail(n, `不是合法日期：${date}`);
      return;
    }
  }
  heads.push({ n, ver, date });
});

// 版本号必须严格降序且不重复（新版本写在上面）。
for (let i = 1; i < heads.length; i++) {
  const prev = heads[i - 1];
  const cur = heads[i];
  if (verNum(cur.ver) >= verNum(prev.ver)) {
    const why = verNum(cur.ver) === verNum(prev.ver) ? '与上一节版本号重复' : '应排在更老的版本之前';
    fail(cur.n, `${cur.ver} ${why}（上一节是 ${prev.ver}）`);
  }
}

// 有日期的版本，日期不应早于其下方的版本（上面的更新）。
for (let i = 1; i < heads.length; i++) {
  const a = heads[i - 1];
  const b = heads[i];
  if (a.date === NO_DATE || b.date === NO_DATE) continue;
  if (a.date < b.date) fail(a.n, `${a.ver} 的日期（${a.date}）早于下方的 ${b.ver}（${b.date}）`);
}

if (heads.length === 0) fail(1, '没有找到任何版本标题');

if (bad > 0) {
  console.error(`[changelog] ${bad} 处不符合格式约定`);
  process.exit(1);
}
console.log(`[changelog] OK（${heads.length} 个版本）`);
