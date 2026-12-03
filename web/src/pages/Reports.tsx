import { useEffect, useMemo, useRef, useState, type DragEvent, type ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import {
  ArrowLeftRight, CalendarClock, ChartColumn, Check, ChevronDown, Copy, ExternalLink, FileChartColumn, FileDown, Gauge, GripVertical, Grid3x3,
  Hash, ImageUp, LayoutGrid, ListOrdered, Loader2, Mail, PhoneMissed, Plus, Sheet, Siren, Trash2, User, X, type LucideIcon,
} from 'lucide-react'
import { Modal, Select, Toggle, Textarea, useApi } from '../components/kit'
import { Alert, Button, Card, ErrorMessage, Input, PageHeader } from '../components/ui'
import { IconButton, Segmented, splitList } from '../components/pbx'
import { ApiError, api } from '../lib/api'
import type { Report, ReportList, ReportOption, ReportOptions, ReportPeriod, ReportRange, ReportSection } from '../lib/types'

const allSections: ReportSection[] = ['summary', 'perDay', 'heatmap', 'direction', 'numbers', 'employees', 'queues', 'missed', 'quality', 'oncall']
const ranges: ReportRange[] = ['today', 'yesterday', 'thisWeek', 'lastWeek', 'thisMonth', 'lastMonth', 'custom']
const icons: Record<ReportSection, LucideIcon> = {
  summary: LayoutGrid, perDay: ChartColumn, heatmap: Grid3x3, direction: ArrowLeftRight, numbers: Hash, employees: User,
  queues: ListOrdered, missed: PhoneMissed, quality: Gauge, oncall: Siren,
}

function blank(lang: string): Report {
  return {
    id: 0, name: '', range: 'lastMonth', from: '', to: '', compare: true, sections: ['summary', 'perDay', 'heatmap', 'numbers', 'employees', 'missed'],
    numbers: [], queues: [], extensions: [], language: lang.startsWith('nl') ? 'nl' : 'en',
    enabled: false, period: 'monthly', time: '08:00', weekday: 1, workdays: true, recipients: [], subject: '',
    attachPdf: true, attachCsv: false, skipEmpty: false, lastSent: '',
  }
}

/** Renders a report on the server and returns the file. */
async function render(r: Report, format: 'pdf' | 'csv', download: boolean): Promise<Blob> {
  const res = await fetch(`/api/reports/render?format=${format}${download ? '&download=1' : ''}`, {
    method: 'POST', credentials: 'same-origin', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ ...r, name: r.name || 'Report' }),
  }).catch(() => { throw new ApiError(0, 'network') })
  if (!res.ok) {
    const d = (await res.json().catch(() => ({}))) as { error?: string; field?: string; message?: string }
    throw new ApiError(res.status, d.error ?? 'internal', d.field, d.message)
  }
  return res.blob()
}

function fileName(r: Report, ext: string) {
  const slug = (r.name || 'report').toLowerCase().normalize('NFKD').replace(/[^a-z0-9]+/g, '-').replace(/^-|-$/g, '').slice(0, 40) || 'report'
  return `kiestoon-${slug}.${ext}`
}

function save(blob: Blob, name: string) {
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = name
  document.body.appendChild(a)
  a.click()
  a.remove()
  setTimeout(() => URL.revokeObjectURL(url), 10000)
}

