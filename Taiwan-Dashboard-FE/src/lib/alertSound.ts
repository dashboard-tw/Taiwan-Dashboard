// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

// 重大警報的音效與語音朗讀。音效用 Web Audio 即時合成，不用外部音檔，
// 也刻意不模仿手機國家級警報的聲音，避免被誤認成官方發布。

export type AlertKind = 'quake' | 'tsunami' | 'rain' | 'typhoon' | 'other'

export function alertKind(text: string): AlertKind {
  if (text.startsWith('強震')) return 'quake'
  if (text.startsWith('海嘯')) return 'tsunami'
  if (/豪雨/.test(text.split('｜')[0] ?? '')) return 'rain'
  if (/颱風/.test(text.split('｜')[0] ?? '')) return 'typhoon'
  return 'other'
}

// 「強震｜11/28 14:05 花蓮縣近海 規模 6.2 最大震度 5強」→ 念起來順的句子
export function spokenText(text: string): string {
  return text
    .replace(/｜/g, '，')
    .replace(
      /(\d{1,2})\/(\d{1,2}) (\d{1,2}):(\d{2})/g,
      (_, m, d, h, mi) => `${+m}月${+d}日${+h}點${mi === '00' ? '' : `${+mi}分`}`,
    )
    .replace(/規模 ([\d.]+)/g, '規模$1')
    .replace(/、/g, '，')
}

let ctx: AudioContext | null = null
let master: GainNode | null = null

function audio(): AudioContext | null {
  if (typeof window === 'undefined') return null
  const AC =
    window.AudioContext ??
    (window as unknown as { webkitAudioContext?: typeof AudioContext }).webkitAudioContext
  if (!AC) return null
  if (!ctx) {
    ctx = new AC()
    // 壓縮器把整體音量拉高又不破音，警報要夠大聲
    const comp = ctx.createDynamicsCompressor()
    comp.threshold.value = -18
    comp.knee.value = 6
    comp.ratio.value = 8
    comp.attack.value = 0.003
    comp.release.value = 0.15
    master = ctx.createGain()
    master.gain.value = 0.9
    master.connect(comp).connect(ctx.destination)
  }
  return ctx
}

// 瀏覽器要使用者互動過才准出聲；回傳是否能播
export async function unlockAudio(): Promise<boolean> {
  const c = audio()
  if (!c) return false
  if (c.state === 'suspended') {
    try {
      await c.resume()
    } catch {
      return false
    }
  }
  return c.state === 'running'
}

// 管理員在後台上傳的自訂音效優先，沒有就用內建的鐘聲提示音
const custom = new Map<AlertKind, AudioBuffer | null>()

async function loadBuffer(c: AudioContext, url: string): Promise<AudioBuffer | null> {
  try {
    const r = await fetch(url)
    if (!r.ok || !(r.headers.get('content-type') ?? '').startsWith('audio/')) return null
    return await c.decodeAudioData(await r.arrayBuffer())
  } catch {
    return null
  }
}

async function customBuffer(c: AudioContext, kind: AlertKind): Promise<AudioBuffer | null> {
  if (custom.has(kind)) return custom.get(kind)!
  const buf = await loadBuffer(c, `/api/v1/alert-sounds/${kind}`)
  custom.set(kind, buf)
  return buf
}

// 播放對應災害的音效，回傳音效長度（秒）
export async function playEffect(kind: AlertKind): Promise<number> {
  const c = audio()
  if (!c || c.state !== 'running') return 0
  const buf = await customBuffer(c, kind)
  if (buf) {
    const src = c.createBufferSource()
    src.buffer = buf
    src.connect(master!)
    src.start()
    return buf.duration
  }
  return synthEffect(c, kind)
}

// 內建提示音：像車站、機場廣播前的鐘聲，用幾個泛音疊出自然的鐘聲音色，不用刺耳的方波。
// 各種警報用不同的旋律，聽得出差別；也不模仿手機國家級警報的聲音。
const BELL = [
  { ratio: 1, gain: 1, decay: 1.6 },
  { ratio: 2.01, gain: 0.5, decay: 1.1 },
  { ratio: 3.0, gain: 0.25, decay: 0.7 },
  { ratio: 4.2, gain: 0.12, decay: 0.45 },
]

