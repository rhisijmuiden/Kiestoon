import { useEffect } from 'react'
import { NavLink, useLocation } from 'react-router'
import { useTranslation } from 'react-i18next'
import { ChevronDown, Search, Star } from 'lucide-react'
import { isWorkspacePath, nav, visible, type NavItem } from './nav'
import type { Role } from '../lib/api'
import { rememberRecent, setNavPrefs, useNavPrefs } from '../lib/navprefs'

/** Left menu: search button, workspace/admin switch, favourites and collapsible groups. */
export function SideNav({ role, hasExtension, onSearch }: { role?: Role; hasExtension: boolean; onSearch: () => void }) {
  const { t } = useTranslation()
  const { pathname, search } = useLocation()
  const prefs = useNavPrefs()

  const groups = nav
    .map((g) => ({ ...g, items: g.items.filter((i) => visible(i, role, hasExtension)) }))
    .filter((g) => g.items.length)
  const workspace = groups.filter((g) => g.workspace)
  const admin = groups.filter((g) => !g.workspace)
  const both = workspace.length > 0 && admin.length > 0
  const mode = !both ? (admin.length ? 'admin' : 'workspace') : prefs.mode

  // Follow the page: opening a workspace page shows the workspace menu, and the other way round.
  useEffect(() => {
    if (pathname === '/' || pathname === '/account') return
    rememberRecent(pathname + search)
    if (both) setNavPrefs({ mode: isWorkspacePath(pathname) ? 'workspace' : 'admin' })
  }, [pathname, search, both])

  const isActive = (i: NavItem) => (i.path === '/' || i.path === '/me' ? pathname === i.path : pathname === i.path || pathname.startsWith(i.path + '/'))
  const shown = mode === 'workspace' ? workspace : admin
  const all = admin.flatMap((g) => g.items)
  const favourites = prefs.favourites.map((k) => all.find((i) => i.key === k)).filter((i): i is NavItem => !!i)

  return (
    <nav className="flex flex-col gap-0.5">
      <button
        type="button"
        onClick={onSearch}
        className="mb-2 flex min-h-10 items-center gap-2.5 rounded-[10px] border border-line bg-field px-3 text-left text-sm text-subtle transition hover:border-accent/40 hover:text-ink-2"
      >
        <Search className="size-4 flex-none" aria-hidden />
        <span className="flex-1 truncate">{t('search.button')}</span>
        <kbd className="hidden rounded-md border border-line bg-surface px-1.5 font-mono text-[11px] text-muted lg:inline">Ctrl K</kbd>
      </button>

      {both && (
        <div role="radiogroup" aria-label={t('nav.modeLabel')} className="mb-1 grid grid-cols-2 gap-1 rounded-[10px] border border-line bg-inset p-1">
          {(['workspace', 'admin'] as const).map((m) => (
            <button
              key={m}
              type="button"
              role="radio"
              aria-checked={mode === m}
              onClick={() => setNavPrefs({ mode: m })}
              className={`min-h-8 rounded-lg text-[13px] transition ${mode === m ? 'bg-surface text-ink shadow-sm ring-1 ring-line' : 'text-muted hover:text-ink'}`}
            >
              {t(m === 'workspace' ? 'nav.modeWorkspace' : 'nav.modeAdmin')}
            </button>
          ))}
        </div>
      )}

      {shown.map((group, gi) => {
        if (!group.key || group.workspace) return <div key={gi} className="flex flex-col gap-0.5">{group.items.map((i) => <Item key={i.key} item={i} active={isActive(i)} />)}</div>
        const hasActive = group.items.some(isActive)
        const open = hasActive || !prefs.closed.includes(group.key)
        const name = t(`nav.${group.key}`)
        return (
          <div key={group.key} className="flex flex-col gap-0.5">
            {gi === 1 && mode === 'admin' && favourites.length > 0 && (
              <div className="flex flex-col gap-0.5">
                <div className="flex items-center gap-2 px-3 pb-1 pt-3 text-[11px] uppercase tracking-[0.12em] text-subtle">
                  <Star className="size-3" aria-hidden />
                  {t('nav.favourites')}
                </div>
                {favourites.map((i) => <Item key={'fav-' + i.key} item={i} active={isActive(i)} favourite />)}
              </div>
            )}
            <button
              type="button"
              aria-expanded={open}
              aria-label={t('nav.toggleGroup', { name })}
              disabled={hasActive}
              onClick={() => setNavPrefs((p) => ({ closed: open ? [...p.closed, group.key!] : p.closed.filter((k) => k !== group.key) }))}
              className="flex items-center gap-2 rounded-md px-3 pb-1 pt-3 text-left text-[11px] uppercase tracking-[0.12em] text-subtle hover:text-ink-2 disabled:cursor-default disabled:hover:text-subtle"
            >
              <ChevronDown className={`size-3.5 flex-none transition-transform ${open ? '' : '-rotate-90'}`} aria-hidden />
              <span className="flex-1 truncate">{name}</span>
              {!open && <span className="font-mono text-[11px] tracking-normal">{group.items.length}</span>}
            </button>
            {open && group.items.map((i) => <Item key={i.key} item={i} active={isActive(i)} favourite={prefs.favourites.includes(i.key)} canStar />)}
          </div>
        )
      })}
    </nav>
  )
}

function Item({ item, active, favourite = false, canStar = false }: { item: NavItem; active: boolean; favourite?: boolean; canStar?: boolean }) {
  const { t } = useTranslation()
  const name = t(`nav.${item.key}`)
  return (
    <div className="group relative">
      <NavLink
        to={item.path}
        end={item.path === '/' || item.path === '/me'}
        aria-current={active ? 'page' : undefined}
        className={`flex min-h-9 items-center gap-3 rounded-[10px] px-3 pr-9 text-sm transition ${
          active ? 'bg-accent/12 text-ink shadow-[inset_0_0_0_1px_rgb(34_211_238_/_0.35)]' : 'text-nav hover:bg-tint/5 hover:text-ink'
        }`}
      >
        <item.icon className={`size-[18px] flex-none ${active ? 'text-accent' : ''}`} strokeWidth={1.8} aria-hidden />
        <span className="flex-1 truncate">{name}</span>
      </NavLink>
      {(canStar || favourite) && (
        <button
          type="button"
          aria-pressed={favourite}
          aria-label={t(favourite ? 'nav.removeFavourite' : 'nav.addFavourite', { name })}
          title={t(favourite ? 'nav.removeFavourite' : 'nav.addFavourite', { name })}
          onClick={() => setNavPrefs((p) => ({ favourites: favourite ? p.favourites.filter((k) => k !== item.key) : [...p.favourites, item.key] }))}
          className={`absolute right-1.5 top-1/2 inline-flex size-7 -translate-y-1/2 items-center justify-center rounded-md transition hover:bg-tint/5 focus-visible:opacity-100 ${
            favourite ? 'text-warn' : 'text-subtle opacity-0 group-hover:opacity-100'
          }`}
        >
          <Star className={`size-3.5 ${favourite ? 'fill-current' : ''}`} aria-hidden />
        </button>
      )}
    </div>
  )
}
