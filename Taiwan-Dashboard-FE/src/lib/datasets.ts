// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { ref } from 'vue'
import { getCatalog, type CatalogDataset } from '../api/catalog'

const datasets = ref<CatalogDataset[]>([])
let loading: Promise<void> | null = null

function load(): Promise<void> {
  if (!loading) {
    loading = getCatalog()
      .then((c) => {
        datasets.value = c.datasets
      })
      .catch(() => {
        loading = null
      })
  }
  return loading
}

export function useDatasets() {
  void load()
  return {
    datasets,
    datasetName(id: string): string {
      if (id === '_list') return '資料集清單'
      return datasets.value.find((d) => d.id === id)?.name ?? id
    },
  }
}