/** The reports module: put a report together, download it as a PDF or mail it on a schedule. */
export function Reports() {
  const { t, i18n } = useTranslation()
  const list = useApi<ReportList>('/reports')
  const opts = useApi<ReportOptions>('/reports/options')
  const [draft, setDraft] = useState<Report>(() => blank(i18n.language))
  const [error, setError] = useState<unknown>(null)
  const [notice, setNotice] = useState('')
  const [busy, setBusy] = useState<'' | 'save' | 'pdf' | 'csv'>('')
  const [schedule, setSchedule] = useState(false)
  const loaded = useRef(false)
  const reports = list.data?.reports ?? []

  // Open the first saved report once the list arrives.
  useEffect(() => {
    if (!loaded.current && list.data) {
      loaded.current = true
      if (list.data.reports.length > 0) setDraft(list.data.reports[0])
    }
  }, [list.data])

  const set = (p: Partial<Report>) => { setNotice(''); setDraft((d) => ({ ...d, ...p })) }

  async function store(r: Report) {
    setBusy('save')
    setError(null)
    setNotice('')
    try {
      const saved = await api<Report>(r.id ? 'PUT' : 'POST', r.id ? `/reports/${r.id}` : '/reports', r)
      setDraft(saved)
      setNotice(t('reports.saved_ok'))
      list.reload()
      return true
    } catch (e) {
      setError(e)
      return false
    } finally {
      setBusy('')
    }
  }

  async function download(format: 'pdf' | 'csv') {
    setBusy(format)
    setError(null)
    try {
      save(await render(draft, format, true), fileName(draft, format))
    } catch (e) {
      setError(e)
    } finally {
      setBusy('')
    }
  }

  async function remove() {
    if (!draft.id || !window.confirm(t('common.confirmDelete', { name: draft.name }))) return
    try {
      await api('DELETE', `/reports/${draft.id}`, {})
      setDraft(blank(i18n.language))
      setNotice(t('reports.deleted'))
      list.reload()
    } catch (e) {
      setError(e)
    }
  }

  return (
    <>
      <PageHeader title={t('reports.title')} subtitle={t('reports.subtitle')}>
        <Button variant="ghost" onClick={() => setSchedule(true)}><CalendarClock className="size-4" aria-hidden />{t('reports.schedule')}</Button>
        <Button variant="ghost" busy={busy === 'save'} onClick={() => store(draft)}><Check className="size-4" aria-hidden />{t('reports.save')}</Button>
        <Button variant="ghost" busy={busy === 'csv'} onClick={() => download('csv')}><Sheet className="size-4" aria-hidden />{t('reports.csv')}</Button>
        <Button busy={busy === 'pdf'} onClick={() => download('pdf')}><FileDown className="size-4" aria-hidden />{t('reports.download')}</Button>
      </PageHeader>
      <ErrorMessage error={error || list.error} />
      {notice && <Alert tone="ok">{notice}</Alert>}

      <div className="grid items-start gap-4 lg:grid-cols-[240px_minmax(0,1fr)] 2xl:grid-cols-[250px_minmax(0,1fr)_340px]">
        <SavedList reports={reports} current={draft.id} onPick={(r) => { setError(null); setNotice(''); setDraft(r) }}
          onNew={() => { setError(null); setNotice(''); setDraft(blank(i18n.language)) }} />

        <div className="flex min-w-0 flex-col gap-4">
          <Card className="flex flex-col gap-4 p-5">
            <div className="grid gap-4 md:grid-cols-2">
              <Input label={t('reports.name')} name="name" value={draft.name} placeholder={t('reports.namePlaceholder')} maxLength={80} onChange={(e) => set({ name: e.target.value })} />
              <Segmented<'en' | 'nl'> label={t('reports.language')} value={draft.language} onChange={(v) => set({ language: v })}
                options={[{ key: 'nl', label: 'Nederlands' }, { key: 'en', label: 'English' }]} />
            </div>
            <div className="flex flex-col gap-2">
              <span className="text-sm font-medium text-ink-2">{t('reports.period')}</span>
              <div className="flex flex-wrap gap-1.5" role="radiogroup" aria-label={t('reports.period')}>
                {ranges.map((r) => (
                  <button key={r} type="button" role="radio" aria-checked={draft.range === r} onClick={() => set({ range: r })}
                    className={`min-h-9 rounded-full border px-3.5 text-sm transition ${draft.range === r ? 'border-accent/50 bg-accent/12 text-ink' : 'border-line text-ink-2 hover:bg-tint/5'}`}>
                    {t(`reports.ranges.${r}`)}
                  </button>
                ))}
              </div>
            </div>
            {draft.range === 'custom' && (
              <div className="grid gap-4 sm:grid-cols-2">
                <Input type="date" label={t('reports.from')} name="from" value={draft.from} onChange={(e) => set({ from: e.target.value })} />
                <Input type="date" label={t('reports.to')} name="to" value={draft.to} onChange={(e) => set({ to: e.target.value })} />
              </div>
            )}
            <Toggle label={t('reports.compare')} checked={draft.compare} onChange={(v) => set({ compare: v })} />
            <div className="flex flex-col gap-2">
              <span className="text-sm font-medium text-ink-2">{t('reports.which')}</span>
              <div className="flex flex-wrap gap-2">
                <MultiPick icon={Hash} all={t('reports.allNumbers')} some={(l) => t('reports.numbersN', { list: l })} options={opts.data?.numbers ?? []}
                  value={draft.numbers} onChange={(v) => set({ numbers: v })} />
                <MultiPick icon={ListOrdered} all={t('reports.allQueues')} some={(l) => t('reports.queuesN', { list: l })} options={opts.data?.queues ?? []}
                  value={draft.queues.map(String)} onChange={(v) => set({ queues: v.map(Number) })} showLabel />
                <MultiPick icon={User} all={t('reports.allEmployees')} some={(l) => t('reports.employeesN', { list: l })} options={opts.data?.extensions ?? []}
                  value={draft.extensions} onChange={(v) => set({ extensions: v })} />
              </div>
            </div>
          </Card>

          <Card className="p-5">
            <h2 className="font-display text-lg font-semibold">{t('reports.sections')}</h2>
            <p className="mb-3 mt-0.5 text-sm text-muted">{t('reports.sectionsHint')}</p>
            <SectionList value={draft.sections} onChange={(v) => set({ sections: v })} />
          </Card>
          {draft.id > 0 && (
            <div className="flex flex-wrap gap-2">
              <Button variant="ghost" onClick={() => { setDraft({ ...draft, id: 0, name: `${draft.name} (2)`, enabled: false, lastSent: '' }); setNotice('') }}>
                <Copy className="size-4" aria-hidden />{t('reports.duplicate')}
              </Button>
              <Button variant="danger" onClick={remove}><Trash2 className="size-4" aria-hidden />{t('reports.delete')}</Button>
            </div>
          )}
        </div>

        <div className="flex flex-col gap-4 lg:col-span-2 2xl:col-span-1">
          <Preview report={draft} />
          <Branding data={list.data} onSaved={() => list.reload()} />
        </div>
      </div>

      {schedule && (
        <ScheduleDialog report={draft} onClose={() => setSchedule(false)}
          onSave={async (r) => { setDraft(r); if (await store(r)) setSchedule(false) }} busy={busy === 'save'} error={error} />
      )}
    </>
  )
}

