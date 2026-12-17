<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { usePageTitle } from '../composables/usePageTitle'
import DocLayout from '../components/layout/DocLayout.vue'

usePageTitle('品牌')

const colors = [
  { name: '深藍', hex: '#0d1b2e', use: '底色' },
  { name: '藍', hex: '#2f7ce0', use: '天氣與水情，40%' },
  { name: '青', hex: '#22b8a6', use: '空氣與環境，25%' },
  { name: '黃', hex: '#f5b638', use: '電力與能源，20%' },
  { name: '紅', hex: '#f06a5a', use: '地震與警特報，15%' },
]

const logos = [
  {
    label: '深色方形',
    use: 'App 圖示、社群頭像',
    bg: 'dark',
    preview: 'logo-square.svg',
    svg: 'logo-square.svg',
    png: 'logo-square-1024.png',
  },
  {
    label: '深色圓角',
    use: '簡報、文件',
    bg: 'none',
    preview: 'logo-rounded.svg',
    svg: 'logo-rounded.svg',
    png: 'logo-rounded-1024.png',
  },
  {
    label: '淺色',
    use: '淺色的簡報或文件',
    bg: 'light',
    preview: 'logo-light.svg',
    svg: 'logo-light.svg',
    png: 'logo-light-1024.png',
  },
  {
    label: '無底色白島',
    use: '放在深色背景上',
    bg: 'dark',
    preview: 'logo-mark-white.svg',
    svg: 'logo-mark-white.svg',
    png: 'logo-mark-white-1024.png',
  },
  {
    label: '無底色深島',
    use: '放在淺色背景上',
    bg: 'light',
    preview: 'logo-mark-dark.svg',
    svg: 'logo-mark-dark.svg',
    png: 'logo-mark-dark-1024.png',
  },
]

const wordmarks = [
  { label: '橫式深色字', use: '淺色背景', bg: 'light', file: 'logo-horizontal-light.png' },
  { label: '橫式白字', use: '深色背景', bg: 'dark', file: 'logo-horizontal-dark.png' },
]

const file = (name: string) => `/brand/${name}`
</script>

<template>
  <div class="page">
    <DocLayout>
      <div class="page-title">
        <h1>品牌</h1>
      </div>

      <div class="doc">
        <div class="hero">
          <img src="/brand/logo-rounded.svg" alt="臺灣儀表板 Logo" width="160" height="160" />
          <p>
            臺灣儀表板把政府的開放資料整理成圖表和地圖，免費提供給所有人使用。這頁介紹我們的想法和
            Logo 的設計，也提供 Logo 下載。
          </p>
        </div>

        <h2>理念</h2>
        <p>
          政府公開的資料其實很多，但大部分是表格或
          API，一般人很難直接拿來看。我們做的事情很單純，就是把這些資料畫出來。打開網頁，就能看到現在的狀況，也能和過去比較。
        </p>
        <p>
          圖表只呈現資料本身。每張圖都標出來源，我們不做預測，也不替你解讀。網站不收費、不放廣告，程式碼公開在
          GitHub。
        </p>
        <p>臺灣儀表板是雲際科技工作室的公益專案。</p>

        <h2>Logo 設計</h2>
        <p>
          Logo 由兩個部分組成。中間是臺灣本島，代表資料的範圍。外圈是一張圓餅圖，代表我們做的事。
        </p>
        <p>
          圓餅圖分成四段，對應網站上四大類資料。天氣與水情是大家最常關心的，所以藍色佔得最多，有
          40%。接著是空氣與環境、電力與能源，最後是地震與警特報。
        </p>

        <h2>顏色</h2>
        <table class="doc-table colors">
          <thead>
            <tr>
              <th scope="col">顏色</th>
              <th scope="col">色碼</th>
              <th scope="col">對應</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="c in colors" :key="c.hex">
              <td>
                <span class="chip" :style="{ background: c.hex }" aria-hidden="true"></span>
                {{ c.name }}
              </td>
              <td>
                <code>{{ c.hex }}</code>
              </td>
              <td>{{ c.use }}</td>
            </tr>
          </tbody>
        </table>

        <h2>名稱與字型</h2>
        <p>
          中文名稱是「臺灣儀表板」，「臺」用正體字。英文名稱是 Taiwan Dashboard。字型用思源黑體 Noto
          Sans TC，中文用粗體，英文用中等粗細。
        </p>

        <h2>下載</h2>
        <h3>圖示</h3>
        <table class="doc-table files">
          <thead>
            <tr>
              <th scope="col">樣式</th>
              <th scope="col">適合</th>
              <th scope="col">檔案</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="l in logos" :key="l.svg">
              <td>
                <span class="swatch" :class="l.bg">
                  <img :src="file(l.preview)" :alt="l.label" width="56" height="56" />
                </span>
              </td>
              <td>{{ l.label }}<br />{{ l.use }}</td>
              <td>
                <a :href="file(l.svg)" download>SVG</a>
                <a :href="file(l.png)" download>PNG</a>
              </td>
            </tr>
          </tbody>
        </table>

        <h3>橫式</h3>
        <table class="doc-table files">
          <tbody>
            <tr v-for="w in wordmarks" :key="w.file">
              <td>
                <span class="swatch wide" :class="w.bg">
                  <img :src="file(w.file)" :alt="w.label" width="192" height="60" />
                </span>
              </td>
              <td>{{ w.label }}<br />{{ w.use }}</td>
              <td><a :href="file(w.file)" download>PNG</a></td>
            </tr>
          </tbody>
        </table>

        <h2>使用規範</h2>
        <p>介紹本站、引用資料或寫報導時，都可以直接使用 Logo，不用另外申請。使用時請注意這幾點：</p>
        <ol>
          <li>保持原本的比例和顏色，不要加陰影或其他特效。</li>
          <li>四周至少留圖示寬度 10% 的空白。</li>
          <li>不要拿來表示和本站合作，或受到本站推薦。</li>
        </ol>

        <h2>來源</h2>
        <p>
          臺灣島的外形來自 SVG Repo 的
          <a href="https://www.svgrepo.com/svg/308354" target="_blank" rel="noopener">Taiwan</a
          >，CC0 授權。
        </p>

        <h2>聯絡</h2>
        <p>
          其他用途請寄信到
          <a href="mailto:support@dashboard.tw">support@dashboard.tw</a>。
        </p>
      </div>
    </DocLayout>
  </div>
</template>

<style scoped>
img {
  display: block;
}
.hero {
  display: flex;
  gap: 1.5rem;
  align-items: center;
  margin-bottom: 1rem;
}
.hero img {
  width: 10rem;
  height: 10rem;
  flex: none;
}
.hero p {
  margin: 0;
}
.chip {
  display: inline-block;
  width: 1rem;
  height: 1rem;
  margin-right: 0.5rem;
  border: 1px solid var(--border);
  border-radius: 0.25rem;
  vertical-align: -0.15em;
}
.swatch {
  display: inline-block;
  padding: 0.5rem;
  border: 1px solid var(--border);
  border-radius: 0.25rem;
}
.swatch img {
  width: 3.5rem;
  height: 3.5rem;
}
.swatch.wide img {
  width: 12rem;
  height: 3.75rem;
}
.swatch.light {
  background: #ffffff;
}
.swatch.dark {
  background: #161b22;
}
.files td,
.colors td {
  vertical-align: middle;
}
.files a + a {
  margin-left: 0.75rem;
}
@media (max-width: 40em) {
  .hero {
    flex-direction: column;
    align-items: flex-start;
  }
}
</style>
