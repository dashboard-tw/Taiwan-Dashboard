<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<template>
  <!-- 投票用的圈選章，圖形取自維基共享資源 Elected candidate symbol (voting stamp, Taiwan).svg -->
  <svg class="vote-stamp" viewBox="0 0 130 130" aria-hidden="true" focusable="false">
    <path
      d="M -17.328915,71.896553 A 26.915119,27.283819 0 1 1 -71.159153,71.896553 A 26.915119,27.283819 0 1 1 -17.328915,71.896553 z"
      transform="matrix(2.2424996,0,0,2.2121955,164.21723,-94.049231)"
      fill="none"
      stroke="currentColor"
      stroke-width="4.1690526"
    />
    <g fill="currentColor">
      <rect width="10" height="126" x="60" y="2" />
      <rect
        width="10"
        height="63"
        x="-94.852814"
        y="0"
        transform="matrix(-0.7071068,-0.7071068,-0.7071068,0.7071068,0,0)"
      />
    </g>
  </svg>
</template>

<style scoped>
.vote-stamp {
  width: 1.25em;
  height: 1.25em;
  flex-shrink: 0;
}
</style>
