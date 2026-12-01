<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { API_BASE } from '../../api/client'
import { usePageTitle } from '../../composables/usePageTitle'

usePageTitle('警報音效')

const KINDS = [
  { id: 'quake', label: '強震' },
  { id: 'tsunami', label: '海嘯警報' },
  { id: 'rain', label: '大豪雨特報' },
  { id: 'typhoon', label: '颱風警報' },
  { id: 'other', label: '其他（紅色燈號特報等）' },
]

const has = ref<Record<string, boolean>>({})
const busy = ref('')
const msg = ref('')
const stamp = ref(Date.now())

async function load() {
  const r = await fetch(`${API_BASE}/admin/alert-sounds`, {
    credentials: 'same-origin',
    cache: 'no-cache',
  })
  if (r.ok) has.value = (await r.json()).data
}
onMounted(load)

async function upload(kind: string, label: string, e: Event) {
  const input = e.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) return
  if (file.size > 2 * 1024 * 1024) {
    msg.value = `${label}：音檔不能超過 2 MB`
    return
  }
  busy.value = kind
  try {
    const r = await fetch(`${API_BASE}/admin/alert-sounds/${kind}`, {
      method: 'PUT',
      credentials: 'same-origin',
      headers: {
        'Content-Type': file.type || 'application/octet-stream',
        Accept: 'application/json',
      },
      body: file,
    })
    const body = await r.json().catch(() => null)
    msg.value = r.ok
      ? `${label}：已上傳。網站約 1 分鐘內改用新音效。`
      : `${label}：${body?.error?.message ?? '上傳失敗'}`
    stamp.value = Date.now()
    await load()
  } finally {
    busy.value = ''
  }
}

async function remove(kind: string, label: string) {
  if (!confirm(`刪除「${label}」的自訂音效？刪除後改回內建音效。`)) return
  busy.value = kind
  try {
    const r = await fetch(`${API_BASE}/admin/alert-sounds/${kind}`, {
      method: 'DELETE',
      credentials: 'same-origin',
    })
    msg.value = r.ok ? `${label}：已刪除，改回內建音效。` : `${label}：刪除失敗`
    await load()
  } finally {
    busy.value = ''
  }
}
</script>

<template>
  <div class="page">
    <h1 class="page-title"><span class="mi" aria-hidden="true">volume_up</span>警報音效</h1>
    <p>上傳自己設計的音效，重大警報出現時會先播放音效再朗讀內容。沒有上傳的類型使用內建音效。</p>
    <p>
      接受 MP3、WAV、OGG，每個檔案 2 MB 以內，建議 2 到 5
      秒。請勿使用國家級警報（細胞廣播）的聲音或與它相似的聲音，以免被誤認為政府發布的警報。
    </p>
    <p>上傳後可以到 <RouterLink to="/test">警報測試頁</RouterLink> 試聽。</p>
    <ul class="list">
      <li v-for="k in KINDS" :key="k.id">
        <div class="name">
          <strong>{{ k.label }}</strong>
          <span class="state">{{ has[k.id] ? '自訂音效' : '內建音效' }}</span>
        </div>
        <audio
          v-if="has[k.id]"
          :src="`${API_BASE}/alert-sounds/${k.id}?v=${stamp}`"
          controls
          preload="none"
        ></audio>
        <div class="actions">
          <label class="btn" :class="{ disabled: busy === k.id }">
            {{ has[k.id] ? '更換' : '上傳' }}
            <input
              type="file"
              accept="audio/mpeg,audio/wav,audio/ogg,.mp3,.wav,.ogg"
              class="visually-hidden"
              :disabled="busy === k.id"
              :aria-label="`上傳${k.label}音效`"
              @change="upload(k.id, k.label, $event)"
            />
          </label>
          <button
            v-if="has[k.id]"
            type="button"
            class="btn ghost"
            :disabled="busy === k.id"
            @click="remove(k.id, k.label)"
          >
            刪除
          </button>
        </div>
      </li>
    </ul>
    <p class="msg" role="status">{{ msg }}</p>
  </div>
</template>

<style scoped>
.list {
  display: flex;
  flex-direction: column;
  gap: 0.6rem;
  margin: 1rem 0;
  padding: 0;
  list-style: none;
}
.list li {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.75rem;
  padding: 0.75rem 1rem;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  background: var(--surface);
}
.name {
  display: flex;
  flex-direction: column;
  min-width: 10rem;
}
.state {
  color: var(--text-secondary);
  font-size: var(--font-s);
}
audio {
  max-width: 100%;
  height: 40px;
}
.actions {
  display: flex;
  gap: 0.5rem;
  margin-left: auto;
}
.btn {
  display: inline-flex;
  align-items: center;
  min-height: 44px;
  padding: 0 1rem;
  border: 0;
  border-radius: var(--radius);
  background: var(--accent);
  color: var(--accent-text);
  font: inherit;
  font-weight: 700;
  cursor: pointer;
}
.btn:focus-within,
.btn:focus-visible {
  outline: 2px solid var(--focus);
  outline-offset: 2px;
}
.btn.ghost {
  border: 1px solid var(--border-strong);
  background: transparent;
  color: var(--text-primary);
}
.btn.disabled,
.btn:disabled {
  opacity: 0.6;
  cursor: wait;
}
.msg {
  min-height: 1.5em;
}
</style>
