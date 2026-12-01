import { afterEach, describe, expect, it } from 'vitest'
import { track } from './track'

const w = window as Window & { dataLayer?: unknown[] }

afterEach(() => {
  delete w.dataLayer
})

describe('track', () => {
  it('pushes the event to the dataLayer', () => {
    w.dataLayer = []
    track('chart_download', { component: 'aqi-by-county', format: 'CSV' })
    expect(w.dataLayer).toEqual([
      { event: 'chart_download', component: 'aqi-by-county', format: 'CSV' },
    ])
  })

  it('does nothing when GTM is not loaded', () => {
    expect(() => track('share')).not.toThrow()
  })
})
