import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Info, Pencil, Phone, PhoneCall, PhoneOff, Plus, Trash2, X } from 'lucide-react'
import { Badge, Empty, Modal, Select, Table, td, useApi } from '../components/kit'
import { IconButton, Segmented, useSaver } from '../components/pbx'
import { Button, Card, ErrorMessage, Input } from '../components/ui'
import { Avatar, fmtWhen } from '../components/oncall'
import { api } from '../lib/api'
import type { OnCallContact, OnCallTeam } from '../lib/types'

export const blankContact = (): OnCallContact => ({
  id: 0, name: '', description: '', numbers: [{ label: '', number: '' }], ringMode: 'together', email: '', language: 'nl',
  lastTestAt: '', lastTestOk: false, usedIn: [],
})

const LABELS = ['mobile', 'office', 'standby'] as const

/** The note that external numbers have no account, so an admin arranges their changes. */
export function ExternalNote() {
  const { t } = useTranslation()
  return (
    <div className="flex gap-2.5 rounded-xl border border-ext/35 bg-ext/[0.07] px-3.5 py-3 text-sm text-ink-2">
      <Info className="mt-0.5 size-4 flex-none text-ext" aria-hidden />
      <span>{t('onCall.ext.noAccount')}</span>
    </div>
  )
}

/** The badge after the name of an external number. */
export function ExternalBadge() {
  const { t } = useTranslation()
  return (
    <span className="inline-flex items-center gap-1 rounded-full border border-ext/40 bg-ext/10 px-2 py-0.5 text-[11px] font-medium text-ext-ink">
      <Phone className="size-3" aria-hidden />{t('onCall.ext.badge')}
    </span>
  )
}

/** Add or change an external number. */
export function ContactModal({ value, onClose, onSaved }: { value: OnCallContact; onClose: () => void; onSaved: (c: OnCallContact) => void }) {
  const { t, i18n } = useTranslation()
  const [v, setV] = useState<OnCallContact>(value.id ? value : { ...value, language: i18n.language.startsWith('en') ? 'en' : 'nl' })
  const { busy, error, save } = useSaver<OnCallContact>('/oncall/contacts', onSaved)
  const set = <K extends keyof OnCallContact>(k: K, x: OnCallContact[K]) => setV((o) => ({ ...o, [k]: x }))
  const setNum = (i: number, p: Partial<OnCallContact['numbers'][number]>) => set('numbers', v.numbers.map((n, j) => (j === i ? { ...n, ...p } : n)))
  return (
    <Modal title={v.id ? t('onCall.ext.edit') : t('onCall.ext.new')} subtitle={t('onCall.ext.modalHint')} onClose={onClose} wide
      footer={<><Button variant="ghost" onClick={onClose}>{t('common.cancel')}</Button><Button busy={busy} onClick={() => save(v)}>{t('common.save')}</Button></>}>
      <ErrorMessage error={error} />
      <div className="grid gap-4 sm:grid-cols-2">
        <Input name="name" label={t('common.name')} value={v.name} onChange={(e) => set('name', e.target.value)} placeholder={t('onCall.ext.namePlaceholder')} autoFocus />
        <Input name="description" label={t('onCall.ext.description')} value={v.description} onChange={(e) => set('description', e.target.value)} placeholder={t('onCall.ext.descriptionPlaceholder')} />
      </div>
      <div className="flex flex-col gap-2">
        <span className="text-sm font-medium text-ink-2">{t('onCall.ext.numbers')}</span>
        {v.numbers.map((n, i) => (
          <div key={i} className="flex items-end gap-2">
            <div className="w-40">
              <Select label={t('onCall.ext.label')} value={n.label} onChange={(e) => setNum(i, { label: e.target.value })}>
                <option value="">–</option>
                {LABELS.map((l) => <option key={l} value={t(`onCall.ext.labels.${l}`)}>{t(`onCall.ext.labels.${l}`)}</option>)}
                {n.label && !LABELS.some((l) => t(`onCall.ext.labels.${l}`) === n.label) && <option value={n.label}>{n.label}</option>}
              </Select>
            </div>
            <div className="flex-1">
              <Input name={`numbers.${i}`} label={t('onCall.ext.number', { n: i + 1 })} value={n.number} inputMode="tel" className="font-mono" placeholder="0612345678"
                onChange={(e) => setNum(i, { number: e.target.value.replace(/[^0-9+ -]/g, '') })} />
            </div>
            <IconButton label={t('common.remove')} danger disabled={v.numbers.length === 1} onClick={() => set('numbers', v.numbers.filter((_, j) => j !== i))}><X className="size-4" aria-hidden /></IconButton>
          </div>
        ))}
        <div>
          <Button variant="ghost" disabled={v.numbers.length >= 5} onClick={() => set('numbers', [...v.numbers, { label: '', number: '' }])}><Plus className="size-4" aria-hidden /> {t('onCall.ext.addNumber')}</Button>
        </div>
        <p className="text-xs text-subtle">{t('onCall.ext.numbersHint')}</p>
      </div>
      {v.numbers.length > 1 && (
        <div className="flex flex-col gap-1">
          <Segmented label={t('onCall.ext.ringMode')} value={v.ringMode} onChange={(x) => set('ringMode', x)}
            options={[{ key: 'together', label: t('onCall.ext.together') }, { key: 'sequential', label: t('onCall.ext.sequential') }]} />
          <p className="text-xs text-subtle">{t(`onCall.ext.ringModeHint.${v.ringMode}`)}</p>
        </div>
      )}
      <div className="grid gap-4 sm:grid-cols-2">
        <Input name="email" type="email" label={t('onCall.ext.email')} value={v.email} onChange={(e) => set('email', e.target.value)} hint={t('onCall.ext.emailHint')} />
        <Segmented label={t('onCall.ext.language')} value={v.language} onChange={(x) => set('language', x)}
          options={[{ key: 'nl', label: 'Nederlands' }, { key: 'en', label: 'English' }]} />
      </div>
      <ExternalNote />
    </Modal>
  )
}

