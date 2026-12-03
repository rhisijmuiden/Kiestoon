import { useEffect, useMemo, useRef, useState } from 'react'
import { useNavigate } from 'react-router'
import { useTranslation } from 'react-i18next'
import { Clock, CornerDownLeft, GitBranch, ListOrdered, Presentation, Search, Smartphone, User, UserCog, UsersRound, Waypoints, X, type LucideIcon } from 'lucide-react'
import { nav, visible } from './nav'
import { api, roleRank, type Role } from '../lib/api'
import { useNavPrefs } from '../lib/navprefs'

type Entry = { id: string; kind: 'page' | 'tab' | 'record' | 'recent'; label: string; hint: string; path: string; icon: LucideIcon; words: string }

type Rec = { id: number; name?: string; number?: string; label?: string; mac?: string; model?: string; username?: string; displayName?: string }

/** Where each kind of record lives, and how to name it. */
const sources: { kind: string; path: string; page: string; icon: LucideIcon; name: (r: Rec) => string }[] = [
  { kind: 'extension', path: '/pbx/extensions', page: '/extensions', icon: User, name: (r) => `${r.number} · ${r.name}` },
  { kind: 'queue', path: '/pbx/queues', page: '/queues', icon: ListOrdered, name: (r) => `${r.name} · ${r.number}` },
  { kind: 'ringgroup', path: '/pbx/ringgroups', page: '/ring-groups', icon: UsersRound, name: (r) => `${r.name} · ${r.number}` },
  { kind: 'ivr', path: '/pbx/ivrs', page: '/ivr', icon: GitBranch, name: (r) => r.name ?? '' },
  { kind: 'trunk', path: '/pbx/trunks', page: '/trunks', icon: Waypoints, name: (r) => r.name ?? '' },
  { kind: 'phone', path: '/phones', page: '/phones', icon: Smartphone, name: (r) => [r.label || r.model, r.mac].filter(Boolean).join(' · ') },
  { kind: 'conference', path: '/pbx/conferences', page: '/conferences', icon: Presentation, name: (r) => `${r.name} · ${r.number}` },
  { kind: 'user', path: '/users', page: '/users', icon: UserCog, name: (r) => [r.displayName, r.username].filter(Boolean).join(' · ') },
]

const norm = (s: string) => s.toLowerCase().normalize('NFD').replace(/[̀-ͯ]/g, '')

