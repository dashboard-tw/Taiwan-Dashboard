// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published
// by the Free Software Foundation, version 3.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program. If not, see <https://www.gnu.org/licenses/>.
//
// SPDX-License-Identifier: AGPL-3.0-only

import { createPinia } from 'pinia'
import { createApp } from 'vue'
import App from './App.vue'
import { i18n } from './i18n'
import { handleAuthPopup } from './lib/authPopup'
import { router } from './router'
import { reloadForNewBuild } from './lib/staleBuild'
import { initTheme } from './theme'
import { watchNewWindowLinks } from './lib/newWindow'
import { startPresence } from './lib/presence'
import { showAdminSkeleton } from './lib/bootSkeleton'
import './style.css'

initTheme()
window.addEventListener('vite:preloadError', (e) => {
  if (reloadForNewBuild()) e.preventDefault()
})
if (!handleAuthPopup()) {
  showAdminSkeleton()
  const app = createApp(App).use(createPinia()).use(router).use(i18n)
  void router.isReady().then(() => {
    app.mount('#app')
    watchNewWindowLinks()
    const path = window.location.pathname
    if (!path.startsWith('/embed/') && !path.startsWith('/oauth/')) startPresence()
  })
}
