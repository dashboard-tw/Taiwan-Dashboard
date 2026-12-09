<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { computed } from 'vue'
import { formatNumber } from '../../lib/format'
import portraits from '../../data/portraits.json'
import VoteStamp from './VoteStamp.vue'

// 每一筆的標籤是「姓名、政黨、當選、照片網址」四行，第三行空白是未當選，第四行是中選會照片
const props = defineProps<{
  labels: string[]
  values: (number | null)[]
  decimals: number
  unit: string
  label: string
}>()

type Portrait = { file: string; author: string; license: string; source: string }
const photos = portraits as Record<string, Portrait>
const base = import.meta.env.BASE_URL

// 政黨代表色只當輔助，政黨名稱一定以文字呈現
const PARTY_COLORS: Record<string, string> = {
  民主進步黨: '#1b9431',
  中國國民黨: '#1f3fae',
  台灣民眾黨: '#1f9e9e',
  親民黨: '#e8590c',
  時代力量: '#c99700',
}

// 開票前所有人一律中性色，避免投票日出現差別呈現
const counting = computed(() => props.values.some((v) => v !== null))

const items = computed(() =>
  props.labels.map((text, i) => {
    const [name = '', party = '', mark = '', cec = ''] = text.split('\n')
    return {
      name,
      party,
      elected: mark === '當選',
      value: props.values[i] ?? null,
      color: counting.value
        ? (Object.entries(PARTY_COLORS).find(([k]) => party.includes(k))?.[1] ?? '#7a7d82')
        : '#7a7d82',
      photo: cec.startsWith('/api/')
        ? {
            src: cec,
            author: '中央選舉委員會',
            license: '候選人登記照片',
            source: 'https://info.cec.gov.tw/vote2026/',
          }
        : photos[name]
          ? { ...photos[name], src: `${base}portraits/${photos[name].file}` }
          : null,
    }
  }),
)

const max = computed(() => Math.max(...items.value.map((i) => i.value ?? 0), 1))
const credits = computed(() =>
  items.value.filter((i) => i.photo).map((i) => ({ name: i.name, ...i.photo! })),
)
</script>

<template>
  <div class="candidates">
    <ol :aria-label="label">
      <li v-for="it in items" :key="it.name + it.party" :class="{ elected: it.elected }">
        <img
          v-if="it.photo"
          :src="it.photo.src"
          alt=""
          width="48"
          height="48"
          loading="lazy"
          decoding="async"
        />
        <span v-else class="initial" aria-hidden="true" :style="{ borderColor: it.color }">{{
          it.name.slice(0, 1)
        }}</span>
        <div class="who">
          <span class="name"
            ><strong>{{ it.name }}</strong
            ><span v-if="it.elected" class="badge"><VoteStamp />當選</span></span
          >
          <span class="party"
            ><i aria-hidden="true" :style="{ background: it.color }"></i>{{ it.party }}</span
          >
        </div>
        <span v-if="it.value === null" class="value pending">尚未開票</span>
        <span v-else class="value"
          >{{ formatNumber(it.value, decimals) }}<small v-if="unit"> {{ unit }}</small></span
        >
        <span class="bar" aria-hidden="true"
          ><span
            :style="{ width: `${((it.value ?? 0) / max) * 100}%`, background: it.color }"
          ></span
        ></span>
      </li>
    </ol>
    <details v-if="credits.length" class="credits">
      <summary>照片來源</summary>
      <ul>
        <li v-for="c in credits" :key="c.name">
          {{ c.name }}：<a :href="c.source" rel="noopener">{{ c.author }}</a
          >，{{ c.license }}
        </li>
      </ul>
    </details>
  </div>
</template>

<style scoped>
.candidates {
  height: 100%;
  overflow-y: auto;
}
ol {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(min(100%, 16.25rem), 1fr));
  gap: 8px;
  margin: 0;
  padding: 0;
  list-style: none;
}
li {
  display: grid;
  grid-template-columns: 48px minmax(0, 1fr) auto;
  grid-template-areas:
    'photo who value'
    'photo bar bar';
  align-items: center;
  column-gap: 10px;
  row-gap: 6px;
  padding: 8px 10px;
  border: 1px solid var(--border);
  border-radius: 10px;
  background: var(--surface);
}
li.elected {
  border-color: var(--text-primary);
  box-shadow: inset 4px 0 0 var(--text-primary);
}
img,
.initial {
  grid-area: photo;
  width: 48px;
  height: 48px;
  border-radius: 50%;
  object-fit: cover;
  object-position: center 20%;
  background: var(--surface-muted);
}
.initial {
  display: grid;
  place-items: center;
  box-sizing: border-box;
  border: 3px solid;
  color: var(--text-primary);
  font-size: 1.375rem;
  font-weight: 700;
}
.who {
  grid-area: who;
  display: flex;
  flex-direction: column;
  min-width: 0;
}
.name {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px 6px;
}
.who strong {
  white-space: nowrap;
  color: var(--text-primary);
  font-size: var(--font-m, 16px);
  font-weight: 700;
}
.party {
  display: flex;
  min-width: 0;
  align-items: center;
  gap: 6px;
  color: var(--text-muted);
  font-size: var(--font-s);
}
.party i {
  flex-shrink: 0;
  width: 10px;
  height: 10px;
  border-radius: 2px;
}
.value {
  grid-area: value;
  white-space: nowrap;
  color: var(--text-primary);
  font-size: 1.25rem;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
}
.value.pending {
  color: var(--text-muted);
  font-size: var(--font-s);
  font-weight: 400;
}
.value small {
  color: var(--text-muted);
  font-size: var(--font-s);
  font-weight: 400;
}
.badge {
  display: inline-flex;
  align-items: center;
  gap: 0.2rem;
  color: var(--danger-text);
  font-size: var(--font-s);
  font-weight: 800;
  letter-spacing: 0.05em;
}
.bar {
  grid-area: bar;
  height: 6px;
  border-radius: 3px;
  background: var(--surface-muted);
  overflow: hidden;
}
.bar span {
  display: block;
  height: 100%;
  border-radius: 3px;
}
.credits {
  margin-top: 8px;
  color: var(--text-muted);
  font-size: var(--font-s);
}
.credits summary {
  cursor: pointer;
}
.credits ul {
  margin: 4px 0 0;
  padding-left: 18px;
}
.credits a {
  color: inherit;
  text-decoration: underline;
}
</style>
