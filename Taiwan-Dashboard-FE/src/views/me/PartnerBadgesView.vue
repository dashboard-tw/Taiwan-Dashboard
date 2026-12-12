<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import './me.css'
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { usePageTitle } from '../../composables/usePageTitle'
import { setMyPartners } from '../../composables/useMyBadges'
import { useAuth } from '../../stores/auth'
import CodeBlock from '../../components/developers/CodeBlock.vue'
import { getMyPartners, type Partner, type PartnerBadge } from '../../api/partners'
import { BADGE_STYLES, badgeColor, badgeFile, badgeLabel, badgeSnippet } from '../../lib/partners'

usePageTitle('我的徽章')

const route = useRoute()
const router = useRouter()
const auth = useAuth()
const list = ref<Partner[] | null>(null)
const error = ref('')

onMounted(async () => {
  try {
    list.value = await getMyPartners()
    if (auth.me) setMyPartners(list.value, auth.me.id)
  } catch {
    error.value = '無法載入，請重新整理。'
  }
})

const groups = computed(() => (list.value ?? []).filter((p) => p.badges.length > 0))

const picked = computed(() => {
  const all = groups.value.flatMap((p) => p.badges.map((b) => ({ p, b })))
  return all.find((x) => x.b.code === route.query.code) ?? all[0] ?? null
})

function pick(b: PartnerBadge) {
  void router.replace({ query: { code: b.code } })
}

const style = ref<Record<string, string>>({})
const popup = ref<Record<string, boolean>>({})
function styleOf(code: string) {
  return style.value[code] ?? 'light'
}
function isDark(code: string) {
  return BADGE_STYLES.find((s) => s.style === styleOf(code))?.dark ?? false
}

const copied = ref('')
async function copyCode(code: string) {
  try {
    await navigator.clipboard.writeText(code)
    copied.value = code
    setTimeout(() => {
      if (copied.value === code) copied.value = ''
    }, 2000)
  } catch {
    error.value = '無法複製，請手動選取代碼。'
  }
}

function day(iso: string) {
  return new Date(iso).toLocaleDateString('sv-SE', { timeZone: 'Asia/Taipei' })
}
</script>

<template>
  <div class="page me">
    <div class="page-title">
      <h1><span class="mi" aria-hidden="true">verified</span>我的徽章</h1>
      <div class="tools">
        <RouterLink to="/partners/badge">徽章使用規範</RouterLink>
      </div>
    </div>
    <p v-if="error" class="notice bad" role="alert">{{ error }}</p>
    <p v-else-if="!list" class="muted">載入中…</p>
    <section v-else-if="!picked" class="panel">
      <p class="none">
        還沒有核發的徽章。<RouterLink to="/me/partner">到合作夥伴專區申請</RouterLink>
      </p>
    </section>

    <div v-else class="grid">
      <section class="panel s4 picker" aria-labelledby="picker-title">
        <div class="panel-head"><h2 id="picker-title">組織和徽章</h2></div>
        <div v-for="p in groups" :key="p.id" class="org">
          <h3>{{ p.name }}</h3>
          <ul>
            <li v-for="b in p.badges" :key="b.code">
              <button
                type="button"
                :class="{ on: picked.b.code === b.code }"
                :aria-pressed="picked.b.code === b.code"
                @click="pick(b)"
              >
                <span
                  class="dot"
                  :style="{ background: badgeColor(b.kind) }"
                  aria-hidden="true"
                ></span
                >{{ badgeLabel(b.kind) }}
                <span class="state" :class="b.revoked_at ? 'off' : 'ok'">{{
                  b.revoked_at ? '已收回' : '有效'
                }}</span>
              </button>
            </li>
          </ul>
        </div>
      </section>

      <section class="panel s8 detail" aria-labelledby="detail-title">
        <div class="panel-head">
          <h2 id="detail-title">{{ picked.p.name }}・{{ badgeLabel(picked.b.kind) }}</h2>
        </div>
        <div class="top">
          <div v-if="!picked.b.revoked_at">
            <div class="canvas" :class="isDark(picked.b.code) ? 'dark' : 'light'">
              <img
                :src="badgeFile(picked.b.kind, styleOf(picked.b.code))"
                :alt="`${badgeLabel(picked.b.kind)}｜臺灣儀表板`"
                width="180"
                height="28"
              />
            </div>
            <div class="styles" role="group" aria-label="徽章樣式">
              <button
                v-for="s in BADGE_STYLES"
                :key="s.style"
                type="button"
                :class="{ on: styleOf(picked.b.code) === s.style }"
                :aria-pressed="styleOf(picked.b.code) === s.style"
                @click="style[picked.b.code] = s.style"
              >
                {{ s.label.replace('版', '') }}
              </button>
            </div>
          </div>
          <p v-else class="revoked">
            <span class="mi" aria-hidden="true">info</span>這個徽章已經收回，請從網站上移除。
          </p>
          <div>
            <dl>
              <dt>代碼</dt>
              <dd>
                <span class="code">{{ picked.b.code }}</span>
                <button type="button" class="link" @click="copyCode(picked.b.code)">
                  {{ copied === picked.b.code ? '已複製' : '複製' }}
                </button>
              </dd>
              <dt>類別</dt>
              <dd>{{ badgeLabel(picked.b.kind) }}</dd>
              <dt>核發日期</dt>
              <dd>{{ day(picked.b.issued_at) }}</dd>
              <template v-if="picked.b.revoked_at">
                <dt>收回日期</dt>
                <dd>{{ day(picked.b.revoked_at) }}</dd>
              </template>
              <dt>狀態</dt>
              <dd>
                <span class="state" :class="picked.b.revoked_at ? 'off' : 'ok'">{{
                  picked.b.revoked_at ? '已收回' : '有效'
                }}</span>
              </dd>
            </dl>
            <div class="actions">
              <a
                v-if="!picked.b.revoked_at"
                class="btn-highlight"
                :href="badgeFile(picked.b.kind, styleOf(picked.b.code))"
                download
                ><span class="mi" aria-hidden="true">download</span>下載 SVG</a
              >
              <a
                class="btn"
                :href="`/partners/badge/${picked.b.code}`"
                target="_blank"
                rel="noopener"
                ><span class="mi" aria-hidden="true">open_in_new</span>認證頁</a
              >
            </div>
          </div>
        </div>

        <div v-if="!picked.b.revoked_at" class="embed">
          <div class="embed-head">
            <h3>嵌入程式碼</h3>
            <div class="seg" role="group" aria-label="點徽章時">
              <button
                type="button"
                :class="{ on: popup[picked.b.code] !== false }"
                :aria-pressed="popup[picked.b.code] !== false"
                @click="popup[picked.b.code] = true"
              >
                開小視窗
              </button>
              <button
                type="button"
                :class="{ on: popup[picked.b.code] === false }"
                :aria-pressed="popup[picked.b.code] === false"
                @click="popup[picked.b.code] = false"
              >
                開新分頁
              </button>
            </div>
          </div>
          <CodeBlock
            :code="
              badgeSnippet(
                picked.b.code,
                picked.b.kind,
                popup[picked.b.code] !== false,
                picked.p.name,
              )
            "
            label="HTML"
          />
          <p class="hint">把 src 換成你放徽章檔案的位置。寬 180、高 28 像素，不要更改。</p>
        </div>
      </section>
    </div>
  </div>
