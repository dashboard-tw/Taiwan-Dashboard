import { ApiError } from '../api/client'
import { useDialogs } from '../stores/dialog'

export function askReauth(e: unknown, redirect: string): boolean {
  if (!(e instanceof ApiError) || e.code !== 'reauth_required') return false
  useDialogs().openLogin(redirect, '請重新登入，登入後再操作一次。')
  return true
}