function bell(c: AudioContext, at: number, freq: number, vol: number) {
  for (const p of BELL) {
    const o = c.createOscillator()
    const g = c.createGain()
    o.type = 'sine'
    o.frequency.setValueAtTime(freq * p.ratio, at)
    g.gain.setValueAtTime(0.0001, at)
    g.gain.exponentialRampToValueAtTime(vol * p.gain, at + 0.008)
    g.gain.exponentialRampToValueAtTime(0.0001, at + p.decay)
    o.connect(g).connect(master!)
    o.start(at)
    o.stop(at + p.decay + 0.05)
  }
}

// 音名轉頻率
const N: Record<string, number> = {
  G4: 392,
  A4: 440,
  C5: 523.25,
  D5: 587.33,
  E5: 659.25,
  G5: 783.99,
  A5: 880,
  C6: 1046.5,
}

const MELODY: Record<AlertKind, { notes: string[]; step: number; repeat: number }> = {
  quake: { notes: ['G5', 'E5', 'C5', 'G4'], step: 0.22, repeat: 2 },
  tsunami: { notes: ['C5', 'G5', 'C5', 'G5'], step: 0.34, repeat: 2 },
  typhoon: { notes: ['C5', 'E5', 'G5', 'C6'], step: 0.26, repeat: 2 },
  rain: { notes: ['E5', 'E5', 'E5'], step: 0.2, repeat: 2 },
  other: { notes: ['E5', 'C5'], step: 0.5, repeat: 2 },
}

function synthEffect(c: AudioContext, kind: AlertKind): number {
  const m = MELODY[kind]
  const start = c.currentTime + 0.05
  let t = start
  for (let r = 0; r < m.repeat; r++) {
    for (const n of m.notes) {
      bell(c, t, N[n]!, 0.35)
      t += m.step
    }
    t += 0.45
  }
  return t - start + 0.8 // 留最後一聲的餘音
}

// 手機瀏覽器（尤其 iPhone）只准在使用者點擊的當下啟動語音。
// 在點擊時先念一段無聲的內容「暖機」，之後警報音效播完再朗讀就不會被擋。
// iPhone 只認 click、touchend 這類完整的點擊，按下（pointerdown）不算；暖機確定開始念了才算成功，否則下次點擊再試。
let primed = false
let priming = false
export function primeSpeech() {
  if (primed || priming || typeof window === 'undefined' || !('speechSynthesis' in window)) return
  priming = true
  const s = window.speechSynthesis
  const u = new SpeechSynthesisUtterance('嗯')
  u.lang = 'zh-TW'
  u.volume = 0
  u.rate = 2
  u.onstart = () => (primed = true)
  u.onend = () => {
    priming = false
    primed = true
  }
  u.onerror = () => (priming = false)
  if (s.paused) s.resume()
  s.speak(u)
  // 有些瀏覽器不觸發事件，兩秒後放行重試
  window.setTimeout(() => (priming = false), 2000)
}

function pickVoice(): SpeechSynthesisVoice | undefined {
  const voices = window.speechSynthesis.getVoices()
  const lang = (v: SpeechSynthesisVoice) => v.lang.replace('_', '-').toLowerCase()
  return (
    voices.find((v) => lang(v) === 'zh-tw') ??
    voices.find((v) => lang(v).startsWith('zh-hant') || lang(v) === 'zh-hk') ??
    voices.find((v) => lang(v).startsWith('zh'))
  )
}

export function speak(text: string) {
  if (typeof window === 'undefined' || !('speechSynthesis' in window)) return
  const s = window.speechSynthesis
  const u = new SpeechSynthesisUtterance(text)
  u.lang = 'zh-TW'
  u.rate = 1
  const voice = pickVoice()
  if (voice) u.voice = voice
  if (s.paused) s.resume()
  s.speak(u)
}

export function stopAll() {
  if (typeof window !== 'undefined' && 'speechSynthesis' in window) window.speechSynthesis.cancel()
  if (ctx && ctx.state === 'running') void ctx.suspend()
}
