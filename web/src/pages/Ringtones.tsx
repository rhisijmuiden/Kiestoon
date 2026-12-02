import { useEffect, useMemo, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { ArrowDown, AudioLines, Bell, ChevronRight, Hash, Info, PhoneIncoming, RefreshCw, Save, Search, Trash2, Upload, Users } from 'lucide-react'
import { Badge, Empty, Toggle, useApi } from '../components/kit'
import { IconButton, useNumbers } from '../components/pbx'
import { WavePlayer } from '../components/WavePlayer'
import { Alert, Button, Card, ErrorMessage, Input } from '../components/ui'
import { api } from '../lib/api'
import { toTelephoneWav } from '../lib/audio'
import { formatNumber } from '../lib/numbers'
import type { NumberInfo } from '../lib/types'

export type CustomRingtone = { id: number; name: string; file: string; durationMs: number }
export type RingtoneSettings = { internal: number; external: number; numbers: Record<string, number>; custom: CustomRingtone[] }
type RingtoneData = { settings: RingtoneSettings; max: number; maxInUse: number; maxCustom: number; maxCustomSeconds: number; vendors: string[] }

/** FOLLOW is the value of a number that follows the external default (not stored). */
const FOLLOW = -1

/** Numbers in a row on one trunk (0205551200, 0205551201, …) form a block when there are at least this many. */
const MIN_BLOCK = 5

type Row = { kind: 'single'; n: NumberInfo } | { kind: 'block'; key: string; first: NumberInfo; last: NumberInfo; members: NumberInfo[] }

/** Groups trunk numbers into blocks of consecutive numbers and single numbers, keeping the order. */
export function groupNumbers(nums: NumberInfo[]): Row[] {
  const rows: Row[] = []
  let run: NumberInfo[] = []
  const flush = () => {
    if (run.length >= MIN_BLOCK) rows.push({ kind: 'block', key: run[0].number, first: run[0], last: run[run.length - 1], members: run })
    else run.forEach((n) => rows.push({ kind: 'single', n }))
    run = []
  }
  for (const n of nums) {
    const prev = run[run.length - 1]
    const next = prev && prev.trunkId === n.trunkId && prev.number.length === n.number.length && /^\+?\d+$/.test(n.number) &&
      BigInt(n.number.replace('+', '')) === BigInt(prev.number.replace('+', '')) + 1n
    if (!next) flush()
    run.push(n)
  }
  flush()
  return rows
}

/** The ringtone list for one number, or the internal/external default (no "follow"). */
function ToneSelect({ value, onChange, custom, max, follow, label, externalLabel }: {
  value: number; onChange: (v: number) => void; custom: CustomRingtone[]; max: number; follow?: boolean; label: string; externalLabel?: string
}) {
  const { t } = useTranslation()
  const set = value > 0
  const cls = `min-h-9 w-full min-w-[200px] rounded-[9px] border bg-field px-2.5 text-[13.5px] outline-none transition focus:border-accent/60 focus:ring-2 focus:ring-accent/20 ${
    value === FOLLOW ? 'border-dashed border-line text-muted' : set ? 'border-accent/45 bg-accent/[0.07] text-ink' : 'border-line text-ink'}`
  return (
    <select aria-label={label} className={cls} value={value} onChange={(e) => onChange(Number(e.target.value))}>
      {follow && <option value={FOLLOW}>{t('ringtones.follow', { tone: externalLabel })}</option>}
      <option value={0}>{t('ringtones.phoneDefault')}</option>
      <optgroup label={t('ringtones.builtin')}>
        {Array.from({ length: max }, (_, i) => i + 1).map((n) => <option key={n} value={n}>{t('ringtones.tone', { n })}</option>)}
      </optgroup>
      {custom.length > 0 && (
        <optgroup label={t('ringtones.own')}>
          {custom.map((c) => <option key={c.id} value={c.id}>{c.name}</option>)}
        </optgroup>
      )}
    </select>
  )
}

/** Ringtones on desk phones: one for internal calls, one for external calls and one per trunk number. */
export function RingtonesPanel() {
  const { t } = useTranslation()
  const data = useApi<RingtoneData>('/ringtones')
  const nums = useNumbers()
  const [st, setSt] = useState<RingtoneSettings | null>(null)
  const [dirty, setDirty] = useState(false)
  const [busy, setBusy] = useState('')
  const [error, setError] = useState<unknown>(null)
  const [notice, setNotice] = useState('')
  const [query, setQuery] = useState('')
  const [onlySet, setOnlySet] = useState(false)
  const [open, setOpen] = useState<Record<string, boolean>>({})
  useEffect(() => { if (data.data && !dirty) setSt(data.data.settings) }, [data.data, dirty])

  const custom = st?.custom ?? []
  const max = data.data?.max ?? 8
  const toneName = (v: number) => v === 0 ? t('ringtones.phoneDefault') : v <= max ? t('ringtones.tone', { n: v }) : custom.find((c) => c.id === v)?.name ?? '?'
  const rows = useMemo(() => groupNumbers(nums ?? []), [nums])
  const toneOf = (n: string) => st?.numbers[n] ?? FOLLOW

  function change(p: Partial<RingtoneSettings>) {
    if (!st) return
    setSt({ ...st, ...p })
    setDirty(true)
    setNotice('')
  }
  function setNumbers(list: string[], v: number) {
    if (!st) return
    const next = { ...st.numbers }
    for (const n of list) {
      if (v === FOLLOW) delete next[n]
      else next[n] = v
    }
    change({ numbers: next })
  }
  async function run(what: string, fn: () => Promise<void>) {
    setBusy(what)
    setError(null)
    try {
      await fn()
    } catch (e) {
      setError(e)
    } finally {
      setBusy('')
    }
  }
  const save = () => run('save', async () => {
    const r = await api<RingtoneData>('PUT', '/ringtones', st)
    setDirty(false)
    setSt(r.settings)
    data.reload()
    setNotice(t('ringtones.saved'))
  })
  const resync = () => run('resync', async () => {
    const r = await api<{ sent: number; notSent: number; rounds: number }>('POST', '/ringtones/resync', {})
    setNotice(t(r.rounds > 1 ? 'ringtones.resyncRounds' : 'ringtones.resyncSent', { count: r.sent, rounds: r.rounds }) + (r.notSent ? ' ' + t('ringtones.resyncOffline', { count: r.notSent }) : ''))
  })

  if (!st || !data.data) return data.error ? <ErrorMessage error={data.error} /> : null

  const q = query.replace(/[\s-]/g, '')
  const visible = (n: NumberInfo) => (!q || n.number.includes(q) || (n.routeName ?? '').toLowerCase().includes(query.toLowerCase())) && (!onlySet || toneOf(n.number) !== FOLLOW)
  const goesTo = (n: NumberInfo) => n.routeName ? n.routeName : <span className="whitespace-nowrap text-warn-ink">{t('ringtones.noRoute')}</span>
  const ext = toneName(st.external)

  return (
    <div className="grid items-start gap-5 2xl:grid-cols-[minmax(0,1fr)_340px]">
      <div className="flex min-w-0 flex-col gap-5">
        {error ? <ErrorMessage error={error} /> : null}
        {notice && <Alert tone="ok">{notice}</Alert>}
        <div className="flex flex-wrap justify-end gap-2.5">
          <Button variant="ghost" busy={busy === 'resync'} onClick={resync}><RefreshCw className="size-4" aria-hidden /> {t('ringtones.resync')}</Button>
          <Button busy={busy === 'save'} disabled={!dirty} onClick={save}><Save className="size-4" aria-hidden /> {t('common.save')}</Button>
        </div>
        <div className="grid gap-5 md:grid-cols-2">
          <Card>
            <div className="flex items-start gap-3">
              <span className="flex size-9 shrink-0 items-center justify-center rounded-[10px] bg-accent/12 text-accent"><Users className="size-[18px]" aria-hidden /></span>
              <div className="min-w-0">
                <h3 className="font-display text-base font-semibold">{t('ringtones.internal')}</h3>
                <p className="mt-0.5 text-sm text-muted">{t('ringtones.internalHint')}</p>
              </div>
            </div>
            <div className="mt-4 max-w-xs"><ToneSelect label={t('ringtones.internal')} value={st.internal} onChange={(v) => change({ internal: v })} custom={custom} max={max} /></div>
          </Card>
          <Card>
            <div className="flex items-start gap-3">
              <span className="flex size-9 shrink-0 items-center justify-center rounded-[10px] bg-accent-2/14 text-accent-2"><PhoneIncoming className="size-[18px]" aria-hidden /></span>
              <div className="min-w-0">
                <h3 className="font-display text-base font-semibold">{t('ringtones.external')}</h3>
                <p className="mt-0.5 text-sm text-muted">{t('ringtones.externalHint')}</p>
              </div>
            </div>
            <div className="mt-4 max-w-xs"><ToneSelect label={t('ringtones.external')} value={st.external} onChange={(v) => change({ external: v })} custom={custom} max={max} /></div>
          </Card>
        </div>
        <Card className="!p-0">
          <div className="p-5 pb-3">
            <div className="flex items-start gap-3">
              <span className="flex size-9 shrink-0 items-center justify-center rounded-[10px] bg-accent/12 text-accent"><Hash className="size-[18px]" aria-hidden /></span>
              <div className="min-w-0">
                <h3 className="font-display text-base font-semibold">{t('ringtones.perNumber')}</h3>
                <p className="mt-0.5 text-sm text-muted">{t('ringtones.perNumberHint')}</p>
              </div>
            </div>
            {(nums?.length ?? 0) > 0 && (
              <div className="mt-4 flex flex-wrap items-center justify-between gap-3">
                <label className="flex min-h-10 w-full max-w-xs items-center gap-2 rounded-[10px] border border-line bg-field px-3 focus-within:border-accent/60">
                  <Search className="size-4 text-subtle" aria-hidden />
                  <input value={query} onChange={(e) => setQuery(e.target.value)} placeholder={t('ringtones.search')} aria-label={t('ringtones.search')} className="w-full bg-transparent text-sm outline-none placeholder:text-subtle" />
                </label>
                <div className="w-auto"><Toggle label={t('ringtones.onlySet')} checked={onlySet} onChange={setOnlySet} /></div>
              </div>
            )}
          </div>
          {nums && nums.length === 0 && <Empty icon={<Hash className="size-6" />} title={t('ringtones.noNumbers')} text={t('ringtones.noNumbersHint')} />}
          {nums && nums.length > 0 && (
            <div className="overflow-x-auto">
              <table className="w-full border-collapse text-[13.5px]">
                <thead>
                  <tr className="text-left text-[11px] uppercase tracking-[0.08em] text-subtle">
                    <th className="px-5 pb-2.5 font-medium">{t('ringtones.colNumber')}</th>
                    <th className="pb-2.5 pr-4 font-medium">{t('ringtones.colTrunk')}</th>
                    <th className="pb-2.5 pr-4 font-medium">{t('ringtones.colGoesTo')}</th>
                    <th className="pb-2.5 pr-5 font-medium">{t('ringtones.colTone')}</th>
                  </tr>
                </thead>
                <tbody>
                  {rows.map((r) => {
                    if (r.kind === 'single') {
                      if (!visible(r.n)) return null
                      return (
                        <tr key={r.n.number} className="border-t border-tint/[0.06] text-ink-2">
                          <td className="whitespace-nowrap px-5 py-2.5 font-mono text-ink">{formatNumber(r.n.number)}</td>
                          <td className="whitespace-nowrap py-2.5 pr-4">{r.n.trunkName}</td>
                          <td className="py-2.5 pr-4">{goesTo(r.n)}</td>
                          <td className="py-2 pr-5"><ToneSelect label={formatNumber(r.n.number)} value={toneOf(r.n.number)} onChange={(v) => setNumbers([r.n.number], v)} custom={custom} max={max} follow externalLabel={ext} /></td>
                        </tr>
                      )
                    }
                    const members = r.members.filter(visible)
                    if (!members.length) return null
                    const counts = new Map<number, number>()
                    r.members.forEach((m) => counts.set(toneOf(m.number), (counts.get(toneOf(m.number)) ?? 0) + 1))
                    const main = [...counts.entries()].sort((a, b) => b[1] - a[1])[0][0]
                    const exceptions = r.members.filter((m) => toneOf(m.number) !== main)
                    const isOpen = open[r.key] || (!!q && members.length < r.members.length)
                    const routes = new Set(r.members.map((m) => m.routeName ?? ''))
                    return [
                      <tr key={r.key} className="border-t border-tint/[0.06] text-ink-2">
                        <td className="px-5 py-2.5">
                          <button type="button" onClick={() => setOpen({ ...open, [r.key]: !open[r.key] })} aria-expanded={isOpen} className="flex items-center gap-2 text-left">
                            <ChevronRight className={`size-4 text-subtle transition ${isOpen ? 'rotate-90' : ''}`} aria-hidden />
                            <span className="whitespace-nowrap font-mono text-ink">{formatNumber(r.first.number)} – {r.last.number.slice(-4)}</span>
                            <Badge>{t('ringtones.blockCount', { count: r.members.length })}</Badge>
                            {exceptions.length > 0 && <span className="whitespace-nowrap text-xs text-subtle">· {t('ringtones.exceptions', { count: exceptions.length })}</span>}
                          </button>
                        </td>
                        <td className="whitespace-nowrap py-2.5 pr-4">{r.first.trunkName}</td>
                        <td className="py-2.5 pr-4">{routes.size === 1 ? goesTo(r.first) : t('ringtones.severalRoutes')}</td>
                        <td className="py-2 pr-5"><ToneSelect label={t('ringtones.blockLabel', { number: formatNumber(r.first.number) })} value={main} onChange={(v) => setNumbers(r.members.map((m) => m.number), v)} custom={custom} max={max} follow externalLabel={ext} /></td>
                      </tr>,
                      ...(isOpen ? members.map((m) => (
                        <tr key={m.number} className="border-t border-tint/[0.06] bg-tint/[0.02] text-ink-2">
                          <td className="whitespace-nowrap py-2.5 pl-14 pr-5 font-mono text-ink">{formatNumber(m.number)}</td>
                          <td className="whitespace-nowrap py-2.5 pr-4">{m.trunkName}</td>
                          <td className="py-2.5 pr-4">{goesTo(m)}</td>
                          <td className="py-2 pr-5"><ToneSelect label={formatNumber(m.number)} value={toneOf(m.number)} onChange={(v) => setNumbers([m.number], v)} custom={custom} max={max} follow externalLabel={ext} /></td>
                        </tr>
                      )) : []),
                    ]
                  })}
                </tbody>
              </table>
              <div className="h-2" />
            </div>
          )}
        </Card>
      </div>
      <aside className="grid items-start gap-5 md:grid-cols-2 2xl:grid-cols-1">
        <HowItWorks />
        <CustomRingtones data={data.data} custom={custom} onChange={(s) => { setSt(dirty ? { ...st, custom: s.custom } : s); data.reload() }} onError={setError} />
        <Card>
          <h3 className="font-display text-base font-semibold">{t('ringtones.vendors')}</h3>
          <ul className="mt-3 flex flex-col gap-2 text-sm text-ink-2">
            {['Yealink', 'Snom', 'Grandstream', 'Poly', 'Fanvil'].map((v) => (
              <li key={v} className="flex items-center justify-between">{v}{data.data!.vendors.includes(v.toLowerCase()) ? <Badge tone="ok">{t('ringtones.supported')}</Badge> : <Badge>{t('ringtones.later')}</Badge>}</li>
            ))}
          </ul>
        </Card>
        <div className="flex items-start gap-2.5 rounded-xl border border-accent/30 bg-accent/[0.06] p-3.5 text-sm text-ink-2">
          <Info className="mt-0.5 size-4 shrink-0 text-accent" aria-hidden />
          <span>{t('ringtones.pushNote')}</span>
        </div>
      </aside>
    </div>
  )
}

function HowItWorks() {
  const { t } = useTranslation()
  const steps: [typeof PhoneIncoming, string, string][] = [
    [PhoneIncoming, t('ringtones.how1'), t('ringtones.how1Text')],
    [Bell, 'Kiestoon', t('ringtones.how2Text')],
    [AudioLines, t('ringtones.how3'), t('ringtones.how3Text')],
  ]
  return (
    <Card>
      <h3 className="font-display text-base font-semibold">{t('ringtones.how')}</h3>
      <div className="mt-3 flex flex-col items-stretch gap-1.5">
        {steps.map(([Icon, title, text], i) => (
          <div key={i} className="flex flex-col items-stretch gap-1.5">
            {i > 0 && <ArrowDown className="size-4 self-center text-subtle" aria-hidden />}
            <div className="flex items-center gap-3 rounded-xl border border-line bg-tint/[0.02] px-3 py-2.5">
              <span className="flex size-8 shrink-0 items-center justify-center rounded-[9px] bg-accent/12 text-accent"><Icon className="size-4" aria-hidden /></span>
              <div className="min-w-0 text-[13px]">
                <div className="text-[10.5px] uppercase tracking-[0.1em] text-subtle">{title}</div>
                <div className="text-ink-2">{text}</div>
              </div>
            </div>
          </div>
        ))}
      </div>
      <p className="mt-3 text-sm leading-relaxed text-muted">{t('ringtones.howText')}</p>
    </Card>
  )
}

function CustomRingtones({ data, custom, onChange, onError }: { data: RingtoneData; custom: CustomRingtone[]; onChange: (s: RingtoneSettings) => void; onError: (e: unknown) => void }) {
  const { t } = useTranslation()
  const file = useRef<HTMLInputElement>(null)
  const [name, setName] = useState('')
  const [busy, setBusy] = useState(false)
  async function upload(f: File) {
    setBusy(true)
    onError(null)
    try {
      const wav = await toTelephoneWav(f)
      if (wav.seconds > data.maxCustomSeconds) throw new Error(t('ringtones.tooLong', { seconds: data.maxCustomSeconds }))
      const r = await api<RingtoneData>('POST', '/ringtones/custom', { name: name.trim() || f.name.replace(/\.[^.]+$/, ''), audio: wav.base64 })
      setName('')
      onChange(r.settings)
    } catch (e) {
      onError(e)
    } finally {
      setBusy(false)
    }
  }
  async function remove(c: CustomRingtone) {
    if (!window.confirm(t('ringtones.confirmDelete', { name: c.name }))) return
    try {
      onChange((await api<RingtoneData>('DELETE', `/ringtones/custom/${c.id}`, {})).settings)
    } catch (e) {
      onError(e)
    }
  }
  return (
    <Card>
      <div className="flex items-start gap-3">
        <span className="flex size-9 shrink-0 items-center justify-center rounded-[10px] bg-accent-2/14 text-accent-2"><Upload className="size-[18px]" aria-hidden /></span>
        <div className="min-w-0">
          <h3 className="font-display text-base font-semibold">{t('ringtones.own')}</h3>
          <p className="mt-0.5 text-sm text-muted">{t('ringtones.ownHint', { seconds: data.maxCustomSeconds })}</p>
        </div>
      </div>
      {custom.length > 0 && (
        <ul className="mt-4 flex flex-col gap-2">
          {custom.map((c) => (
            <li key={c.id} className="flex items-center gap-2 rounded-xl border border-line px-3 py-2">
              <div className="min-w-0 flex-1">
                <div className="truncate text-sm font-medium text-ink">{c.name}</div>
                <WavePlayer src={`/api/ringtones/custom/${c.id}/audio`} />
              </div>
              <IconButton label={t('common.delete')} danger onClick={() => remove(c)}><Trash2 className="size-4" /></IconButton>
            </li>
          ))}
        </ul>
      )}
      {custom.length < data.maxCustom && (
        <div className="mt-4 flex flex-col gap-2.5">
          <Input label={t('ringtones.ownName')} value={name} maxLength={40} onChange={(e) => setName(e.target.value)} placeholder={t('ringtones.ownNamePlaceholder')} />
          <input ref={file} type="file" accept="audio/*" className="hidden" onChange={(e) => { const f = e.target.files?.[0]; e.target.value = ''; if (f) upload(f) }} />
          <Button variant="secondary" busy={busy} onClick={() => file.current?.click()}><Upload className="size-4" aria-hidden /> {t('ringtones.ownUpload')}</Button>
        </div>
      )}
    </Card>
  )
}