function SavedList({ reports, current, onPick, onNew }: { reports: Report[]; current: number; onPick: (r: Report) => void; onNew: () => void }) {
  const { t } = useTranslation()
  const when = useWhen()
  return (
    <Card className="flex flex-col gap-2 p-4">
      <span className="px-1 text-[11px] font-medium uppercase tracking-[0.1em] text-subtle">{t('reports.saved')}</span>
      {reports.length === 0 && <p className="px-1 py-2 text-sm text-muted">{t('reports.none')}</p>}
      {reports.map((r) => (
        <button key={r.id} type="button" onClick={() => onPick(r)} aria-current={r.id === current}
          className={`flex items-start gap-2.5 rounded-xl border p-2.5 text-left transition ${r.id === current ? 'border-accent/45 bg-accent/8' : 'border-line hover:bg-tint/5'}`}>
          <span className={`grid size-7 flex-none place-items-center rounded-lg ${r.enabled ? 'bg-accent/12 text-accent' : 'bg-tint/5 text-subtle'}`}>
            <FileChartColumn className="size-4" aria-hidden />
          </span>
          <span className="min-w-0">
            <span className="block truncate text-sm font-medium text-ink">{r.name}</span>
            <span className="mt-0.5 flex items-center gap-1 text-xs text-subtle">
              {r.enabled && <CalendarClock className="size-3 flex-none" aria-hidden />}
              <span className="truncate">{r.enabled ? t('reports.scheduled', { when: when(r), count: r.recipients.length }) : t('reports.notScheduled')}</span>
            </span>
          </span>
        </button>
      ))}
      <button type="button" onClick={onNew} className="mt-1 inline-flex min-h-10 items-center justify-center gap-2 rounded-xl border border-accent/40 bg-accent/8 text-sm font-medium text-accent-ink hover:bg-accent/14">
        <Plus className="size-4" aria-hidden />{t('reports.new')}
      </button>
    </Card>
  )
}

function useWhen() {
  const { t } = useTranslation()
  return (r: Report) => r.period === 'daily' ? t(r.workdays ? 'reports.whenWorkdays' : 'reports.whenDaily', { time: r.time })
    : r.period === 'weekly' ? t('reports.whenWeekly', { day: t(`reports.day.${r.weekday}`), time: r.time }) : t('reports.whenMonthly', { time: r.time })
}

