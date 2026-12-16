<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
import { ref, watch } from 'vue'
import { useDialogs } from '../../stores/dialog'
import DialogContainer from './DialogContainer.vue'
import IntroVideo from '../IntroVideo.vue'

const dialogs = useDialogs()
const hide = ref(false)
const instant = ref(false)
watch(
  () => dialogs.intro,
  (open) => {
    if (open) instant.value = performance.now() < 5000
  },
  { immediate: true },
)

function close() {
  if (hide.value) dialogs.dismissIntro()
  dialogs.intro = false
}
</script>

<template>
  <DialogContainer
    :open="dialogs.intro"
    :instant="instant"
    label="臺灣儀表板使用說明"
    @close="close"
  >
    <div class="intro">
      <h2>臺灣儀表板使用說明</h2>
      <IntroVideo place="intro" />
      <p>
        歡迎使用臺灣儀表板。這裡整理了全臺的天氣、空氣、水情、電力、交通等政府開放資料，可以看現在的狀況，也能看以前的紀錄，方便比較和研究。
      </p>
      <p>
        網站上的資料都來自各機關公開的政府開放資料，經本站整理後呈現，每張圖表下方都有標示資料來源。本站為雲際科技工作室做的公益網站，不隸屬於任何政府機關。
      </p>
      <p>想申請開發 API，請點右上角的「登入」，使用 GitHub、Google 或 Apple 帳號登入。</p>
      <p class="tip">
        想看地圖資料，請點上方的「地圖模式」，再勾選想看的項目。手機請打開選單，點最上面的「地圖模式」。
      </p>
      <footer>
        <label class="check">
          <input v-model="hide" type="checkbox" />
          下次不再顯示此視窗
        </label>
        <button type="button" class="btn-highlight" @click="close">確定了解</button>
      </footer>
    </div>
  </DialogContainer>
</template>

<style scoped>
.intro {
  display: flex;
  flex-direction: column;
  gap: 1rem;
  width: min(21.25rem, calc(100vw - 4rem));
  padding: 4px 2px 0;
  font-size: 0.875rem;
  line-height: 1.6;
}
h2 {
  margin-bottom: 0.25rem;
  font-size: 1.15rem;
  font-weight: 700;
}
p {
  margin: 0;
}
.tip {
  color: var(--danger-text);
}
footer {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
  margin-top: 0.5rem;
}
.check {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  font-size: 1rem;
  cursor: pointer;
}
.check input {
  width: 16px;
  height: 16px;
}
.btn-highlight {
  align-self: flex-end;
}
</style>
