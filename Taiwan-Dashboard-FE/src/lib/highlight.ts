// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

export type Lang = 'shell' | 'json' | 'python' | 'js' | 'html' | 'markdown' | 'text'

const KEYWORDS: Record<Lang, string[]> = {
  shell: ['curl', 'npx', 'npm', 'claude'],
  json: ['true', 'false', 'null'],
  python: [
    'import',
    'from',
    'as',
    'def',
    'return',
    'if',
    'else',
    'for',
    'in',
    'True',
    'False',
    'None',
    'print',
  ],
  js: [
    'const',
    'let',
    'await',
    'async',
    'new',
    'return',
    'import',
    'from',
    'true',
    'false',
    'null',
    'console',
  ],
  html: [],
  markdown: [],
  text: [],
}

const escape = (s: string) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')

function pattern(lang: Lang): RegExp {
  if (lang === 'html') {
    return new RegExp(
      [
        '(?<c><!--[\\s\\S]*?-->)',
        '(?<k></?[A-Za-z][\\w-]*|/?>)',
        '(?<p>(?<=\\s)[A-Za-z_:][\\w:.-]*(?==))',
        '(?<s>"[^"]*"|\'[^\']*\')',
        '(?<n>&#?\\w+;)',
      ].join('|'),
      'g',
    )
  }
  if (lang === 'markdown') {
    return new RegExp('(?<k>!?\\[[^\\]\\n]*\\](?=\\())|(?<p>\\([^)\\n]*\\))', 'g')
  }
  const parts: string[] = []
  if (lang === 'shell' || lang === 'python') parts.push('(?<c>#[^\\n]*)')
  if (lang === 'js') parts.push('(?<c>\\/\\/[^\\n]*)')
  if (lang === 'json') parts.push('(?<p>"[^"\\n]*"(?=\\s*:))')
  const dq = '"(?:\\\\.|[^"\\\\\\n])*"'
  const sq = "'(?:\\\\.|[^'\\\\\\n])*'"
  const bq = '`(?:\\\\.|[^`\\\\])*`'
  const strings = [lang === 'python' ? `f?${dq}` : dq, sq]
  if (lang === 'js') strings.push(bq)
  parts.push(`(?<s>${strings.join('|')})`)
  if (lang === 'shell') {
    parts.push('(?<f>(?<=\\s)--?[A-Za-z][\\w-]*)')
    parts.push('(?<v>\\$[A-Za-z_]\\w*)')
  }
  parts.push('(?<n>(?<![\\w.])-?\\d+(?:\\.\\d+)?(?![\\w.]))')
  const kw = KEYWORDS[lang]
  if (kw.length) parts.push(`(?<k>\\b(?:${kw.join('|')})\\b)`)
  if (lang === 'python' || lang === 'js') parts.push('(?<fn>\\b[A-Za-z_]\\w*(?=\\())')
  return new RegExp(parts.join('|'), 'gm')
}

const CACHE = new Map<Lang, RegExp>()
/** Capture group names, which are also the CSS class suffixes. */
const GROUPS = ['c', 'p', 's', 'f', 'v', 'n', 'k', 'fn']

export function highlight(code: string, lang: Lang): string {
  if (lang === 'text') return escape(code)
  let re = CACHE.get(lang)
  if (!re) CACHE.set(lang, (re = pattern(lang)))
  let out = ''
  let last = 0
  for (const m of code.matchAll(re)) {
    const g = m.groups ?? {}
    const cls = GROUPS.find((k) => g[k] !== undefined)
    if (!cls || m.index === undefined) continue
    out += escape(code.slice(last, m.index)) + `<span class="tok-${cls}">${escape(m[0])}</span>`
    last = m.index + m[0].length
  }
  return out + escape(code.slice(last))
}

/** Guesses the language from the tab name, then from the code itself. */
export function detectLang(code: string, tab?: string): Lang {
  const t = (tab ?? '').toLowerCase()
  if (t === 'python') return 'python'
  if (t === 'javascript') return 'js'
  if (t === 'json') return 'json'
  if (t === 'html') return 'html'
  if (t === 'markdown') return 'markdown'
  const s = code.trimStart()
  if (s.startsWith('<')) return 'html'
  if (/^\[?!\[/.test(s)) return 'markdown'
  if (s.startsWith('{') || s.startsWith('[')) return 'json'
  if (/^(#|curl\b|npx\b|npm\b|claude\b)/m.test(s)) return 'shell'
  if (/^\s*(?:import |export |const |let |await |\/\/)/m.test(s)) return 'js'
  return 'text'
}
