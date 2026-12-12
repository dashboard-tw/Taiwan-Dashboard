<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { nextTick, ref, watch } from 'vue'
import DialogContainer from '../dialogs/DialogContainer.vue'

export interface WizardStep {
  title: string
  sub: string
}

const props = defineProps<{
  open: boolean
  title: string
  sub?: string
  steps: WizardStep[]
  current: number
  reachable: number
  busy?: boolean
  finish: string
  foot?: string
  hint?: string
  error?: string
}>()
const emit = defineEmits<{ close: []; go: [number]; next: [] }>()

const body = ref<HTMLElement | null>(null)

watch(
  () => props.current,
  async () => {
    await nextTick()
    body.value?.scrollTo({ top: 0 })
    setTimeout(() => body.value?.querySelector<HTMLElement>('h2')?.focus(), 320)
  },
)

const paneBox = ref<HTMLElement | null>(null)
function lockHeight() {
  const el = paneBox.value
  if (!el || !matchMedia('(max-width: 40em)').matches) return
  if (matchMedia('(prefers-reduced-motion: reduce)').matches) return
  el.style.height = `${el.offsetHeight}px`
  el.style.overflow = 'hidden'
}
function growHeight() {
  const el = paneBox.value
  if (!el || !el.style.height) return
  const from = el.offsetHeight
  const box = el.closest<HTMLElement>('.wz')
  const room = box ? parseFloat(getComputedStyle(box).maxHeight) - box.offsetHeight : Infinity
  el.style.height = 'auto'
  const to = Math.min(el.offsetHeight, from + Math.max(0, room))
  const done = (e?: TransitionEvent) => {
    if (e && (e.target !== el || e.propertyName !== 'height')) return
    el.style.height = ''
    el.style.overflow = ''
    el.style.transition = ''
    el.removeEventListener('transitionend', done)
  }
  if (from === to) return done()
  el.style.height = `${from}px`
  void el.offsetHeight
  el.style.transition = 'height 0.3s cubic-bezier(0.22, 1, 0.36, 1)'
  el.style.height = `${to}px`
  el.addEventListener('transitionend', done)
}

function go(i: number) {
  if (i >= 0 && i <= props.reachable) emit('go', i)
}
</script>

<template>
  <DialogContainer :open="open" :label="title" panel-class="wz-panel" @close="emit('close')">
    <div class="wz">
      <aside class="wz-rail">
        <p class="wz-title">{{ title }}</p>
        <p v-if="sub" class="wz-rail-sub">{{ sub }}</p>
        <ol class="wz-steps">
          <li v-for="(s, i) in steps" :key="s.title">
            <button
              type="button"
              class="wz-st"
              :class="{ cur: i === current, done: i < current }"
              :disabled="i > reachable"
              :aria-current="i === current ? 'step' : undefined"
              @click="go(i)"
            >
              <span class="wz-num"
                ><span v-if="i < current" class="mi" aria-hidden="true">check</span
                ><template v-else>{{ i + 1 }}</template></span
              >
              <span class="wz-lab"
                >{{ s.title }}<small>{{ s.sub }}</small></span
              >
            </button>
          </li>
        </ol>
        <p v-if="foot" class="wz-foot">{{ foot }}</p>
      </aside>

      <section class="wz-main">
        <div class="wz-top">
          <span class="wz-kicker">步驟 {{ current + 1 }} / {{ steps.length }}</span>
          <ol class="wz-dots">
            <li v-for="(s, i) in steps" :key="s.title">
              <button
                type="button"
                class="wz-st"
                :class="{ cur: i === current, done: i < current }"
                :disabled="i > reachable"
                :aria-current="i === current ? 'step' : undefined"
                :aria-label="`步驟 ${i + 1}：${s.title}`"
                @click="go(i)"
              >
                <span class="wz-num"
                  ><span v-if="i < current" class="mi" aria-hidden="true">check</span
                  ><template v-else>{{ i + 1 }}</template></span
                ><span class="wz-dl" aria-hidden="true">{{ s.title }}</span>
              </button>
            </li>
          </ol>
          <button type="button" class="wz-x" aria-label="關閉" @click="emit('close')">
            <span class="mi" aria-hidden="true">close</span>
          </button>
        </div>

        <div ref="body" class="wz-body">
          <div ref="paneBox" class="wz-panebox">
            <Transition name="wz-pane" mode="out-in" @before-leave="lockHeight" @enter="growHeight">
              <div :key="current" class="wz-pane">
                <slot />
              </div>
            </Transition>
          </div>
          <p v-if="hint" class="wz-warn" role="alert">{{ hint }}</p>
          <p v-if="error" class="wz-warn" role="alert">{{ error }}</p>
        </div>

        <div class="wz-ft">
          <span class="wz-prog">{{
            current < steps.length - 1 ? `接下來：${steps[current + 1]!.title}` : '最後一步'
          }}</span>
          <button
            type="button"
            class="wz-b wz-back"
            :disabled="current === 0"
            @click="go(current - 1)"
          >
            上一步
          </button>
          <button type="button" class="wz-b wz-next" :disabled="busy" @click="emit('next')">
            {{ current < steps.length - 1 ? '下一步' : busy ? '送出中' : finish }}
          </button>
        </div>
      </section>
    </div>
  </DialogContainer>