/** A button that opens a searchable checkbox list. */
function MultiPick({ icon: Icon, all, some, options, value, onChange, showLabel }: {
  icon: LucideIcon; all: string; some: (list: string) => string; options: ReportOption[]; value: string[]; onChange: (v: string[]) => void; showLabel?: boolean
}) {
  const { t } = useTranslation()
  const [open, setOpen] = useState(false)
  const [q, setQ] = useState('')
  const ref = useRef<HTMLDivElement>(null)
  useEffect(() => {
    if (!open) return
    const close = (e: MouseEvent) => { if (!ref.current?.contains(e.target as Node)) setOpen(false) }
    const esc = (e: KeyboardEvent) => { if (e.key === 'Escape') setOpen(false) }
    document.addEventListener('mousedown', close)
    document.addEventListener('keydown', esc)
    return () => { document.removeEventListener('mousedown', close); document.removeEventListener('keydown', esc) }
  }, [open])
  const name = (v: string) => {
    const o = options.find((x) => x.value === v)
    return showLabel ? o?.label.split(' · ').pop() || v : v
  }
  const label = value.length === 0 ? all : some(value.slice(0, 2).map(name).join(', ') + (value.length > 2 ? ` +${value.length - 2}` : ''))
  const shown = options.filter((o) => !q || `${o.value} ${o.label}`.toLowerCase().includes(q.toLowerCase()))
  return (
    <div ref={ref} className="relative">
      <button type="button" aria-expanded={open} onClick={() => setOpen(!open)}
        className={`inline-flex min-h-9 items-center gap-2 rounded-full border px-3.5 text-sm transition ${value.length ? 'border-accent/50 bg-accent/12 text-ink' : 'border-line text-ink-2 hover:bg-tint/5'}`}>
        <Icon className="size-3.5" aria-hidden />{label}<ChevronDown className="size-3.5 text-subtle" aria-hidden />
      </button>
      {open && (
        <div className="absolute left-0 z-30 mt-1.5 w-[300px] max-w-[calc(100vw-32px)] rounded-xl border border-line bg-surface p-2 shadow-2xl">
          <input autoFocus value={q} onChange={(e) => setQ(e.target.value)} placeholder={t('reports.search')} aria-label={t('reports.search')}
            className="mb-1.5 min-h-9 w-full rounded-lg border border-line bg-field px-3 text-sm text-ink outline-none focus:border-accent/60" />
          <div className="max-h-64 overflow-y-auto">
            {shown.map((o) => {
              const on = value.includes(o.value)
              return (
                <button key={o.value} type="button" role="checkbox" aria-checked={on} onClick={() => onChange(on ? value.filter((v) => v !== o.value) : [...value, o.value])}
                  className={`flex w-full items-center gap-2.5 rounded-lg px-2.5 py-2 text-left text-sm ${on ? 'bg-accent/10 text-ink' : 'text-ink-2 hover:bg-tint/5'}`}>
                  <Box on={on} />
                  <span className="min-w-0 truncate">{showLabel ? o.label : <><span className="font-mono">{o.value}</span>{o.label && <span className="text-subtle"> · {o.label}</span>}</>}</span>
                </button>
              )
            })}
            {shown.length === 0 && <p className="px-2.5 py-2 text-sm text-muted">–</p>}
          </div>
          {value.length > 0 && (
            <button type="button" onClick={() => onChange([])} className="mt-1 inline-flex min-h-8 items-center gap-1.5 rounded-lg px-2.5 text-xs text-muted hover:text-ink">
              <X className="size-3.5" aria-hidden />{t('reports.clear')}
            </button>
          )}
        </div>
      )}
    </div>
  )
}

function Box({ on }: { on: boolean }) {
  return (
    <span className={`grid size-[18px] flex-none place-items-center rounded-md ${on ? 'bg-accent text-on-accent' : 'border-[1.5px] border-tint/25'}`}>
      {on && <Check className="size-3" strokeWidth={3} aria-hidden />}
    </span>
  )
}