/** The tab with all external numbers, shared by every on-call team. */
export function ExternalNumbers({ teams }: { teams: OnCallTeam[] }) {
  const { t, i18n } = useTranslation()
  const list = useApi<OnCallContact[]>('/oncall/contacts')
  const [edit, setEdit] = useState<OnCallContact | null>(null)
  const [error, setError] = useState<unknown>(null)
  const [testing, setTesting] = useState(0)
  const teamName = (id: number) => teams.find((x) => x.id === id)?.name ?? `#${id}`
  async function remove(c: OnCallContact) {
    if (!window.confirm(t('common.confirmDelete', { name: c.name }))) return
    setError(null)
    try {
      await api('DELETE', `/oncall/contacts/${c.id}`)
      list.reload()
    } catch (e) {
      setError(e)
    }
  }
  async function test(c: OnCallContact) {
    setError(null)
    setTesting(c.id)
    try {
      await api('POST', `/oncall/contacts/${c.id}/test`)
      list.reload()
      // The result comes in when the call is answered and 1 is pressed.
      window.setTimeout(list.reload, 20000)
      window.setTimeout(list.reload, 45000)
    } catch (e) {
      setError(e)
    } finally {
      window.setTimeout(() => setTesting(0), 3000)
    }
  }
  const rows = list.data ?? []
  return (
    <Card className="flex flex-col gap-4 p-5">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h2 className="font-display text-lg font-semibold">{t('onCall.ext.title')}</h2>
          <p className="text-sm text-muted">{t('onCall.ext.hint')}</p>
        </div>
        <Button variant="ghost" onClick={() => setEdit(blankContact())}><Plus className="size-4" aria-hidden /> {t('onCall.ext.new')}</Button>
      </div>
      <ErrorMessage error={error ?? list.error} />
      <Table head={[t('common.name'), t('onCall.ext.numbers'), t('onCall.ext.ringMode'), t('onCall.ext.email'), t('onCall.ext.usedIn'), t('onCall.ext.lastTest'), '']}
        empty={rows.length === 0 && <Empty icon={<Phone className="size-7" />} title={t('onCall.ext.emptyTitle')} text={t('onCall.ext.emptyText')} />}>
        {rows.map((c) => (
          <tr key={c.id}>
            <td className={td}>
              <span className="flex items-center gap-2.5">
                <Avatar user={{ id: -c.id, name: c.name, mobile: '', extension: '', email: false, external: true }} />
                <span><span className="block text-ink">{c.name}</span>{c.description && <span className="block text-xs text-subtle">{c.description}</span>}</span>
              </span>
            </td>
            <td className={`${td} font-mono text-xs`}>{c.numbers.map((n) => <span key={n.number} className="block">{n.number}{n.label && <span className="ml-1.5 font-sans text-subtle">{n.label}</span>}</span>)}</td>
            <td className={`${td} text-sm text-muted`}>{c.numbers.length > 1 ? t(`onCall.ext.${c.ringMode}`) : '–'}</td>
            <td className={`${td} text-sm text-muted`}>{c.email || '–'}</td>
            <td className={td}>{c.usedIn.length ? c.usedIn.map((id) => <span key={id} className="mr-1 inline-block"><Badge>{teamName(id)}</Badge></span>) : <span className="text-xs text-subtle">{t('onCall.ext.unused')}</span>}</td>
            <td className={td}>
              {!c.lastTestAt ? <Badge>{t('onCall.ext.notTested')}</Badge>
                : c.lastTestOk ? <Badge tone="ok">{t('onCall.ext.testOk', { when: fmtWhen(c.lastTestAt, i18n.language) })}</Badge>
                  : <Badge tone="warn">{t('onCall.ext.testNotConfirmed', { when: fmtWhen(c.lastTestAt, i18n.language) })}</Badge>}
            </td>
            <td className={`${td} whitespace-nowrap text-right`}>
              <IconButton label={t('onCall.ext.test')} onClick={() => test(c)} disabled={testing === c.id}>{testing === c.id ? <PhoneOff className="size-4" aria-hidden /> : <PhoneCall className="size-4" aria-hidden />}</IconButton>
              <IconButton label={t('common.edit')} onClick={() => setEdit(c)}><Pencil className="size-4" aria-hidden /></IconButton>
              <IconButton label={t('common.delete')} danger disabled={c.usedIn.length > 0} onClick={() => remove(c)}><Trash2 className="size-4" aria-hidden /></IconButton>
            </td>
          </tr>
        ))}
      </Table>
      <p className="text-xs text-subtle">{t('onCall.ext.testHint')}</p>
      <ExternalNote />
      {edit && <ContactModal value={edit} onClose={() => setEdit(null)} onSaved={() => { setEdit(null); list.reload() }} />}
    </Card>
  )
}
