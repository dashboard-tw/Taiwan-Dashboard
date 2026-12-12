// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { describe, expect, it } from 'vitest'
import { detectLang, highlight } from './highlight'

describe('highlight', () => {
  it('escapes HTML', () => {
    expect(highlight('<b>&', 'text')).toBe('&lt;b&gt;&amp;')
    expect(highlight('echo "<script>"', 'shell')).toContain('&lt;script&gt;')
    expect(highlight('echo "<script>"', 'shell')).not.toContain('<script>')
  })

  it('colors JSON keys, strings and numbers', () => {
    const out = highlight('{ "aqi": 38, "status": "良好", "ok": true }', 'json')
    expect(out).toContain('<span class="tok-p">"aqi"</span>')
    expect(out).toContain('<span class="tok-n">38</span>')
    expect(out).toContain('<span class="tok-s">"良好"</span>')
    expect(out).toContain('<span class="tok-k">true</span>')
  })

  it('colors shell comments, flags and variables', () => {
    const out = highlight('# 取得 token\ncurl -X POST $URL', 'shell')
    expect(out).toContain('<span class="tok-c"># 取得 token</span>')
    expect(out).toContain('<span class="tok-f">-X</span>')
    expect(out).toContain('<span class="tok-v">$URL</span>')
  })

  it('keeps text unchanged apart from markup', () => {
    const code = 'const res = await fetch("https://a/b?x=1") // 註解'
    const out = highlight(code, 'js')
    expect(out.replace(/<[^>]+>/g, '')).toBe(code)
  })

  it('detects the language', () => {
    expect(detectLang('{ "a": 1 }')).toBe('json')
    expect(detectLang('curl "x"')).toBe('shell')
    expect(detectLang('x', 'Python')).toBe('python')
    expect(detectLang('a,b\n1,2')).toBe('text')
    expect(detectLang("import { createClient } from '@dashboard-tw/sdk'", '取得資料')).toBe('js')
    expect(detectLang('// 後端\nexport const GET = createTokenHandler()')).toBe('js')
    expect(detectLang('# 產生型別\nnpx dashboard-tw types')).toBe('shell')
    expect(detectLang('claude mcp add --transport http dashboard-tw https://x')).toBe('shell')
  })

  it('colors HTML tags, attributes and values', () => {
    const code = '<a href="https://x" title="A&#10;B">\n  <img src="y" />\n</a>'
    expect(detectLang(code)).toBe('html')
    const out = highlight(code, 'html')
    expect(out).toContain('<span class="tok-k">&lt;a</span>')
    expect(out).toContain('<span class="tok-p">href</span>')
    expect(out).toContain('<span class="tok-s">"https://x"</span>')
    expect(
      out
        .replace(/<[^>]+>/g, '')
        .replace(/&lt;/g, '<')
        .replace(/&gt;/g, '>')
        .replace(/&amp;/g, '&'),
    ).toBe(code)
  })

  it('detects Markdown badges', () => {
    expect(detectLang('[![a](https://x/b.svg)](https://x/)')).toBe('markdown')
  })
})
