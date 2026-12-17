/*
 * 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
 * Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
 * SPDX-License-Identifier: AGPL-3.0-only
 */

export interface NavItem {
  to: string
  icon: string
  label: string
  exact?: boolean
  badges?: boolean
}

export interface NavGroup {
  label: string
  admin?: boolean
  items: NavItem[]
}

export const PERSONAL_NAV: NavGroup[] = [
  {
    label: '帳號',
    items: [
      { to: '/me', icon: 'space_dashboard', label: '總覽', exact: true },
      { to: '/me/settings', icon: 'manage_accounts', label: '帳號設定' },
      { to: '/me/devices', icon: 'devices', label: '登入裝置' },
      { to: '/me/app', icon: 'smartphone', label: 'App 設定' },
      { to: '/me/ai-tools', icon: 'smart_toy', label: 'AI 工具' },
    ],
  },
  {
    label: '開發者',
    items: [
      { to: '/me/api', icon: 'bar_chart', label: 'API 用量', exact: true },
      { to: '/me/api/keys', icon: 'key', label: 'API 憑證' },
      { to: '/me/showcase', icon: 'apps', label: '我的應用' },
    ],
  },
  {
    label: '合作',
    items: [
      { to: '/me/partner', icon: 'handshake', label: '合作夥伴專區', exact: true },
      { to: '/me/partner/badges', icon: 'verified', label: '我的徽章', badges: true },
    ],
  },
  {
    label: '後台',
    admin: true,
    items: [
      { to: '/admin', icon: 'admin_panel_settings', label: '後台總覽', exact: true },
      { to: '/admin/pipeline', icon: 'monitor_heart', label: '資料管線' },
      { to: '/admin/components', icon: 'widgets', label: '元件' },
      { to: '/admin/reservoirs', icon: 'water_drop', label: '水庫主檔' },
      { to: '/admin/power-units', icon: 'bolt', label: '發電機組' },
      { to: '/admin/users', icon: 'group', label: '用戶' },
      { to: '/admin/apps', icon: 'apps', label: '應用審核' },
      { to: '/admin/partners', icon: 'handshake', label: '合作夥伴' },
      { to: '/admin/feedback', icon: 'forum', label: '意見交流' },
      { to: '/admin/api-usage', icon: 'query_stats', label: 'API 用量' },
      { to: '/admin/api-survey', icon: 'poll', label: 'API 使用調查' },
      { to: '/admin/mail', icon: 'mail', label: '信件系統' },
      { to: '/admin/channels', icon: 'campaign', label: '通知頻道' },
      { to: '/admin/push', icon: 'notifications', label: 'App 推播' },
      { to: '/admin/diagnostics', icon: 'bug_report', label: 'App 診斷' },
    ],
  },
]

export function isPersonalPath(path: string) {
  return (
    path === '/me' || path.startsWith('/me/') || path === '/admin' || path.startsWith('/admin/')
  )
}

export function navActive(item: NavItem, path: string) {
  return item.exact ? path === item.to : path === item.to || path.startsWith(`${item.to}/`)
}
