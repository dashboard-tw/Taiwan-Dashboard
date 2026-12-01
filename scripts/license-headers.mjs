// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

// 檢查程式檔的授權檔頭：node scripts/license-headers.mjs
// 補上缺少的檔頭：node scripts/license-headers.mjs --fix
import { execFileSync } from 'node:child_process'
import { readFileSync, writeFileSync } from 'node:fs'

const SPDX = 'SPDX-License-Identifier: AGPL-3.0-only'
const LINES = [
  '臺灣儀表板 Taiwan Dashboard - https://dashboard.tw',
  'Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors',
  SPDX,
]
const line = (p) => (l) => (l ? `${p} ${l}` : p)
const STYLES = {
  go: (ls) => ls.map(line('//')),
  ts: (ls) => ls.map(line('//')),
  js: (ls) => ls.map(line('//')),
  mjs: (ls) => ls.map(line('//')),
  sql: (ls) => ls.map(line('--')),
  sh: (ls) => ls.map(line('#')),
  ps1: (ls) => ls.map(line('#')),
  css: (ls) => ['/*', ...ls.map(line(' *')), ' */'],
  vue: (ls) => ['<!--', ...ls, '-->'],
}
const SKIP = /(^|\/)(testdata|node_modules|dist)\//

const fix = process.argv.includes('--fix')
const root = execFileSync('git', ['rev-parse', '--show-toplevel'], { encoding: 'utf8' }).trim()
const files = execFileSync('git', ['ls-files', '-z'], { cwd: root, encoding: 'utf8' })
  .split('\0')
  .filter((f) => f && !SKIP.test(f) && STYLES[f.split('.').pop()])

const missing = []
for (const f of files) {
  const path = `${root}/${f}`
  const text = readFileSync(path, 'utf8')
  const head = text.split('\n', 25).join('\n')
  if (head.includes(SPDX) || /Code generated .*DO NOT EDIT/.test(head)) continue
  missing.push(f)
  if (!fix) continue
  const eol = text.includes('\r\n') ? '\r\n' : '\n'
  const bom = text.startsWith('﻿') ? '﻿' : ''
  let body = bom ? text.slice(1) : text
  let shebang = ''
  if (body.startsWith('#!')) {
    const i = body.indexOf('\n') + 1
    shebang = body.slice(0, i)
    body = body.slice(i)
  }
  const header = STYLES[f.split('.').pop()](LINES).join(eol) + eol + eol
  writeFileSync(path, bom + shebang + header + body)
}

if (missing.length === 0) {
  console.log(`${files.length} 個檔案都有授權檔頭`)
} else if (fix) {
  console.log(`已補上 ${missing.length} 個檔案的授權檔頭`)
} else {
  console.log(`${missing.length} 個檔案缺少授權檔頭：`)
  for (const f of missing) console.log(`  ${f}`)
  console.log('執行 node scripts/license-headers.mjs --fix 補上')
  process.exit(1)
}
