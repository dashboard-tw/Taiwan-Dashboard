<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import BrandMark from './layout/BrandMark.vue'
import SiteHeader from './layout/SiteHeader.vue'

const props = defineProps<{
  title: string
  subtitle: string
  icon: 'lock' | 'missing'
  why: string
  what: string
  ray?: string
}>()

const rayPattern = /^[0-9a-f]{16}$/
const rayId = ref(rayPattern.test(props.ray ?? '') ? (props.ray ?? '') : '')
const ip = ref('')
const ipState = ref<'hidden' | 'loading' | 'shown' | 'failed'>('hidden')

async function trace() {
  const r = await fetch('/cdn-cgi/trace', { cache: 'no-store' })
  if (!r.ok) throw new Error(String(r.status))
  const ray = (r.headers.get('cf-ray') ?? '').split('-')[0] ?? ''
  const line = (await r.text()).split('\n').find((l) => l.startsWith('ip='))
  return { ray, ip: line ? line.slice(3).trim() : '' }
}

onMounted(async () => {
  if (rayId.value) return
  try {
    const t = await trace()
    if (rayPattern.test(t.ray)) rayId.value = t.ray
  } catch {
    rayId.value = ''
  }
})

async function showIp() {
  ipState.value = 'loading'
  try {
    const t = await trace()
    ip.value = t.ip
    ipState.value = t.ip ? 'shown' : 'failed'
  } catch {
    ipState.value = 'failed'
  }
}
</script>

<template>
  <div class="err">
    <a class="skip" href="#main">跳到主要內容</a>
    <RouterLink class="skip" to="/sitemap">網站導覽</RouterLink>
    <SiteHeader class="site-header" no-sidebar />
    <div class="wrap top">
      <h1>{{ title }}</h1>
      <p class="sub">{{ subtitle }}</p>
    </div>

    <div class="stage" aria-hidden="true">
      <div class="wrap">
        <div class="bar">
          <i></i><i></i><i></i>
          <svg class="tab" viewBox="0 0 120 20" preserveAspectRatio="none">
            <path d="M0 20 4 2Q4.5 0 7 0H113Q115.5 0 116 2L120 20Z" />
          </svg>
        </div>
        <div class="pane">
          <span class="badge" :class="icon">
            <svg v-if="icon === 'lock'" viewBox="0 0 24 24">
              <rect x="5" y="10.5" width="14" height="10" rx="2" />
              <path d="M8.5 10.5V7.5a3.5 3.5 0 0 1 7 0v3" />
              <path d="M12 14.5v2.5" />
            </svg>
            <svg v-else viewBox="0 0 24 24">
              <path d="M9.2 9a3 3 0 1 1 4.3 2.7c-.9.4-1.5 1.1-1.5 2.1v.4" />
              <path d="M12 17.5v.01" />
            </svg>
          </span>
        </div>
      </div>
    </div>

    <main id="main" class="wrap cols">
      <section aria-labelledby="err-why">
        <h2 id="err-why">{{ why }}</h2>
        <slot name="why" />
      </section>
      <section aria-labelledby="err-what">
        <h2 id="err-what">{{ what }}</h2>
        <slot name="what" />
      </section>
    </main>

    <footer class="wrap">
      <p class="foot">
        <span v-if="rayId"
          >Cloudflare Ray ID：<strong>{{ rayId }}</strong></span
        >
        <span
          >你的 IP：<strong v-if="ipState === 'shown'">{{ ip }}</strong
          ><template v-else-if="ipState === 'failed'">讀取失敗</template
          ><button
            v-else
            type="button"
            class="reveal"
            :disabled="ipState === 'loading'"
            @click="showIp"
          >
            點擊顯示
          </button></span
        >
        <span
          ><RouterLink to="/" class="brand"><BrandMark class="mark" />臺灣儀表板</RouterLink></span
        >
      </p>
    </footer>
  </div>
</template>

