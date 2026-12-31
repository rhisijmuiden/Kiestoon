import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { BellRing } from 'lucide-react'
import { SectionTitle, Toggle, useApi } from '../components/kit'
import { Alert, Button, Card, ErrorMessage, Input } from '../components/ui'
import { api } from '../lib/api'
import type { TrunkWatchSettings } from '../lib/types'

/** Alerts by mail when a trunk is down, and the automatic recovery of a stuck connection. */
export function TrunkWatch() {
  const { t } = useTranslation()
  const d = useApi<TrunkWatchSettings>('/pbx/trunks/watch')
  const [s, setS] = useState<TrunkWatchSettings | null>(null)
  const [minutes, setMinutes] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<unknown>(null)
  const [saved, setSaved] = useState(false)
  function show(v: TrunkWatchSettings) {
    setS(v)
    setMinutes(String(v.minutes))
  }
  useEffect(() => { if (d.data) show(d.data) }, [d.data])
  if (!s) return d.error ? <Card><ErrorMessage error={d.error} /></Card> : null

  const set = (p: Partial<TrunkWatchSettings>) => { setSaved(false); setS({ ...s, ...p }) }
  async function save() {
    if (!s) return
    setBusy(true)
    setError(null)
    setSaved(false)
    try {
      show(await api<TrunkWatchSettings>('PUT', '/pbx/trunks/watch', { alert: s.alert, email: s.email, minutes: Math.trunc(Number(minutes)) || 0, recover: s.recover }))
      setSaved(true)
    } catch (e) {
      setError(e)
    } finally {
      setBusy(false)
    }
  }
  return (
    <Card className="flex flex-col gap-4">
      <SectionTitle><span className="inline-flex items-center gap-2"><BellRing className="size-5 text-accent" aria-hidden />{t('trunks.watch.title')}</span></SectionTitle>
      <ErrorMessage error={error} />
      {saved && <Alert tone="ok">{t('common.saved')}</Alert>}
      <Toggle name="alert" label={t('trunks.watch.alert')} hint={t('trunks.watch.alertHint')} checked={s.alert} onChange={(v) => set({ alert: v })} />
      {s.alert && (
        <div className="grid gap-4 sm:grid-cols-2">
          <Input name="email" label={t('trunks.watch.email')} type="email" value={s.email} onChange={(e) => set({ email: e.target.value })} hint={t('trunks.watch.emailHint')} />
          <Input name="minutes" label={t('trunks.watch.minutes')} type="number" min={1} max={1440} value={minutes} onChange={(e) => { setSaved(false); setMinutes(e.target.value) }} hint={t('trunks.watch.minutesHint')} />
        </div>
      )}
      {d.data?.alert && s.alert && !s.recipient && <Alert tone="warn">{t('trunks.watch.noRecipient')}</Alert>}
      <Toggle name="recover" label={t('trunks.watch.recover')} hint={t('trunks.watch.recoverHint')} checked={s.recover} onChange={(v) => set({ recover: v })} />
      <div className="flex justify-end"><Button busy={busy} onClick={save}>{t('common.save')}</Button></div>
    </Card>
  )
}
