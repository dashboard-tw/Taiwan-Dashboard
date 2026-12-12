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

const COLLAPSED_KEY = 'dashboardtw:sidebar-collapsed'

function collapsed() {
  try {
    return localStorage.getItem(COLLAPSED_KEY) === '1'
  } catch {
    return false
  }
}

export function showAdminSkeleton() {
  const path = window.location.pathname
  if (path !== '/admin' && !path.startsWith('/admin/')) return
  const root = document.getElementById('app')
  if (!root || root.childElementCount) return
  const line = (w: number) => `<i class="sk" style="width:${w}%"></i>`
  const side = Array.from({ length: 12 }, (_, i) => line([70, 55, 80, 60][i % 4]!)).join('')
  const stats = Array.from({ length: 4 }, () => '<div class="sk-card sk-stat"></div>').join('')
  root.innerHTML = `<div class="boot-skel${collapsed() ? ' narrow' : ''}" role="status" aria-label="載入中">
<div class="sk-head"><i class="sk sk-logo"></i></div>
<div class="sk-body"><div class="sk-side">${side}</div>
<div class="sk-main"><i class="sk sk-title"></i><div class="sk-stats">${stats}</div>
<div class="sk-panels"><div class="sk-card sk-big"></div><div class="sk-card sk-big"></div></div></div></div></div>`
}