</template>

<style scoped>
.none {
  margin: 0;
  color: var(--text-secondary);
}
.picker h3 {
  margin: 1rem 0 0.375rem;
  color: var(--text-secondary);
  font-size: 0.8125rem;
  font-weight: 400;
}
.picker ul {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
  margin: 0;
  padding: 0;
  list-style: none;
}
.picker li button {
  display: flex;
  gap: 0.5rem;
  align-items: center;
  width: 100%;
  padding: 0.5rem 0.625rem;
  border: 0;
  border-radius: 6px;
  background: transparent;
  color: var(--text-primary);
  font: inherit;
  font-size: 0.9375rem;
  text-align: left;
  cursor: pointer;
}
.picker li button:hover {
  background: var(--surface-muted);
}
.picker li button.on {
  background: var(--accent-soft);
  color: var(--accent);
}
.picker .state {
  margin-left: auto;
}
.dot {
  flex: none;
  width: 0.625rem;
  height: 0.625rem;
  border-radius: 50%;
}
.state {
  padding: 0.125rem 0.5rem;
  border-radius: 0.25rem;
  font-size: 0.75rem;
}
.state.ok {
  background: color-mix(in srgb, var(--verb-get) 14%, transparent);
  color: var(--verb-get);
}
.state.off {
  background: color-mix(in srgb, var(--danger-text) 12%, transparent);
  color: var(--danger-text);
}
.top {
  display: grid;
  grid-template-columns: minmax(0, 3fr) minmax(0, 2fr);
  gap: 1.5rem;
  align-items: start;
}
.canvas {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 11rem;
  border: 1px solid var(--border);
  border-radius: 0.5rem;
}
.canvas.light {
  background: #ffffff;
}
.canvas.dark {
  background: #0d0f12;
}
.canvas img {
  width: 17.5rem;
  max-width: 80%;
  height: auto;
}
.styles {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 0.5rem;
  margin-top: 0.75rem;
}
.styles button {
  padding: 0.4rem 0;
  border: 1px solid var(--border);
  border-radius: 0.375rem;
  background: var(--surface);
  color: var(--text-secondary);
  font: inherit;
  font-size: 0.875rem;
  white-space: nowrap;
  cursor: pointer;
}
.styles button.on {
  border-color: var(--accent);
  background: var(--accent-soft);
  color: var(--accent);
}
.revoked {
  display: flex;
  gap: 0.5rem;
  align-items: center;
  margin: 0;
  padding: 0.75rem 1rem;
  border-radius: 0.5rem;
  background: color-mix(in srgb, var(--danger-text) 12%, transparent);
  color: var(--danger-text);
}
dl {
  display: grid;
  grid-template-columns: max-content 1fr;
  gap: 0.75rem 1.5rem;
  margin: 0;
  font-size: 0.9375rem;
}
dt {
  color: var(--text-secondary);
}
dd {
  margin: 0;
  overflow-wrap: anywhere;
}
.code {
  font-family: var(--font-mono, monospace);
  letter-spacing: 0.04em;
}
.link {
  margin-left: 0.5rem;
  padding: 0;
  border: 0;
  background: none;
  color: var(--accent);
  font: inherit;
  font-size: 0.8125rem;
  cursor: pointer;
}
.actions {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
  margin-top: 1.25rem;
}
.embed {
  margin-top: 1.5rem;
  padding-top: 1.25rem;
  border-top: 1px dashed var(--border);
}
.embed-head {
  display: flex;
  flex-wrap: wrap;
  gap: 0.75rem;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 0.75rem;
}
.embed-head h3 {
  margin: 0;
  font-size: 0.9375rem;
}
.hint {
  margin: 0.5rem 0 0;
  color: var(--text-muted);
  font-size: 0.8125rem;
}
@media (max-width: 75em) {
  .grid > .picker,
  .grid > .detail {
    grid-column: 1 / -1;
  }
}
@media (max-width: 47.4375em) {
  .top {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
