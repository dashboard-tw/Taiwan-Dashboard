<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { usePageTitle } from '../composables/usePageTitle'
import DocLayout from '../components/layout/DocLayout.vue'
import CodeBlock from '../components/developers/CodeBlock.vue'
import {
  BADGE_KINDS,
  BADGE_STYLES,
  SUPPORTER_SIZE,
  SUPPORTER_ZIP,
  badgeFile,
  supporterSnippet,
} from '../lib/partners'

usePageTitle('合作夥伴徽章')
</script>

<template>
  <div class="page">
    <DocLayout>
      <div class="page-title">
        <h1>合作夥伴徽章</h1>
      </div>

      <div class="doc">
        <p>臺灣儀表板的徽章有兩種。支持者徽章誰都可以用。合作夥伴徽章要由本站核發。</p>

        <h2>用途</h2>
        <table class="doc-table">
          <thead>
            <tr>
              <th scope="col">徽章</th>
              <th scope="col">表示</th>
              <th scope="col">怎麼取得</th>
            </tr>
          </thead>
          <tbody>
            <tr>
              <td>支持者</td>
              <td>你支持臺灣儀表板。不代表和本站合作。</td>
              <td>在這頁下載，不用申請。</td>
            </tr>
            <tr>
              <td>合作夥伴</td>
              <td>你和本站在營運、資料或技術上有實際合作。</td>
              <td>線上申請，本站審核後核發。</td>
            </tr>
          </tbody>
        </table>

        <h2>支持者徽章</h2>
        <p>可以放在網站、GitHub README、簡報或文件上。點徽章會連到臺灣儀表板首頁。</p>
        <table class="doc-table styles">
          <thead>
            <tr>
              <th scope="col">配色</th>
              <th scope="col">適合</th>
              <th scope="col">檔案</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="s in BADGE_STYLES" :key="s.style">
              <td>
                <span class="swatch" :class="s.dark ? 'dark' : 'light'">
                  <img
                    class="sup"
                    :src="badgeFile('supporter', s.style)"
                    :alt="`支持者徽章${s.label}`"
                    :width="SUPPORTER_SIZE.width"
                    :height="SUPPORTER_SIZE.height"
                  />
                </span>
              </td>
              <td>{{ s.use }}</td>
              <td>
                <a :href="badgeFile('supporter', s.style)" download>SVG</a>
              </td>
            </tr>
          </tbody>
        </table>
        <p><a :href="SUPPORTER_ZIP" download>全部下載</a>，ZIP 檔，內含 4 個 SVG。</p>

        <h3>網頁代碼</h3>
        <CodeBlock :code="supporterSnippet(false)" label="HTML" />
        <h3>Markdown</h3>
        <CodeBlock :code="supporterSnippet(true)" label="Markdown" />
        <p>
          寬 {{ SUPPORTER_SIZE.width }}、高 {{ SUPPORTER_SIZE.height }} 像素。四周至少留 8
          像素空白。
        </p>

        <h2>合作夥伴徽章</h2>
        <p>
          依合作內容核發其中一種。點徽章會開啟本站的認證頁，顯示合作夥伴的名稱、網址和合作內容。
        </p>
        <table class="doc-table">
          <tbody>
            <tr v-for="k in BADGE_KINDS" :key="k.kind">
              <td>
                <img
                  class="badge"
                  :src="badgeFile(k.kind, 'light')"
                  :alt="`${k.label}徽章`"
                  width="180"
                  height="28"
                />
              </td>
              <td>{{ k.desc }}</td>
            </tr>
          </tbody>
        </table>
        <p>核發後，徽章和專屬代碼會出現在合作夥伴專區，我們也會寄信通知你。</p>
        <p>
          想申請的話，請登入後到<RouterLink to="/me/partner">合作夥伴專區</RouterLink>填寫申請。
        </p>

        <h2>禁止事項</h2>
        <ol>
          <li>不要變形、改色、調淡，也不要改徽章上的字。</li>
          <li>不要自己製作相似的徽章。</li>
          <li>沒有經過核發，不能使用合作夥伴徽章，也不能把代碼借給別人。</li>
          <li>支持者徽章不能用來表示和本站合作，或受到本站認證、推薦。</li>
          <li>不要放在違法、詐騙或會誤導別人的網站上。</li>
          <li>合作結束後，請移除合作夥伴徽章。</li>
        </ol>
        <p>違反規範的話，本站會請你移除徽章，並停用合作夥伴徽章的認證頁。</p>

        <h2>聯絡</h2>
        <p>
          發現有人冒用徽章，或有其他問題，請寄信到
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
.badge {
  width: 11.25rem;
  height: 1.75rem;
}
.sup {
  width: 8.8125rem;
  height: 1.75rem;
}
.swatch {
  display: inline-block;
  padding: 0.5rem;
  border: 1px solid var(--border);
  border-radius: 0.25rem;
}
.swatch.light {
  background: #ffffff;
}
.swatch.dark {
  background: #161b22;
}
.styles td {
  vertical-align: middle;
}
</style>