/** The sections: tick to include, drag (or use the arrow keys on the handle) to reorder. */
function SectionList({ value, onChange }: { value: ReportSection[]; onChange: (v: ReportSection[]) => void }) {
  const { t } = useTranslation()
  // The order: the ticked sections in their order, then the others.
  const order = useMemo(() => [...value, ...allSections.filter((s) => !value.includes(s))], [value])
  const [drag, setDrag] = useState<ReportSection | null>(null)
  const [over, setOver] = useState<ReportSection | null>(null)
  const emit = (o: ReportSection[], on: (s: ReportSection) => boolean) => onChange(o.filter(on))
  const move = (s: ReportSection, to: number) => {
    const o = order.filter((x) => x !== s)
    o.splice(Math.max(0, Math.min(o.length, to)), 0, s)
    emit(o, (x) => value.includes(x))
  }
  const onDrop = (e: DragEvent, target: ReportSection) => {
    e.preventDefault()
    if (drag && drag !== target) move(drag, order.indexOf(target))
    setDrag(null)
    setOver(null)
  }
  return (
    <ul className="flex flex-col gap-2">
      {order.map((s) => {
        const on = value.includes(s)
        const Icon = icons[s]
        return (
          <li key={s} draggable onDragStart={(e) => { setDrag(s); e.dataTransfer.effectAllowed = 'move' }} onDragEnd={() => { setDrag(null); setOver(null) }}
            onDragOver={(e) => { e.preventDefault(); setOver(s) }} onDrop={(e) => onDrop(e, s)}
            className={`flex items-center gap-3 rounded-xl border px-2.5 py-2 transition ${on ? 'border-accent/30 bg-accent/5' : 'border-line'} ${over === s && drag !== s ? 'ring-2 ring-accent/40' : ''} ${drag === s ? 'opacity-50' : ''}`}>
            <button type="button" aria-label={`${t(`reports.section.${s}.title`)}: ${t('reports.moveUp')} / ${t('reports.moveDown')}`}
              onKeyDown={(e) => {
                if (e.key === 'ArrowUp' || e.key === 'ArrowDown') { e.preventDefault(); move(s, order.indexOf(s) + (e.key === 'ArrowUp' ? -1 : 1)) }
              }}
              className="cursor-grab rounded p-1 text-subtle hover:text-ink active:cursor-grabbing"><GripVertical className="size-4" aria-hidden /></button>
            <button type="button" role="checkbox" aria-checked={on} onClick={() => emit(order, (x) => (x === s ? !on : value.includes(x)))}
              className="flex min-w-0 flex-1 items-center gap-3 text-left">
              <Box on={on} />
              <span className={`grid size-8 flex-none place-items-center rounded-lg ${on ? 'bg-accent/12 text-accent' : 'bg-tint/5 text-subtle'}`}><Icon className="size-4" aria-hidden /></span>
              <span className="min-w-0">
                <span className={`block text-sm font-medium ${on ? 'text-ink' : 'text-ink-2'}`}>{t(`reports.section.${s}.title`)}</span>
                <span className="block text-xs text-subtle">{t(`reports.section.${s}.text`)}</span>
              </span>
            </button>
          </li>
        )
      })}
    </ul>
  )
}

/** The PDF as it will look, made by the server a moment after the last change. */
function Preview({ report }: { report: Report }) {
  const { t } = useTranslation()
  const [url, setUrl] = useState('')
  const [busy, setBusy] = useState(false)
  const [failed, setFailed] = useState<unknown>(null)
  const key = JSON.stringify({ ...report, enabled: false, recipients: [], subject: '', lastSent: '', nextSend: '', covers: '' })
  useEffect(() => {
    let cancelled = false
    const id = setTimeout(async () => {
      if (report.sections.length === 0 || (report.range === 'custom' && (!report.from || !report.to))) return
      setBusy(true)
      try {
        const blob = await render(JSON.parse(key) as Report, 'pdf', false)
        if (cancelled) return
        setFailed(null)
        setUrl((old) => { if (old) URL.revokeObjectURL(old); return URL.createObjectURL(blob) })
      } catch (e) {
        if (!cancelled) setFailed(e)
      } finally {
        if (!cancelled) setBusy(false)
      }
    }, 700)
    return () => { cancelled = true; clearTimeout(id) }
  }, [key, report.sections.length, report.range, report.from, report.to])
  useEffect(() => () => { if (url) URL.revokeObjectURL(url) }, [url])
  return (
    <Card className="flex flex-col gap-3 p-4">
      <div className="flex items-center gap-2">
        <span className="text-[11px] font-medium uppercase tracking-[0.1em] text-subtle">{t('reports.preview')}</span>
        {busy && <Loader2 className="size-3.5 animate-spin text-accent" aria-label={t('reports.previewBusy')} />}
        <span className="flex-1" />
        {url && (
          <a href={url} target="_blank" rel="noreferrer" className="inline-flex items-center gap-1.5 text-xs text-muted hover:text-ink">
            <ExternalLink className="size-3.5" aria-hidden />{t('reports.openTab')}
          </a>
        )}
      </div>
      {failed ? <ErrorMessage error={failed} /> : null}
      <div className="relative aspect-[1/1.414] w-full overflow-hidden rounded-lg border border-line bg-white">
        {url ? (
          <iframe title={t('reports.preview')} src={`${url}#toolbar=0&navpanes=0&view=FitH`} className="size-full" />
        ) : (
          <div className="grid size-full place-items-center text-sm text-slate-500">{busy ? t('reports.previewBusy') : t('reports.previewHint')}</div>
        )}
      </div>
      <p className="text-xs text-subtle">{t('reports.previewHint')}</p>
    </Card>
  )
}

