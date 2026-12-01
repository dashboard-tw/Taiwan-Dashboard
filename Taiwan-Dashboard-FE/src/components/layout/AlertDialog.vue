<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { alertKind, type AlertKind } from '../../lib/alertSound'

// 重大警報出現時的全畫面提示。樣式比照緊急通報的強烈視覺，但標明是本站轉發，
// 不使用「國家級警報」「緊急警報」等官方通報類別的名稱。
const props = defineProps<{ items: { text: string; to: string }[] }>()
const emit = defineEmits<{ close: [] }>()
const router = useRouter()

const TITLE: Record<AlertKind, string> = {
  tsunami: '海嘯警報',
  quake: '強震警報',
  typhoon: '颱風警報',
  rain: '豪雨特報',
  other: '重大天氣警報',
}
const ADVICE: Record<AlertKind, string> = {
  tsunami: '請立即遠離海岸與河口，往高處移動。',
  quake: '請趴下、掩護、穩住，遠離窗戶與懸掛物。搖晃停止後再檢查瓦斯與電源。',
  typhoon: '請減少外出，固定戶外物品，遠離海邊與山區。',
  rain: '請避免前往山區、河邊與低窪地區，留意淹水與土石流。',
  other: '請留意中央氣象署的最新資訊，做好防護。',
}
const ORDER: AlertKind[] = ['tsunami', 'quake', 'typhoon', 'rain', 'other']

const sorted = computed(() =>
  props.items
    .map((i) => ({ ...i, kind: alertKind(i.text) }))
    .sort((a, b) => ORDER.indexOf(a.kind) - ORDER.indexOf(b.kind)),
)
const top = computed(() => sorted.value[0])
const parts = (text: string) => {
  const [head = '', ...rest] = text.split('｜')
  return { head, body: rest.join('｜') }
}

const dlg = ref<HTMLDialogElement | null>(null)
const ok = ref<HTMLButtonElement | null>(null)

watch(
  () => props.items.length,
  async (n) => {
    await nextTick()
    if (!dlg.value || typeof dlg.value.showModal !== 'function') return
    if (n && !dlg.value.open) {
      dlg.value.showModal()
      ok.value?.focus()
    } else if (!n && dlg.value.open) dlg.value.close()
  },
  { immediate: true },
)

function close() {
  dlg.value?.close()
}
function more() {
  const to = top.value?.to ?? '/alert'
  close()
  void router.push(to)
}
</script>

<template>
  <dialog
    ref="dlg"
    class="urgent"
    role="alertdialog"
    aria-labelledby="urgent-title"
    aria-describedby="urgent-body"
    @close="emit('close')"
  >
    <template v-if="top">
      <div class="head">
        <h2 id="urgent-title">{{ TITLE[top.kind] }}</h2>
        <span class="tag">重大警報</span>
      </div>
      <div id="urgent-body" class="body">
        <p class="main">{{ parts(top.text).body || top.text }}</p>
        <p class="advice">{{ ADVICE[top.kind] }}</p>
        <ul v-if="sorted.length > 1" class="more">
          <li v-for="i in sorted.slice(1)" :key="i.text">
            {{ parts(i.text).head }}{{ parts(i.text).body ? `：${parts(i.text).body}` : '' }}
          </li>
        </ul>
        <p class="src">
          資料來源：中央氣象署。本站為民間網站，以上為轉發資訊，實際狀況以官方發布為準。
        </p>
      </div>
      <div class="actions">
        <button ref="ok" type="button" class="primary" @click="close">確認</button>
        <button type="button" class="link" @click="more">查看警報專區</button>
      </div>
    </template>
  </dialog>
</template>

<style scoped>
.urgent {
  width: min(30rem, calc(100vw - 2rem));
  max-height: calc(100dvh - 2rem);
  padding: 0;
  overflow: auto;
  border: 3px solid #b00000;
  border-radius: 4px;
  background: var(--surface);
  color: var(--text-primary);
}
.urgent::backdrop {
  background: rgb(0 0 0 / 60%);
}
.urgent[open] {
  animation: show 0.15s ease-out;
}
.head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  padding: 0.7rem 1rem;
  background: #b00000;
  color: #ffffff;
}
h2 {
  margin: 0;
  font-size: 1.5rem;
  line-height: 1.2;
}
.tag {
  flex-shrink: 0;
  padding: 0.1rem 0.45rem;
  border: 1px solid #ffffff;
  font-size: var(--font-s);
  font-weight: 700;
}
.body {
  padding: 1rem 1rem 0.25rem;
}
.main {
  margin: 0 0 0.75rem;
  font-size: 1.15rem;
  font-weight: 700;
  line-height: 1.5;
}
.advice {
  margin: 0 0 0.75rem;
  color: var(--danger-text);
  font-weight: 700;
  line-height: 1.5;
}
.more {
  margin: 0 0 0.75rem;
  padding: 0.6rem 0 0 1.2rem;
  border-top: 1px solid var(--border);
  line-height: 1.5;
}
.src {
  margin: 0;
  color: var(--text-secondary);
  font-size: var(--font-s);
}
.actions {
  display: flex;
  flex-direction: column;
  align-items: stretch;
  gap: 0.25rem;
  padding: 0.75rem 1rem 1rem;
}
.primary {
  min-height: 48px;
  border: 0;
  border-radius: 4px;
  background: #b00000;
  color: #ffffff;
  font: inherit;
  font-size: 1.05rem;
  font-weight: 700;
  cursor: pointer;
}
.link {
  min-height: 44px;
  border: 0;
  background: transparent;
  color: var(--accent);
  font: inherit;
  text-decoration: underline;
  cursor: pointer;
}
.primary:focus-visible,
.link:focus-visible {
  outline: 3px solid var(--focus);
  outline-offset: 2px;
}
@keyframes show {
  from {
    opacity: 0;
  }
}
@media (prefers-reduced-motion: reduce) {
  .urgent[open] {
    animation: none;
  }
}
</style>