</template>

<style>
.dialog-panel.wz-panel {
  padding: 0;
  overflow: hidden;
  border-color: color-mix(in srgb, var(--border) 60%, transparent);
  border-radius: 18px;
  box-shadow: 0 1.75rem 5rem rgb(0 0 0 / 50%);
}
.wz {
  display: grid;
  grid-template-columns: 13.5rem minmax(0, 1fr);
  width: min(48rem, calc(100vw - 2rem));
  height: min(36rem, calc(100vh - 2rem));
}
.wz-rail {
  display: flex;
  flex-direction: column;
  padding: 1.4rem 1rem;
  border-right: 1px solid var(--border);
  background: var(--surface-muted);
}
.wz-title {
  margin: 0 0 0.25rem;
  font-weight: 600;
}
.wz-rail-sub {
  margin: 0 0 1.4rem;
  color: var(--text-secondary);
  font-size: var(--font-s);
  line-height: 1.5;
}
.wz-steps {
  margin: 0;
  padding: 0;
  list-style: none;
}
.wz-steps li {
  position: relative;
  margin-bottom: 0.4rem;
}
.wz-steps li:not(:last-child)::after {
  content: '';
  position: absolute;
  top: calc(1.95rem + 4px);
  bottom: calc(-0.85rem + 4px);
  left: calc(1.15rem - 1px);
  width: 2px;
  border-radius: 2px;
  background: var(--border);
  pointer-events: none;
}
.wz-steps li:has(.done)::after {
  background: #2a6fd0;
}
.wz-st {
  display: flex;
  align-items: flex-start;
  gap: 0.7rem;
  width: 100%;
  padding: 0.45rem 0.4rem;
  border: 0;
  border-radius: 10px;
  background: transparent;
  color: var(--text-secondary);
  font: inherit;
  text-align: left;
  cursor: pointer;
}
.wz-st:hover:not(:disabled) {
  background: color-mix(in srgb, var(--text-primary) 6%, transparent);
}
.wz-st:disabled {
  cursor: default;
}
.wz-num {
  display: grid;
  flex: none;
  place-items: center;
  width: 1.5rem;
  height: 1.5rem;
  border: 1.5px solid var(--border);
  border-radius: 50%;
  background: var(--surface-muted);
  font-size: 0.75rem;
  font-weight: 600;
  transition:
    background 0.25s,
    border-color 0.25s,
    box-shadow 0.25s;
}
.wz-num .mi {
  font-size: 0.95rem;
}
.wz-st.cur .wz-num,
.wz-st.done .wz-num {
  border-color: #2a6fd0;
  background: #2a6fd0;
  color: #fff;
}
.wz-st.cur .wz-num {
  box-shadow: 0 0 0 4px rgb(90 156 248 / 18%);
}
.wz-lab {
  padding-top: 0.15rem;
  font-size: 0.85rem;
  line-height: 1.3;
}
.wz-lab small {
  display: block;
  margin-top: 0.15rem;
  color: var(--text-muted);
  font-size: 0.72rem;
}
.wz-st.cur .wz-lab,
.wz-st.done .wz-lab {
  color: var(--text-primary);
}
.wz-foot {
  margin: auto 0 0;
  color: var(--text-muted);
  font-size: 0.72rem;
  line-height: 1.6;
}
.wz-main {
  display: flex;
  flex-direction: column;
  min-height: 0;
}
.wz-top {
  display: flex;
  align-items: center;
  padding: 1.1rem 1.4rem 0;
}
.wz-dots {
  display: none;
}
.wz-panebox {
  display: flow-root;
}
.wz-kicker {
  color: #5a9cf8;
  font-size: 0.75rem;
  font-weight: 600;
  letter-spacing: 0.04em;
}
.wz-x {
  display: grid;
  place-items: center;
  width: 2rem;
  height: 2rem;
  margin-left: auto;
  border: 1px solid var(--border);
  border-radius: 9px;
  background: transparent;
  color: var(--text-secondary);
  cursor: pointer;
}
.wz-x:hover {
  color: var(--text-primary);
}
.wz-x .mi {
  font-size: 1.1rem;
}
.wz-body {
  flex: 1;
  min-height: 0;
  padding: 0.4rem 1.4rem 1.25rem;
  overflow-y: auto;
}
.wz-pane-enter-active {
  transition:
    opacity 0.3s cubic-bezier(0.2, 0.7, 0.2, 1),
    transform 0.3s cubic-bezier(0.2, 0.7, 0.2, 1);
}
.wz-pane-leave-active {
  transition: opacity 0.12s ease;
}
.wz-pane-enter-from {
  opacity: 0;
  transform: translateY(0.5rem);
}
.wz-pane-leave-to {
  opacity: 0;
}
@media (prefers-reduced-motion: reduce) {
  .wz-pane-enter-active,
  .wz-pane-leave-active {
    transition: none;
  }
}
.wz-warn {
  margin: 0.9rem 0 0;
  color: var(--danger-text);
  font-size: 0.8rem;
}
.wz-ft {
  display: flex;
  align-items: center;
  gap: 0.6rem;
  padding: 0.85rem 1.4rem;
  border-top: 1px solid var(--border);
}
.wz-prog {
  color: var(--text-muted);
  font-size: 0.75rem;
}
.wz-b {
  padding: 0.55rem 1.15rem;
  border-radius: 10px;
  font: inherit;
  font-size: 0.85rem;
  font-weight: 500;
  cursor: pointer;
  transition:
    background 0.15s,
    opacity 0.15s;
}
.wz-back {
  margin-left: auto;
  border: 1px solid var(--border);
  background: transparent;
  color: var(--text-secondary);
}
.wz-back:disabled {
  opacity: 0.35;
  cursor: default;
}
.wz-next {
  border: 0;
  background: #2a6fd0;
  color: #fff;
  box-shadow: 0 6px 18px rgb(42 111 208 / 35%);
}
.wz-next:hover:not(:disabled) {
  background: #3479dc;
}
.wz-next:disabled {
  opacity: 0.6;
  cursor: default;
}

