// 送到 GTM 的 dataLayer，GTM 再轉給 GA。不要放名稱、Email 等個人資料
export type TrackEvent =
  | 'login'
  | 'share'
  | 'chart_download'
  | 'embed_copy'
  | 'county_select'
  | 'api_credential_create'
  | 'showcase_submit'
  | 'intro_video_play'

export function track(event: TrackEvent, params: Record<string, string> = {}) {
  if (typeof window === 'undefined') return
  const w = window as Window & { dataLayer?: unknown[] }
  w.dataLayer?.push({ event, ...params })
}
