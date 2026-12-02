import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { LogIn } from 'lucide-react'
import { api } from '../lib/api'
import type { Phone } from '../lib/types'

type PhoneWebLink = { port: number; path: string; applied: boolean }

/** The gateway's address for a link: this portal's host name and scheme, on the gateway's own port. */
function gatewayUrl(l: PhoneWebLink) {
  const host = window.location.hostname.includes(':') ? `[${window.location.hostname}]` : window.location.hostname
  return `${window.location.protocol}//${host}:${l.port}${l.path}`
}

/**
 * Opens a phone's own web interface in a new tab, already signed in with its admin password.
 * Kiestoon serves the phone through its gateway, so it also works when this browser cannot reach the
 * phone. Every opening is written to the audit log.
 */
export function usePhoneWeb() {
  const { t } = useTranslation()
  const [busy, setBusy] = useState<number | null>(null)
  const [error, setError] = useState<unknown>(null)
  async function open(p: Phone) {
    setError(null)
    setBusy(p.id)
    // Open the tab during the click, or the browser blocks it as a pop-up.
    const w = window.open('', '_blank')
    if (w) {
      w.document.title = t('phoneWeb.opening')
      w.document.body.style.cssText = 'font:15px system-ui,sans-serif;padding:24px;color:#5b6478'
      w.document.body.textContent = t('phoneWeb.opening')
    }
    try {
      const l = await api<PhoneWebLink>('POST', `/phones/${p.id}/web-session`, {})
      const url = gatewayUrl(l)
      if (w) {
        w.opener = null
        w.location.href = url
      } else {
        window.location.href = url
      }
    } catch (e) {
      w?.close()
      setError(e)
    } finally {
      setBusy(null)
    }
  }
  return { open, busy, error, clearError: () => setError(null) }
}

export function PhoneWebButton({ phone, busy, onOpen }: { phone: Phone; busy: boolean; onOpen: (p: Phone) => void }) {
  const { t } = useTranslation()
  const off = !phone.lastIp
  const title = off ? t('phoneWeb.neverSeen') : t('phoneWeb.open', { ip: phone.lastIp })
  return (
    <button type="button" disabled={off || busy} onClick={() => onOpen(phone)} aria-label={title} title={title}
      className="inline-flex size-10 items-center justify-center rounded-lg text-muted hover:bg-tint/5 hover:text-accent disabled:cursor-not-allowed disabled:opacity-40 disabled:hover:bg-transparent disabled:hover:text-muted">
      <LogIn className={`size-4 ${busy ? 'animate-pulse' : ''}`} aria-hidden />
    </button>
  )
}