/** Search over pages, tabs inside pages and records. Opens with Ctrl K, Cmd K or "/". */
export function CommandPalette({ open, onClose, role, hasExtension }: { open: boolean; onClose: () => void; role?: Role; hasExtension: boolean }) {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const prefs = useNavPrefs()
  const [q, setQ] = useState('')
  const [sel, setSel] = useState(0)
  const [records, setRecords] = useState<Entry[]>([])
  const loaded = useRef(false)
  const input = useRef<HTMLInputElement>(null)
  const list = useRef<HTMLDivElement>(null)
  const admin = roleRank(role) >= roleRank('admin')

  // Pages and their tabs, in the user's language.
  const pages = useMemo(() => {
    const out: Entry[] = []
    for (const g of nav) {
      const group = g.key ? t(`nav.${g.key}`) : ''
      for (const i of g.items) {
        if (!visible(i, role, hasExtension)) continue
        const name = t(`nav.${i.key}`)
        const words = [name, group, t(`${i.key}.title`, { defaultValue: '' }), ...(i.keywords ?? []).map((k) => t(k, { defaultValue: k }))].join(' ')
        out.push({ id: 'p:' + i.key, kind: 'page', label: name, hint: group, path: i.path, icon: i.icon, words })
        for (const tab of i.tabs ?? []) {
          if (roleRank(role) < roleRank(tab.min ?? i.min ?? 'admin')) continue
          const tl = t(tab.label)
          out.push({ id: `t:${i.key}:${tab.tab}`, kind: 'tab', label: `${name} › ${tl}`, hint: group, path: `${i.path}?tab=${tab.tab}`, icon: i.icon, words: `${tl} ${name}` })
        }
      }
    }
    return out
  }, [t, role, hasExtension])

  // Records are fetched the first time search opens (admins only), quietly skipping lists that fail.
  useEffect(() => {
    if (!open || !admin || loaded.current) return
    loaded.current = true
    Promise.all(
      sources.map((s) =>
        api<Rec[]>('GET', s.path)
          .then((rows) =>
            (rows ?? []).map<Entry>((r) => {
              const label = s.name(r)
              return { id: `r:${s.kind}:${r.id}`, kind: 'record', label, hint: t(`search.kind.${s.kind}`), path: `${s.page}?open=${r.id}`, icon: s.icon, words: `${label} ${r.number ?? ''} ${r.mac ?? ''} ${t(`search.kind.${s.kind}`)}` }
            }),
          )
          .catch(() => [] as Entry[]),
      ),
    ).then((all) => setRecords(all.flat()))
  }, [open, admin, t])

  useEffect(() => {
    if (open) {
      setQ('')
      setSel(0)
      setTimeout(() => input.current?.focus(), 0)
    }
  }, [open])

  const results = useMemo(() => {
    const query = norm(q.trim())
    if (!query) {
      const byPath = new Map(pages.map((p) => [p.path, p]))
      return prefs.recent
        .map((path) => byPath.get(path) ?? byPath.get(path.split('?')[0]))
        .filter((e): e is Entry => !!e)
        .filter((e, i, a) => a.findIndex((x) => x.id === e.id) === i)
        .map((e) => ({ ...e, kind: 'recent' as const }))
    }
    const terms = query.split(/\s+/)
    const score = (e: Entry) => {
      const label = norm(e.label), words = norm(e.words)
      if (!terms.every((term) => words.includes(term) || label.includes(term))) return -1
      return (label.startsWith(terms[0]) ? 3 : 0) + (label.includes(query) ? 2 : 0) + (e.kind === 'page' ? 1 : 0)
    }
    const ranked = (kind: Entry['kind'], max: number) =>
      [...pages, ...records].filter((e) => e.kind === kind).map((e) => [score(e), e] as const).filter(([s]) => s >= 0).sort((a, b) => b[0] - a[0]).slice(0, max).map(([, e]) => e)
    return [...ranked('page', 6), ...ranked('tab', 5), ...ranked('record', 8)]
  }, [q, pages, records, prefs.recent])

  useEffect(() => setSel(0), [q])
  useEffect(() => {
    list.current?.querySelector<HTMLElement>(`[data-i="${sel}"]`)?.scrollIntoView({ block: 'nearest' })
  }, [sel])

  if (!open) return null

  const go = (e?: Entry) => {
    if (!e) return
    onClose()
    navigate(e.path)
  }
  const onKey = (ev: React.KeyboardEvent) => {
    if (ev.key === 'ArrowDown') { ev.preventDefault(); setSel((s) => Math.min(s + 1, results.length - 1)) }
    else if (ev.key === 'ArrowUp') { ev.preventDefault(); setSel((s) => Math.max(s - 1, 0)) }
    else if (ev.key === 'Enter') { ev.preventDefault(); go(results[sel]) }
    else if (ev.key === 'Escape') { ev.preventDefault(); onClose() }
  }

  const heading: Record<Entry['kind'], string> = { page: t('search.pages'), tab: t('search.tabs'), record: t('search.records'), recent: t('search.recent') }
  const listId = 'kt-search-results'

  return (
    <div className="fixed inset-0 z-[60] flex items-start justify-center bg-black/55 px-4 pt-[12vh] backdrop-blur-sm" onMouseDown={onClose}>
      <div
        role="dialog"
        aria-modal="true"
        aria-label={t('search.label')}
        onMouseDown={(e) => e.stopPropagation()}
        className="w-full max-w-[620px] overflow-hidden rounded-2xl border border-line bg-surface shadow-[0_30px_80px_rgb(0_0_0_/_0.45)]"
      >
        <div className="flex items-center gap-3 border-b border-line px-4">
          <Search className="size-5 flex-none text-accent" aria-hidden />
          <input
            ref={input}
            value={q}
            onChange={(e) => setQ(e.target.value)}
            onKeyDown={onKey}
            placeholder={t('search.placeholder')}
            aria-label={t('search.label')}
            role="combobox"
            aria-expanded="true"
            aria-controls={listId}
            aria-activedescendant={results[sel] ? `kt-s-${sel}` : undefined}
            className="min-h-14 flex-1 bg-transparent text-base text-ink outline-none placeholder:text-subtle"
            style={{ outline: 'none' }}
          />
          <button type="button" onClick={onClose} aria-label={t('search.close')} className="inline-flex size-9 items-center justify-center rounded-lg text-muted hover:bg-tint/5 hover:text-ink">
            <X className="size-4" aria-hidden />
          </button>
        </div>
        <div ref={list} id={listId} role="listbox" className="max-h-[min(60vh,480px)] overflow-y-auto py-2">
          {q.trim() && !results.length && <p className="px-4 py-6 text-center text-sm text-muted">{t('search.noResults', { q: q.trim() })}</p>}
          {results.map((e, i) => (
            <div key={e.id}>
              {(i === 0 || results[i - 1].kind !== e.kind) && (
                <div className="flex items-center gap-2 px-4 pb-1 pt-2 text-[11px] uppercase tracking-[0.1em] text-subtle">
                  {e.kind === 'recent' && <Clock className="size-3" aria-hidden />}
                  {heading[e.kind]}
                </div>
              )}
              <div
                id={`kt-s-${i}`}
                data-i={i}
                role="option"
                aria-selected={i === sel}
                onMouseMove={() => setSel(i)}
                onClick={() => go(e)}
                className={`flex min-h-10 cursor-pointer items-center gap-3 px-4 text-sm ${i === sel ? 'bg-accent/12 text-ink' : 'text-ink-2'}`}
              >
                <e.icon className={`size-4 flex-none ${i === sel ? 'text-accent' : 'text-muted'}`} strokeWidth={1.8} aria-hidden />
                <span className="flex-1 truncate">{e.label}</span>
                <span className="truncate text-xs text-subtle">{e.hint}</span>
                {i === sel && <CornerDownLeft className="size-3.5 flex-none text-muted" aria-hidden />}
              </div>
            </div>
          ))}
        </div>
        <div className="border-t border-line px-4 py-2.5 text-xs text-subtle">{t('search.hint')}</div>
      </div>
    </div>
  )
}

/** Ctrl K / Cmd K anywhere, or "/" when not typing, opens search. */
export function useSearchShortcut(open: () => void) {
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      const typing = e.target instanceof HTMLElement && (e.target.isContentEditable || ['INPUT', 'TEXTAREA', 'SELECT'].includes(e.target.tagName))
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') {
        e.preventDefault()
        open()
      } else if (e.key === '/' && !typing && !e.ctrlKey && !e.metaKey && !e.altKey) {
        e.preventDefault()
        open()
      }
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [open])
}
