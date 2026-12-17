// 臺灣儀表板 Taiwan Dashboard - https://dashboard.tw
// Copyright (C) 2026 雲際科技工作室 and dashboard.tw contributors
// SPDX-License-Identifier: AGPL-3.0-only

import { createRouter, createWebHistory } from 'vue-router'
import DashboardView from '../views/DashboardView.vue'
import EmbedView from '../views/EmbedView.vue'
import { EXTRA_DASHBOARDS, TOPICS } from '../lib/topics'
import { isChunkError, reloadForNewBuild } from '../lib/staleBuild'
import { allowAnalytics } from '../lib/track'
import { feedbackOpen } from '../lib/features'

const topic = `:topic(${[...TOPICS.filter((t) => !t.redirect).map((t) => t.slug), ...EXTRA_DASHBOARDS].join('|')})`
const county = ':county(\\d{5})'
const moved = TOPICS.filter((t) => t.redirect).flatMap((t) => [
  { path: `/${t.slug}`, redirect: `/${t.redirect}` },
  { path: `/${t.slug}/map`, redirect: `/${t.redirect}/map` },
  {
    path: `/${t.slug}/${county}`,
    redirect: (r: { params: { county?: string | string[] } }) =>
      `/${t.redirect}/${r.params.county}`,
  },
])
const typhoonId = ':id(\\d{4}-\\d{1,3})'