/** Company name and logo on every report. */
function Branding({ data, onSaved }: { data: ReportList | null; onSaved: () => void }) {
  const { t } = useTranslation()
  const [company, setCompany] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<unknown>(null)
  const [ok, setOk] = useState(false)
  const [stamp, setStamp] = useState(0)
  const file = useRef<HTMLInputElement>(null)
  const value = company ?? data?.company ?? ''
  async function put(body: { company: string; logo?: string }) {
    setBusy(true)
    setError(null)
    setOk(false)
    try {
      await api('PUT', '/reports/branding', body)
      setOk(true)
      setStamp(Date.now())
      onSaved()
    } catch (e) {
      setError(e)
    } finally {
      setBusy(false)
    }
  }
  function upload(f: File) {
    const r = new FileReader()
    r.onload = () => put({ company: value, logo: String(r.result) })
    r.readAsDataURL(f)
  }
  return (
    <Card className="flex flex-col gap-3 p-4">
      <span className="text-[11px] font-medium uppercase tracking-[0.1em] text-subtle">{t('reports.layout')}</span>
      <ErrorMessage error={error} />
      {ok && <Alert tone="ok">{t('reports.logoSaved')}</Alert>}
      <Input label={t('reports.company')} name="company" value={value} maxLength={80} hint={t('reports.companyHint')} onChange={(e) => { setOk(false); setCompany(e.target.value) }} />
      <div className="flex flex-col gap-1.5">
        <span className="text-sm font-medium text-ink-2">{t('reports.logo')}</span>
        <div className="flex items-center gap-3">
          <span className="grid size-12 flex-none place-items-center overflow-hidden rounded-lg border border-line bg-white">
            {data?.hasLogo ? <img src={`/api/reports/logo?v=${stamp}`} alt="" className="max-h-10 max-w-10 object-contain" /> : <ImageUp className="size-5 text-slate-400" aria-hidden />}
          </span>
          <input ref={file} type="file" accept="image/png,image/jpeg" className="hidden" onChange={(e) => { const f = e.target.files?.[0]; if (f) upload(f); e.target.value = '' }} />
          <Button variant="ghost" onClick={() => file.current?.click()}>{t('reports.logoUpload')}</Button>
          {data?.hasLogo && <IconButton label={t('reports.logoRemove')} danger onClick={() => put({ company: value, logo: '-' })}><Trash2 className="size-4" aria-hidden /></IconButton>}
        </div>
        <p className="text-xs text-subtle">{t('reports.logoHint')}</p>
      </div>
      <Button variant="secondary" busy={busy} onClick={() => put({ company: value })}>{t('reports.saveLayout')}</Button>
    </Card>
  )
}

