// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { defineStore } from 'pinia'
import { computed, ref, watch } from 'vue'
import { getPreferences, savePreferences, type Preferences } from '../api/me'
import { useAuth } from './auth'

export const usePreferences = defineStore('preferences', () => {
  const auth = useAuth()
  const prefs = ref<Preferences | null>(null)
  const loaded = ref(false)
  const appLinked = ref(false)
  const stores = ref({ appStore: '', playStore: '' })
  let loading: Promise<void> | null = null

  const county = computed(() => prefs.value?.county_code ?? null)
  const hidden = computed(() => new Set(prefs.value?.hidden_topics ?? []))

  function load(force = false): Promise<void> {
    if (!auth.me) {
      prefs.value = null
      loaded.value = true
      return Promise.resolve()
    }
    if (loaded.value && !force) return Promise.resolve()
    loading ??= getPreferences()
      .then((s) => {
        prefs.value = s.prefs
        appLinked.value = s.appLinked
        stores.value = { appStore: s.appStore, playStore: s.playStore }
      })
      .catch(() => {
        prefs.value = null
      })
      .finally(() => {
        loaded.value = true
        loading = null
      })
    return loading
  }

  async function save(next: Pick<Preferences, 'county_code' | 'hidden_topics'>) {
    prefs.value = await savePreferences(next, prefs.value?.updated_at ?? null)
  }

  watch(
    () => auth.me?.id,
    () => {
      loaded.value = false
      prefs.value = null
    },
  )

  return { prefs, loaded, appLinked, stores, county, hidden, load, save }
})
