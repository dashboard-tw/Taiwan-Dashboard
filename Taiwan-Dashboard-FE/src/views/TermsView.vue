<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import ApiTerms from '../components/ApiTerms.vue'
import { usePageTitle } from '../composables/usePageTitle'
import DocLayout from '../components/layout/DocLayout.vue'

usePageTitle('使用條款')

const CONTACT = 'support@dashboard.tw'
const TOC = [
  '條款的適用與同意',
  '服務內容',
  '非官方網站聲明',
  '帳號',
  '使用者義務與禁止行為',
  '資料與圖表的使用',
  '開放資料 API',
  '嵌入圖表',
  '智慧財產權',
  '免責聲明',
  '責任限制',
  '服務變更、中斷與終止',
  '第三方服務與連結',
  '個人資料保護',
  '條款修訂',
  '通知',
  '可分割性與不棄權',
  '準據法與管轄法院',
  '聯絡方式',
]
</script>

<template>
  <div class="page">
    <DocLayout>
      <h1 class="page-title"><span class="mi" aria-hidden="true">gavel</span>使用條款</h1>

      <div class="doc">
        <p class="updated">制定日期：2026 年 11 月 21 日，修訂日期：2026 年 12 月 17 日</p>
        <p>
          歡迎使用
          dashboard.tw（以下稱「本站」）。本站由雲際科技工作室經營。本條款說明您使用本站網站、開放資料
          API、嵌入圖表與相關服務（以下合稱「本服務」）時的權利與義務，請在使用前詳細閱讀。
        </p>

        <nav class="toc" aria-label="目錄">
          <ol>
            <li v-for="(t, i) in TOC" :key="t">
              <a :href="`#t${i + 1}`">{{ t }}</a>
            </li>
          </ol>
        </nav>

        <h2 id="t1">第一條　條款的適用與同意</h2>
        <p>
          一、您開始使用本服務，即表示您已閱讀、了解並同意本條款與<RouterLink to="/privacy"
            >隱私權政策</RouterLink
          >。
        </p>
        <p>二、本條款下方的「開放資料 API 使用規範」為本條款的一部分，與本條款具有相同效力。</p>
        <p>三、您不同意本條款的任何內容時，請停止使用本服務。</p>

        <h2 id="t2">第二條　服務內容</h2>
        <p>一、本站整理政府開放資料，以儀表板、地圖與圖表呈現，並提供下載、嵌入與開放資料 API。</p>
        <p>
          二、本服務免費提供。瀏覽網站不需要登入；申請 API 憑證等功能需要以 GitHub、Google 或 Apple
          帳號登入。
        </p>
        <p>三、本站可能依實際情況新增、調整或移除資料集與功能，不另行個別通知。</p>

        <h2 id="t3">第三條　非官方網站聲明</h2>
        <p>一、本站是雲際科技工作室的公益專案，不隸屬於任何政府機關，也沒有與政府機關合作。</p>
        <p>
          二、本站資料整理自各機關公開的資料，可能因來源延遲、更正、中斷或本站處理錯誤而與官方公布的內容不同。
        </p>
        <p>
          三、涉及生命安全、健康、財產或法律權益的決定，例如防災避難、停班停課、醫療與交通安排，請以各機關的官方公告為準。
        </p>

        <h2 id="t4">第四條　帳號</h2>
        <p>一、您應使用自己的 GitHub、Google 或 Apple 帳號登入，並妥善保管該帳號。</p>
        <p>二、以您的帳號或 API 憑證進行的所有操作，由您負責。</p>
        <p>
          三、發現帳號或 API 憑證遭他人使用時，請立即登出相關裝置、重新產生 Client Secret
          或停用憑證，並通知本站。
        </p>
        <p>四、未成年人應在法定代理人同意下使用需要登入的功能。</p>
        <p>五、每人以一個帳號為限，不得以多個帳號規避使用額度。</p>

        <h2 id="t5">第五條　使用者義務與禁止行為</h2>
        <p>使用本服務時，您不得有以下行為：</p>
        <ul>
          <li>以自動化方式大量抓取網站頁面，或以超出額度的頻率呼叫 API。</li>
          <li>嘗試未經授權存取本站系統、資料庫或其他使用者的資料。</li>
          <li>干擾、破壞本站運作，或對本站進行攻擊、掃描弱點。</li>
          <li>將本站資料以誤導的方式呈現，或宣稱本站資料為政府公告、本站為政府網站。</li>
          <li>冒用他人身分登入或申請 API 憑證。</li>
          <li>其他違反中華民國法令或公序良俗的行為。</li>
        </ul>
        <p>發現系統漏洞時，請以 Email 私下通知本站，不要公開揭露或利用。本站會盡快確認與修補。</p>

        <h2 id="t6">第六條　資料與圖表的使用</h2>
        <p>
          一、本站資料來自政府開放資料，依各機關的授權條款提供，多數為<a
            href="https://data.gov.tw/license"
            rel="noopener"
            >政府資料開放授權條款第 1 版</a
          >，可自由利用，包括商業用途。
        </p>
        <p>二、使用時請標示原始提供機關，例如「資料來源：環境部，經 dashboard.tw 整理」。</p>
        <p>
          三、各資料的來源與授權，請見<RouterLink to="/about/sources">資料來源與授權</RouterLink>。
        </p>
        <p>四、少數非政府資料，例如 NASA 提供的衛星影像，依其原始提供者的規定使用。</p>

        <h2 id="t7">第七條　開放資料 API</h2>
        <p>
          一、使用開放資料 API 須建立 API 憑證，以 OAuth 2.0 Client Credentials 換取 Access
          Token，並遵守本條款下方的「開放資料 API 使用規範」，包括使用額度與保管憑證的規定。
        </p>
        <p>
          二、本站網頁使用的資料介面只供瀏覽本站與嵌入圖表使用，不開放其他網站直接呼叫，也只提供最近一年的資料。格式與範圍可能隨時調整，不另行公告。要在您的服務使用資料，請申請
          API 憑證。
        </p>
        <p>
          三、您可以透過 MCP 授權 AI 工具代您查詢資料。AI
          工具取得資料時計入您的額度，其操作由您負責。您可以隨時在「登入裝置」取消授權。
        </p>
        <p>
          四、投稿到應用活化的應用須經本站審核。應用無法使用或違反規定時，本站得將其下架，並以 Email
          通知您原因。
        </p>
        <p>
          五、應用上架後，您的帳號可使用較高的合作額度。名下已無上架中的應用時，例如應用被下架或刪除，額度會自動恢復為一般額度。
        </p>
        <p>六、本站可能調整額度、資料集與欄位，重大變更將於變更前在網站或社群軟體上先行公告。</p>

        <h2 id="t8">第八條　嵌入圖表</h2>
        <p>一、您可以將本站提供的嵌入碼放在您的網站，請勿移除圖表上的資料來源與本站標示。</p>
        <p>二、嵌入的圖表由本站即時提供，本站可能因維護或資料異動而變更或停止提供。</p>

        <h2 id="t9">第九條　智慧財產權</h2>
        <p>
          一、本站原始碼以
          <a href="https://www.gnu.org/licenses/agpl-3.0.html" rel="noopener">AGPL-3.0</a>
          授權公開，您可以依該授權使用、修改與散布。
        </p>
        <p>
          二、本站名稱、Logo 與網域屬本站所有。依 AGPL-3.0 散布修改版本時，請使用不同的名稱與
          Logo，避免他人誤認為本站。
        </p>
        <p>三、政府開放資料的權利屬於原始提供機關，本站不主張任何權利。</p>
        <p>
          四、您投稿到應用活化的名稱、說明、Logo
          與截圖，應是您有權使用的內容。您同意本站在網站與本站的社群頻道（例如
          Discord）展示這些內容。
        </p>

        <h2 id="t10">第十條　免責聲明</h2>
        <p>一、本服務依現狀提供。本站盡力維持資料正確與即時，但不保證資料完全正確、完整或即時。</p>
        <p>二、本站不保證本服務不會中斷、沒有錯誤，或能符合您的特定需求。</p>
        <p>
          三、您依本站資料所做的決定與行為，應自行判斷並承擔風險。請勿將本站作為防災、醫療等緊急決策的唯一依據。
        </p>

        <h2 id="t11">第十一條　責任限制</h2>
        <p>
          在法律允許的範圍內，本站對於您因使用或無法使用本服務所生的任何直接或間接損失，包括資料錯誤、服務中斷、資料遺失或營業損失，不負賠償責任。但因本站故意或重大過失所致者，不在此限。
        </p>

        <h2 id="t12">第十二條　服務變更、中斷與終止</h2>
        <p>一、本站可能因系統維護、資料來源異動或不可抗力，暫停或中斷全部或部分服務。</p>
        <p>
          二、您違反本條款時，本站得不經通知停用您的 API
          憑證或帳號。情節輕微者，本站會先通知您改善。
        </p>
        <p>
          三、您可以隨時在<RouterLink to="/me/settings">帳號設定</RouterLink
          >刪除帳號，終止使用本服務。
        </p>
        <p>四、本站決定停止營運時，會在網站公告，並盡可能提前通知。</p>

        <h2 id="t13">第十三條　第三方服務與連結</h2>
        <p>
          本站使用 GitHub、Google 提供登入，Cloudflare
          提供連線服務，並連結各機關的網站。這些第三方服務依其各自的條款運作，本站不負擔其責任。
        </p>

        <h2 id="t14">第十四條　個人資料保護</h2>
        <p>
          本站依<RouterLink to="/privacy">隱私權政策</RouterLink
          >蒐集、處理與利用您的個人資料。隱私權政策為本條款的一部分。
        </p>

        <h2 id="t15">第十五條　條款修訂</h2>
        <p>
          本站可能修訂本條款，修訂後會公布於本頁並更新日期。重大變更會在網站公告，必要時以 Email
          通知。修訂後您繼續使用本服務，視為同意修訂內容。開放資料 API
          使用規範修訂時，您須重新同意才能建立憑證或重新產生 Client Secret。
        </p>

        <h2 id="t16">第十六條　通知</h2>
        <p>
          本站對您的通知，以網站公告或寄送至您帳號登記的 Email 為之。以 Email
          寄送者，於寄出時視為送達。
        </p>

        <h2 id="t17">第十七條　可分割性與不棄權</h2>
        <p>
          一、本條款任何部分經認定無效時，不影響其他部分的效力。<br />二、本站未行使或延遲行使本條款的權利，不代表放棄該權利。
        </p>

        <h2 id="t18">第十八條　準據法與管轄法院</h2>
        <p>
          本條款的解釋與適用，以中華民國法律為準據法。因本條款所生的爭議，雙方同意以臺灣桃園地方法院為第一審管轄法院。
        </p>

        <h2 id="t19">第十九條　聯絡方式</h2>
        <ul>
          <li>
            Email：<a :href="`mailto:${CONTACT}`">{{ CONTACT }}</a>
          </li>
          <li><RouterLink to="/feedback/want">意見交流</RouterLink>。回報資料錯誤或提出建議。</li>
        </ul>

        <h2 id="api">附件　開放資料 API 使用規範</h2>
        <ApiTerms />
      </div>
    </DocLayout>
  </div>
</template>

<style scoped>
.doc h2 {
  scroll-margin-top: calc(var(--header-h) + 1rem);
}
.toc {
  margin: 1rem 0 0.5rem;
  padding: 0.75rem 1rem;
  border-radius: var(--radius);
  background: var(--surface);
}
.toc ol {
  columns: 2;
  margin: 0;
  padding-left: 1.5rem;
  font-size: 0.925rem;
}
.toc li + li {
  margin-top: 0.2rem;
}
.toc a {
  color: var(--text-secondary);
  text-decoration: none;
}
.toc a:hover {
  color: var(--accent);
}
@media (max-width: 37.5em) {
  .toc ol {
    columns: 1;
  }
}
</style>