export const router = createRouter({
  history: createWebHistory(),
  scrollBehavior(to, from, saved) {
    if (saved) return saved
    if (to.hash) return { el: to.hash, top: to.name === 'developers' ? 70 : 0 }
    if (to.params.topic && to.params.topic === from.params.topic) return false
    return { top: 0 }
  },
  routes: [
    ...moved,
    { path: '/', name: 'home', component: DashboardView, props: { slug: 'home' } },
    {
      path: `/typhoon/${typhoonId}`,
      name: 'typhoon-event',
      component: DashboardView,
      props: (r) => ({ slug: 'typhoon-event', typhoonId: r.params.id }),
    },
    {
      path: `/typhoon/${typhoonId}/map`,
      name: 'typhoon-event-map',
      component: DashboardView,
      props: (r) => ({ slug: 'typhoon-event', typhoonId: r.params.id, map: true }),
    },
    {
      path: `/typhoon/${typhoonId}/${county}`,
      name: 'typhoon-event-county',
      component: DashboardView,
      props: (r) => ({ slug: 'typhoon-event', typhoonId: r.params.id, county: r.params.county }),
    },
    {
      path: `/typhoon/${typhoonId}/${county}/map`,
      name: 'typhoon-event-county-map',
      component: DashboardView,
      props: (r) => ({
        slug: 'typhoon-event',
        typhoonId: r.params.id,
        county: r.params.county,
        map: true,
      }),
    },
    {
      path: '/earthquake/report/:id(\\d{4,20})',
      name: 'earthquake-report',
      component: () => import('../views/EarthquakeReportView.vue'),
      props: true,
    },
    {
      path: '/typhoons',
      name: 'typhoons',
      component: () => import('../views/TyphoonListView.vue'),
    },
    {
      path: `/${topic}`,
      name: 'topic',
      component: DashboardView,
      props: (r) => ({ slug: r.params.topic }),
    },
    {
      path: `/${topic}/map`,
      name: 'topic-map',
      component: DashboardView,
      props: (r) => ({ slug: r.params.topic, map: true }),
    },
    {
      path: `/${topic}/${county}`,
      name: 'topic-county',
      component: DashboardView,
      props: (r) => ({ slug: r.params.topic, county: r.params.county }),
    },
    {
      path: `/${topic}/${county}/map`,
      name: 'topic-county-map',
      component: DashboardView,
      props: (r) => ({ slug: r.params.topic, county: r.params.county, map: true }),
    },
    { path: '/compare', redirect: '/compare/63000/64000' },
    { path: '/analysis', redirect: '/analysis/income-by-county/housing-price-by-county' },
    {
      path: '/analysis/:x/:y',
      name: 'analysis',
      component: () => import('../views/AnalysisView.vue'),
      props: true,
    },
    {
      path: '/compare/:a(\\d{5})/:b(\\d{5})',
      name: 'compare',
      component: () => import('../views/CompareView.vue'),
      props: true,
    },
    {
      path: '/nearby',
      name: 'nearby',
      component: () => import('../views/NearbyView.vue'),
    },
    {
      path: '/places',
      name: 'places',
      component: () => import('../views/PlacesView.vue'),
    },
    { path: '/satellites', redirect: '/satellite' },
    {
      path: `/county/:code(\\d{5})`,
      name: 'county',
      component: () => import('../views/CountyView.vue'),
      props: true,
    },
    {
      path: '/components/:slug',
      name: 'component',
      component: () => import('../views/ComponentView.vue'),
      props: true,
    },
    {
      path: '/embed/:slug',
      name: 'embed',
      component: EmbedView,
      props: true,
      meta: { bare: true },
    },
    { path: '/components', redirect: '/' },
    { path: '/login', name: 'login', component: { render: () => null } },
    {
      path: '/me',
      name: 'account',
      component: () => import('../views/me/OverviewView.vue'),
      meta: { auth: true },
      beforeEnter: (to) =>
        'linked' in to.query || 'link_error' in to.query
          ? { path: '/me/settings', query: to.query, replace: true }
          : true,
    },
    {
      path: '/me/settings',
      name: 'settings',
      component: () => import('../views/me/SettingsView.vue'),
      meta: { auth: true },
    },
    {
      path: '/me/partner',
      name: 'partner-zone',
      component: () => import('../views/me/PartnerZoneView.vue'),
      meta: { auth: true },
    },
    {
      path: '/me/partner/badges',
      name: 'partner-badges',
      component: () => import('../views/me/PartnerBadgesView.vue'),
      meta: { auth: true },
    },
    {
      path: '/me/app',
      name: 'app-settings',
      component: () => import('../views/me/AppSettingsView.vue'),
      meta: { auth: true },
    },
    {
      path: '/me/devices',
      name: 'devices',
      component: () => import('../views/me/DevicesView.vue'),
      meta: { auth: true },
    },
    {
      path: '/me/ai-tools',
      name: 'ai-tools',
      component: () => import('../views/me/AiToolsView.vue'),
      meta: { auth: true },
    },
    {
      path: '/me/showcase',
      name: 'my-apps',
      component: () => import('../views/me/MyAppsView.vue'),
      meta: { auth: true },
    },
    {
      path: '/me/api',
      name: 'api-usage',
      component: () => import('../views/me/ApiUsageView.vue'),
      meta: { auth: true },
    },
    {
      path: '/me/api/keys',
      name: 'api-key',
      component: () => import('../views/me/ApiKeysView.vue'),
      meta: { auth: true },
    },
    { path: '/me/api-key', redirect: '/me/api/keys' },
    {
      path: '/oauth/authorize',
      name: 'oauth-authorize',
      component: () => import('../views/OAuthAuthorizeView.vue'),
    },
    {
      path: '/about/:section(site|archive|sources|contact|partners)?',
      name: 'about',
      component: () => import('../views/AboutView.vue'),
      props: true,
      beforeEnter: (to) => {
        const old: Record<string, string> = { '#sources': 'sources', '#archive': 'archive' }
        const section = !to.params.section && old[to.hash]
        return section ? { path: `/about/${section}`, replace: true } : true
      },
      meta: { standalone: true, docs: true },
    },
    {
      path: '/brand',
      name: 'brand',
      component: () => import('../views/BrandView.vue'),
      meta: { standalone: true, docs: true },
    },
    {
      path: '/partners/badge',
      name: 'partner-badge',
      component: () => import('../views/PartnerBadgeView.vue'),
      meta: { standalone: true, docs: true },
    },
    {
      path: '/partners/badge/:code',
      name: 'partner-cert',
      component: () => import('../views/PartnerCertView.vue'),
      props: true,
      meta: { bare: true },
    },
    { path: '/partners', redirect: '/about/partners' },
    {
      path: '/showcase/:category(app|web|innovation)',
      name: 'showcase',
      component: () => import('../views/AppsView.vue'),
      props: true,
    },
    { path: '/showcase', redirect: '/showcase/app' },
    ...(feedbackOpen
      ? [
          { path: '/feedback', redirect: '/feedback/want' },
          {
            path: '/feedback/:kind(want|issue)',
            name: 'feedback',
            component: () => import('../views/FeedbackListView.vue'),
            props: true,
          },
          {
            path: '/feedback/new',
            name: 'feedback-new',
            component: () => import('../views/FeedbackNewView.vue'),
          },
          {
            path: '/feedback/:id(\\d{1,12})',
            name: 'feedback-detail',
            component: () => import('../views/FeedbackDetailView.vue'),
            props: true,
          },
        ]
      : [{ path: '/feedback/:rest(.*)*', redirect: '/' }]),
    { path: '/apps', redirect: '/showcase/app' },
    { path: '/me/apps', redirect: '/me/showcase' },
    {
      path: '/developers/:section?/:item?',
      name: 'developers',
      component: () => import('../views/DevelopersView.vue'),
      meta: { bare: true },
    },
    { path: '/docs/api', redirect: '/developers' },
    // 交通安全併入道路交通
    // 婦幼與家庭拆到人口、教育與托育
    {
      path: '/family/:rest(.*)*',
      redirect: (to) => to.fullPath.replace(/^\/family/, '/population'),
    },
    {
      path: '/sitemap',
      name: 'sitemap',
      component: () => import('../views/SitemapView.vue'),
      meta: { standalone: true, docs: true },
    },
    {
      path: '/privacy',
      name: 'privacy',
      component: () => import('../views/PrivacyView.vue'),
      meta: { standalone: true, docs: true },
    },
    {
      path: '/terms',
      name: 'terms',
      component: () => import('../views/TermsView.vue'),
      meta: { standalone: true, docs: true },
    },
    {
      path: '/data-access',
      name: 'data-access',
      component: () => import('../views/DataAccessView.vue'),
      meta: { bare: true },
    },
    // 警報測試頁：不放在導覽與網站地圖，伺服器回 noindex
    {
      path: '/:pathMatch(.*)*',
      name: 'not-found',
      component: () => import('../views/NotFoundView.vue'),
      meta: { bare: true },
    },
  ],
})

