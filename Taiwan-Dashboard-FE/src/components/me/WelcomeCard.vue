<!--
臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
SPDX-License-Identifier: AGPL-3.0-only
-->

<script setup lang="ts">
defineProps<{ title: string; steps: string[] }>()
</script>

<template>
  <section class="welcome">
    <div class="welcome-ill" aria-hidden="true"><slot name="art" /></div>
    <h2>{{ title }}</h2>
    <p><slot /></p>
    <ol class="welcome-steps">
      <li v-for="(s, i) in steps" :key="s">
        <span>{{ i + 1 }}</span
        >{{ s }}
      </li>
    </ol>
    <slot name="actions" />
  </section>
</template>

<style scoped>
.welcome {
  display: flex;
  flex-direction: column;
  align-items: center;
  max-width: 34rem;
  margin: 3.5rem auto 3rem;
  text-align: center;
}
.welcome-ill {
  position: relative;
  width: 22rem;
  max-width: 100%;
  height: 12rem;
  margin-bottom: 2rem;
}
.welcome-ill::before {
  position: absolute;
  inset: -2rem -3rem;
  background: radial-gradient(
    closest-side,
    color-mix(in srgb, #5a9cf8 16%, transparent),
    transparent
  );
  content: '';
}
h2 {
  margin: 0 0 0.5rem;
  font-size: 1.6rem;
}
p {
  margin: 0;
  color: var(--text-secondary);
  font-size: 1.05rem;
  line-height: 1.75;
}
p :slotted(span) {
  display: inline-block;
}
.welcome-steps {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
  justify-content: center;
  margin: 1.5rem 0 1.75rem;
  padding: 0;
  list-style: none;
}
.welcome-steps li {
  display: inline-flex;
  gap: 0.45rem;
  align-items: center;
  padding: 0.35rem 0.85rem 0.35rem 0.4rem;
  border: 1px solid var(--border);
  border-radius: 999px;
  font-size: 0.875rem;
}
.welcome-steps li span {
  display: grid;
  place-items: center;
  width: 1.4rem;
  height: 1.4rem;
  border-radius: 50%;
  background: var(--surface-muted);
  color: var(--text-secondary);
  font-size: 0.75rem;
  font-weight: 600;
}
.welcome-steps li:first-child {
  border-color: color-mix(in srgb, #5a9cf8 50%, transparent);
}
.welcome-steps li:first-child span {
  background: #2a6fd0;
  color: #fff;
}
.welcome :slotted(.btn-highlight) {
  display: inline-flex;
  gap: 0.35rem;
  align-items: center;
  padding: 0.65rem 1.75rem;
  border-radius: 10px;
  font-size: 1rem;
}
.welcome :slotted(.welcome-doc) {
  margin-top: 1rem;
  font-size: 0.9rem;
}
@media (max-width: 30em) {
  .welcome {
    margin-top: 2rem;
    margin-bottom: 0.5rem;
  }
  .welcome-ill {
    width: 19rem;
    height: 11rem;
  }
}
</style>
