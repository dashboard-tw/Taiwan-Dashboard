// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import type { RouteRecordRaw } from 'vue-router'

export const adminRoute: RouteRecordRaw = {
  path: '/admin',
  component: () => import('../views/admin/AdminLayout.vue'),
  meta: { admin: true },
  children: [
    { path: '', name: 'admin', component: () => import('../views/admin/AdminHomeView.vue') },
    {
      path: 'pipeline',
      name: 'admin-pipeline',
      component: () => import('../views/admin/AdminPipelineView.vue'),
    },
    {
      path: 'components',
      name: 'admin-components',
      component: () => import('../views/admin/AdminComponentsView.vue'),
    },
    {
      path: 'components/new',
      name: 'admin-component-new',
      component: () => import('../views/admin/AdminComponentEditView.vue'),
    },
    {
      path: 'components/:slug',
      name: 'admin-component',
      component: () => import('../views/admin/AdminComponentEditView.vue'),
      props: true,
    },
    {
      path: 'partners',
      name: 'admin-partners',
      component: () => import('../views/admin/AdminPartnersView.vue'),
    },
    {
      path: 'users',
      name: 'admin-users',
      component: () => import('../views/admin/AdminUsersView.vue'),
    },
    {
      path: 'apps',
      name: 'admin-apps',
      component: () => import('../views/admin/AdminAppsView.vue'),
    },
    {
      path: 'feedback',
      name: 'admin-feedback',
      component: () => import('../views/admin/AdminFeedbackView.vue'),
    },
    {
      path: 'api-usage',
      name: 'admin-api-usage',
      component: () => import('../views/admin/AdminApiUsageView.vue'),
    },
    {
      path: 'api-survey',
      name: 'admin-api-survey',
      component: () => import('../views/admin/AdminSurveyView.vue'),
    },
    {
      path: 'channels',
      name: 'admin-channels',
      component: () => import('../views/admin/AdminChannelsView.vue'),
    },
    {
      path: 'push',
      name: 'admin-push',
      component: () => import('../views/admin/AdminPushView.vue'),
    },
    {
      path: 'diagnostics',
      name: 'admin-diagnostics',
      component: () => import('../views/admin/AdminDiagnosticsView.vue'),
    },
    {
      path: 'mail',
      name: 'admin-mail',
      component: () => import('../views/admin/AdminMailView.vue'),
    },
    {
      path: 'mail/templates',
      name: 'admin-mail-templates',
      component: () => import('../views/admin/AdminMailTemplatesView.vue'),
    },
    {
      path: 'mail/suppressions',
      name: 'admin-mail-suppressions',
      component: () => import('../views/admin/AdminMailSuppressionsView.vue'),
    },
    {
      path: 'reservoirs',
      name: 'admin-reservoirs',
      component: () => import('../views/admin/AdminReservoirsView.vue'),
    },
    {
      path: 'power-units',
      name: 'admin-power-units',
      component: () => import('../views/admin/AdminPowerUnitsView.vue'),
    },
  ],
}