<style scoped>
.err {
  min-height: 100vh;
  background: var(--surface);
  color: var(--text-primary);
}
.skip {
  position: absolute;
  left: -999em;
}
.skip:focus {
  left: 1rem;
  top: 1rem;
  z-index: 9;
  padding: 0.5rem 1rem;
  border-radius: var(--radius);
  background: var(--surface);
}
.wrap {
  width: 100%;
  max-width: 62.5rem;
  margin: 0 auto;
  padding: 0 1.25rem;
}
.top {
  padding-top: 2.25rem;
  padding-bottom: 2rem;
}
h1 {
  margin: 0;
  font-size: 3.75rem;
  font-weight: 300;
  line-height: 1.2;
}
.sub {
  margin: 0.25rem 0 0;
  color: var(--text-secondary);
  font-size: 1.875rem;
  font-weight: 300;
  line-height: 1.3;
}
.site-header :deep(.menu-toggle) {
  display: none;
}
.stage {
  --band: color-mix(in srgb, var(--surface), var(--text-primary) 7%);
  --edge: color-mix(in srgb, var(--band), #000000 7%);
  padding-top: 3.75rem;
  background: linear-gradient(var(--edge), var(--band) 3%, var(--band) 97%, var(--edge));
}
.bar {
  display: flex;
  align-items: center;
  gap: 0.4rem;
  height: 1.75rem;
  padding: 0 0.6rem;
  border-radius: 0.375rem 0.375rem 0 0;
  background: var(--border-strong);
}
.bar i {
  width: 0.75rem;
  height: 0.75rem;
  border-radius: 50%;
  background: var(--surface);
}
.tab {
  align-self: flex-end;
  width: 7.75rem;
  height: 1.25rem;
  margin-left: 0.6rem;
  fill: var(--band);
}
.pane {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 21.75rem;
  border-top: 1.5rem solid var(--band);
  background: var(--surface);
}
.badge {
  display: grid;
  place-items: center;
  width: 10rem;
  height: 10rem;
  border-radius: 50%;
  background: var(--accent-strong);
  color: #ffffff;
}
.badge.missing {
  background: #c27c0e;
}
.badge svg {
  width: 5rem;
  height: 5rem;
  fill: none;
  stroke: currentColor;
  stroke-width: 2.4;
  stroke-linecap: round;
  stroke-linejoin: round;
}
.cols {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 2.8rem;
  padding-top: 2rem;
  padding-bottom: 2rem;
}
h2 {
  margin: 0 0 1rem;
  font-size: 1.875rem;
  font-weight: 300;
  line-height: 1.3;
}
.cols :deep(p),
.cols :deep(ul) {
  margin: 0 0 0.75rem;
  color: var(--text-secondary);
  font-size: 0.9375rem;
  line-height: 1.6;
}
.cols :deep(ul) {
  padding-left: 1.25rem;
}
.cols :deep(a) {
  color: var(--accent);
}
.cols :deep(.path code) {
  color: var(--text-primary);
  font-size: 0.875rem;
  overflow-wrap: anywhere;
}
.cols :deep(.actions) {
  display: flex;
  flex-wrap: wrap;
  gap: 0.6rem;
  margin-top: 1rem;
}
.cols :deep(.btn) {
  display: inline-flex;
  align-items: center;
  padding: 0.5rem 1rem;
  border: 1px solid var(--border-strong);
  border-radius: var(--radius);
  color: var(--text-primary);
  font-size: 0.9375rem;
  text-decoration: none;
}
.cols :deep(.btn:hover) {
  background: var(--surface-muted);
}
.cols :deep(.btn.primary) {
  border-color: transparent;
  background: var(--accent-strong);
  color: #ffffff;
}
.cols :deep(.btn.primary:hover) {
  opacity: 0.88;
}
.foot {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 0.25rem 0;
  margin: 0;
  padding: 2.5rem 0;
  border-top: 1px solid var(--border);
  color: var(--text-secondary);
  font-size: 0.8125rem;
}
.foot > span + span::before {
  content: '•';
  margin: 0 0.5rem;
}
.foot strong {
  color: var(--text-primary);
  font-weight: 600;
}
.reveal {
  padding: 0;
  border: 0;
  background: none;
  color: var(--accent);
  font: inherit;
  cursor: pointer;
}
.reveal:hover {
  text-decoration: underline;
}
.brand {
  display: inline-flex;
  align-items: center;
  gap: 0.25rem;
  color: var(--accent);
  text-decoration: none;
}
.brand:hover {
  text-decoration: underline;
}
.mark {
  width: 0.9rem;
  height: 0.9rem;
  color: var(--text-primary);
}
@media (max-width: 40em) {
  .top {
    padding-top: 1.75rem;
    padding-bottom: 1.5rem;
  }
  h1 {
    font-size: 2.25rem;
  }
  .sub {
    font-size: 1.25rem;
  }
  .stage {
    padding-top: 2rem;
  }
  .pane {
    height: 12rem;
    border-top-width: 1rem;
  }
  .badge {
    width: 6rem;
    height: 6rem;
  }
  .badge svg {
    width: 3rem;
    height: 3rem;
  }
  .cols {
    grid-template-columns: minmax(0, 1fr);
    gap: 1.5rem;
  }
  h2 {
    font-size: 1.5rem;
  }
  .foot {
    flex-direction: column;
    align-items: flex-start;
    padding: 1.25rem 0 2rem;
  }
  .foot > span + span::before {
    content: none;
  }
}
</style>