async function openLogin(redirect: string, error: string | undefined, hasCurrentPage: boolean) {
  const { useDialogs } = await import('../stores/dialog')
  useDialogs().openLogin(redirect, error)
  return hasCurrentPage ? false : { path: '/' }
}

const isAdminPath = (p: string) => p === '/admin' || p.startsWith('/admin/')

// 進出後台都重新載入頁面，後台才會套用只允許本站腳本的 CSP
router.beforeEach((to, from) => {
  if (from.matched.length > 0 && isAdminPath(to.path) !== isAdminPath(from.path)) {
    window.location.assign(to.fullPath)
    return false
  }
})

router.beforeEach((to) => {
  allowAnalytics(to.path)
})

router.beforeEach(async (to, from) => {
  const hasCurrentPage = from.matched.length > 0
  if (to.name === 'login') {
    const r = to.query.redirect
    const e = to.query.error
    return openLogin(
      typeof r === 'string' ? r : '/',
      typeof e === 'string' ? e : undefined,
      hasCurrentPage,
    )
  }
  if (isAdminPath(to.path) && !router.hasRoute('admin')) {
    const { useAuth } = await import('../stores/auth')
    const auth = useAuth()
    await auth.load(true)
    if (auth.isAdmin && !router.hasRoute('admin')) {
      const { adminRoute } = await import('./adminRoutes')
      router.addRoute(adminRoute)
      return to.fullPath
    }
  }
  if (!to.meta.admin && !to.meta.auth) return true
  const { useAuth } = await import('../stores/auth')
  const auth = useAuth()
  if (to.meta.admin) {
    await auth.load()
    if (auth.isAdmin) return true
    return {
      name: 'not-found',
      params: { pathMatch: to.path.slice(1).split('/') },
      query: to.query,
      hash: to.hash,
      replace: true,
    }
  }
  if (auth.loaded) {
    if (auth.me) return true
    return openLogin(to.fullPath, undefined, hasCurrentPage)
  }
  void auth.load().then(async () => {
    const cur = router.currentRoute.value
    if (auth.me || !cur.meta.auth) return
    await openLogin(cur.fullPath, undefined, false)
    await router.replace('/')
  })
  return true
})

router.onError((err, to) => {
  if (isChunkError(err)) reloadForNewBuild(to.fullPath)
})