function ScheduleDialog({ report, onClose, onSave, busy, error }: {
  report: Report; onClose: () => void; onSave: (r: Report) => void; busy: boolean; error: unknown
}) {
  const { t, i18n } = useTranslation()
  const [r, setR] = useState<Report>({ ...report, attachPdf: report.attachPdf || !report.attachCsv })
  const [to, setTo] = useState(report.recipients.join(', '))
  const [sent, setSent] = useState('')
  const [sendErr, setSendErr] = useState<unknown>(null)
  const set = (p: Partial<Report>) => setR((x) => ({ ...x, ...p }))
  const full = (enabled: boolean): Report => ({ ...r, enabled, recipients: splitList(to) })
  const next = report.nextSend && report.enabled
    ? t('reports.next', { when: new Date(report.nextSend).toLocaleString(i18n.language, { weekday: 'long', day: 'numeric', month: 'long', hour: '2-digit', minute: '2-digit' }), covers: report.covers })
    : ''
  async function sendMe() {
    setSent('')
    setSendErr(null)
    try {
      const res = await api<{ to: string }>('POST', `/reports/${report.id}/send`, {})
      setSent(res.to)
    } catch (e) {
      setSendErr(e)
    }
  }
  return (
    <Modal title={t('reports.sT')} subtitle={t('reports.sS')} onClose={onClose}
      footer={
        <>
          {report.id > 0 ? (
            <Button variant="secondary" className="mr-auto" onClick={sendMe}><Mail className="size-4" aria-hidden />{t('reports.sendMe')}</Button>
          ) : (
            <span className="mr-auto self-center text-xs text-subtle">{t('reports.sendSaveFirst')}</span>
          )}
          {report.enabled && <Button variant="secondary" busy={busy} onClick={() => onSave(full(false))}>{t('reports.scheduleOff')}</Button>}
          <Button variant="secondary" onClick={onClose}>{t('reports.cancel')}</Button>
          <Button busy={busy} onClick={() => onSave(full(true))}><Check className="size-4" aria-hidden />{t('reports.scheduleOn')}</Button>
        </>
      }>
      <ErrorMessage error={error || sendErr} />
      {sent && <Alert tone="ok">{t('reports.sentTo', { to: sent })}</Alert>}
      <Segmented<ReportPeriod> label={t('reports.freq')} value={r.period} onChange={(v) => set({ period: v })}
        options={(['daily', 'weekly', 'monthly'] as const).map((k) => ({ key: k, label: t(`reports.freqs.${k}`) }))} />
      <p className="-mt-2 text-xs text-subtle">{t(`reports.covers.${r.period}`)}</p>
      <div className="grid gap-4 sm:grid-cols-2">
        <Input type="time" label={t('reports.time')} name="time" value={r.time} onChange={(e) => set({ time: e.target.value })} />
        {r.period === 'weekly' && (
          <Select label={t('reports.weekday')} name="weekday" value={r.weekday} onChange={(e) => set({ weekday: Number(e.target.value) })}>
            {[1, 2, 3, 4, 5, 6, 7].map((d) => <option key={d} value={d}>{t(`reports.day.${d}`)}</option>)}
          </Select>
        )}
      </div>
      {r.period === 'daily' && <Toggle label={t('reports.workdays')} checked={r.workdays} onChange={(v) => set({ workdays: v })} />}
      <Textarea label={t('reports.recipients')} name="recipients" rows={2} value={to} hint={t('reports.recipientsHint')} onChange={(e) => setTo(e.target.value)} />
      <Input label={t('reports.subject')} name="subject" value={r.subject} maxLength={200} placeholder={`${r.name || t('reports.untitled')} · {period}`}
        hint={t('reports.subjectHint')} onChange={(e) => set({ subject: e.target.value })} />
      <Fieldset label={t('reports.attachments')}>
        <Check2 label={t('reports.attachPdf')} on={r.attachPdf} onChange={(v) => set({ attachPdf: v })} />
        <Check2 label={t('reports.attachCsv')} on={r.attachCsv} onChange={(v) => set({ attachCsv: v })} />
      </Fieldset>
      <Toggle label={t('reports.skipEmpty')} checked={r.skipEmpty} onChange={(v) => set({ skipEmpty: v })} />
      {next && <div className="rounded-xl border border-accent/30 bg-accent/6 px-3.5 py-2.5 text-sm text-ink-2">{next}</div>}
    </Modal>
  )
}

function Fieldset({ label, children }: { label: string; children: ReactNode }) {
  return (
    <fieldset className="flex flex-col gap-1.5">
      <legend className="mb-1.5 text-sm font-medium text-ink-2">{label}</legend>
      <div className="flex flex-wrap gap-x-6 gap-y-2">{children}</div>
    </fieldset>
  )
}

function Check2({ label, on, onChange }: { label: string; on: boolean; onChange: (v: boolean) => void }) {
  return (
    <button type="button" role="checkbox" aria-checked={on} onClick={() => onChange(!on)} className="inline-flex min-h-9 items-center gap-2.5 text-sm text-ink-2">
      <Box on={on} />{label}
    </button>
  )
}