/* 步驟內容共用 */
.wz-pane h2 {
  margin: 0.4rem 0 0.25rem;
  font-size: 1.3rem;
  font-weight: 650;
  letter-spacing: -0.01em;
  outline: none;
}
.wz-pane .wz-sub {
  margin: 0 0 1.15rem;
  color: var(--text-secondary);
  font-size: 0.85rem;
}
.wz-cards {
  display: grid;
  gap: 0.65rem;
}
.wz-cards.cols2 {
  grid-template-columns: repeat(2, minmax(0, 1fr));
}
.wz-card {
  display: flex;
  align-items: center;
  gap: 0.9rem;
  padding: 0.9rem 1rem;
  border: 1px solid var(--border);
  border-radius: 14px;
  background: transparent;
  color: var(--text-primary);
  font: inherit;
  text-align: left;
  cursor: pointer;
  transition:
    border-color 0.2s,
    background 0.2s;
}
.wz-cards.compact .wz-card {
  padding: 0.7rem 0.9rem;
}
.wz-card:hover {
  border-color: color-mix(in srgb, #5a9cf8 45%, var(--border));
}
.wz-card .wz-ico {
  display: grid;
  flex: none;
  place-items: center;
  width: 2.5rem;
  height: 2.5rem;
  border-radius: 11px;
  background: var(--surface-muted);
  color: var(--text-secondary);
}
.wz-card .wz-ico .mi {
  font-size: 1.3rem;
}
.wz-card-text {
  display: flex;
  flex-direction: column;
  gap: 0.1rem;
  min-width: 0;
  color: var(--text-secondary);
  font-size: 0.78rem;
}
.wz-card-text b {
  color: var(--text-primary);
  font-size: 0.9rem;
  font-weight: 600;
}
.wz-rd {
  flex: none;
  width: 1.1rem;
  height: 1.1rem;
  margin-left: auto;
  border: 1.5px solid var(--border);
  border-radius: 50%;
  transition: border 0.2s;
}
.wz-card.on {
  border-color: #4d86e6;
  background: color-mix(in srgb, #5a9cf8 9%, transparent);
}
.wz-card.on .wz-ico {
  background: color-mix(in srgb, #5a9cf8 18%, transparent);
  color: #5a9cf8;
}
.wz-card.on .wz-rd {
  border: 5px solid #5a9cf8;
}
.wz-f {
  display: block;
  margin: 0 0 0.9rem;
  padding: 0;
  border: 0;
}
.wz-row2 {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0 0.75rem;
}
.wz-l {
  display: flex;
  justify-content: space-between;
  margin-bottom: 0.35rem;
  padding: 0;
  color: var(--text-secondary);
  font-size: 0.78rem;
  font-weight: 500;
}
.wz-l > .req-mark,
.wz-l > em {
  margin-right: auto;
}
.wz-l em {
  margin-left: 0.4rem;
  color: var(--text-muted);
  font-style: normal;
  font-weight: 400;
}
.wz-in {
  width: 100%;
  box-sizing: border-box;
  padding: 0.6rem 0.75rem;
  border: 1px solid var(--border);
  border-radius: 10px;
  background: var(--bg, var(--surface));
  color: var(--text-primary);
  font: inherit;
  font-size: 0.875rem;
  transition:
    border-color 0.2s,
    box-shadow 0.2s;
}
.wz-in:focus {
  border-color: #5a9cf8;
  outline: none;
  box-shadow: 0 0 0 3px rgb(90 156 248 / 20%);
}
textarea.wz-in {
  resize: none;
}
.wz-hint {
  display: flex;
  justify-content: space-between;
  margin: 0.3rem 0 0;
  color: var(--text-muted);
  font-size: 0.72rem;
}
.wz-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 0.45rem;
}
.wz-c {
  display: inline-flex;
  align-items: center;
  gap: 0.25rem;
  padding: 0.35rem 0.8rem;
  border: 1px solid var(--border);
  border-radius: 999px;
  background: transparent;
  color: var(--text-secondary);
  font: inherit;
  font-size: 0.8rem;
  cursor: pointer;
  transition:
    border-color 0.15s,
    background 0.15s;
}
.wz-c:hover {
  border-color: color-mix(in srgb, #5a9cf8 45%, var(--border));
}
.wz-c.on {
  border-color: #5a9cf8;
  background: color-mix(in srgb, #5a9cf8 22%, transparent);
  color: var(--text-primary);
  box-shadow: inset 0 0 0 1px #5a9cf8;
}
.wz-count {
  margin: 0.8rem 0 0;
  color: var(--text-secondary);
  font-size: 0.78rem;
}
.wz-sum {
  margin: 0;
  border: 1px solid var(--border);
  border-radius: 14px;
  overflow: hidden;
}
.wz-sum-row {
  display: grid;
  grid-template-columns: 6rem minmax(0, 1fr) auto;
  align-items: center;
  gap: 0.6rem;
  padding: 0.6rem 0.9rem;
  border-bottom: 1px solid var(--border);
  font-size: 0.85rem;
}
.wz-sum-row:last-child {
  border-bottom: 0;
}
.wz-sum-row dt {
  color: var(--text-secondary);
}
.wz-sum-row dd {
  margin: 0;
  overflow-wrap: anywhere;
  white-space: pre-line;
}
.wz-edit {
  padding: 0.15rem 0.4rem;
  border: 0;
  border-radius: 6px;
  background: transparent;
  color: #5a9cf8;
  font: inherit;
  font-size: 0.78rem;
  cursor: pointer;
}
.wz-edit:hover {
  background: color-mix(in srgb, #5a9cf8 12%, transparent);
}
.wz-rules {
  margin: 0.9rem 0 0.4rem;
  padding: 0.75rem 0.9rem 0.75rem 2rem;
  border-radius: 12px;
  background: var(--surface-muted);
  color: var(--text-secondary);
  font-size: 0.78rem;
  line-height: 1.85;
}
.wz-ck {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  margin-top: 0.55rem;
  font-size: 0.85rem;
  cursor: pointer;
}
.wz-ck input {
  width: 1rem;
  height: 1rem;
  accent-color: #2a6fd0;
}
@media (max-width: 40em) {
  .wz {
    display: flex;
    flex-direction: column;
    height: auto;
    max-height: calc(100vh - 2rem);
    max-height: calc(100dvh - 2rem);
  }
  .wz-main {
    flex: 0 1 auto;
    min-height: 0;
  }
  .wz-kicker {
    display: none;
  }
  .wz-top {
    align-items: flex-start;
    margin: 0 1.1rem;
    padding: 0.9rem 0 0.75rem;
    border-bottom: 1px solid var(--border);
  }
  .wz-dots {
    display: flex;
    flex: 1;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  .wz-dots li {
    position: relative;
    display: flex;
    flex: 1;
    justify-content: center;
  }
  .wz-dots li:not(:last-child)::after {
    content: '';
    position: absolute;
    top: calc(0.2rem + 0.875rem - 1px);
    left: calc(50% + 1.2rem);
    right: calc(-50% + 1.2rem);
    height: 2px;
    border-radius: 1px;
    background: var(--border);
  }
  .wz-dots li:has(.done)::after {
    background: #2a6fd0;
  }
  .wz-dots .wz-st {
    display: flex;
    flex: none;
    flex-direction: column;
    gap: 0.35rem;
    align-items: center;
    width: auto;
    padding: 0.2rem;
  }
  .wz-dots .wz-num {
    width: 1.75rem;
    height: 1.75rem;
  }
  .wz-dl {
    color: var(--text-muted);
    font-size: 0.7rem;
    white-space: nowrap;
  }
  .wz-st.cur .wz-dl,
  .wz-st.done .wz-dl {
    color: var(--text-primary);
  }
  .wz-st.cur .wz-dl {
    font-weight: 600;
  }
  .wz-rail {
    display: none;
  }
  .wz-ft {
    padding: 0.8rem 1.1rem;
  }
  .wz-prog {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .wz-cards.cols2,
  .wz-row2 {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
