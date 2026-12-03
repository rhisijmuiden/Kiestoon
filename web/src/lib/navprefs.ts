import { useSyncExternalStore } from 'react'

/** Per-browser menu preferences: workspace/admin mode, closed groups, favourite pages and recent pages. */
export type NavPrefs = { mode: 'workspace' | 'admin'; closed: string[]; favourites: string[]; recent: string[] }

const KEY = 'kiestoon.nav'
const empty: NavPrefs = { mode: 'admin', closed: [], favourites: [], recent: [] }
const listeners = new Set<() => void>()

function read(): NavPrefs {
  try {
    const raw = JSON.parse(localStorage.getItem(KEY) || '{}')
    return {
      mode: raw.mode === 'workspace' ? 'workspace' : 'admin',
      closed: Array.isArray(raw.closed) ? raw.closed.filter((s: unknown) => typeof s === 'string') : [],
      favourites: Array.isArray(raw.favourites) ? raw.favourites.filter((s: unknown) => typeof s === 'string') : [],
      recent: Array.isArray(raw.recent) ? raw.recent.filter((s: unknown) => typeof s === 'string') : [],
    }
  } catch {
    return empty
  }
}

let prefs = read()

export function setNavPrefs(change: Partial<NavPrefs> | ((p: NavPrefs) => Partial<NavPrefs>)) {
  const next = { ...prefs, ...(typeof change === 'function' ? change(prefs) : change) }
  if (JSON.stringify(next) === JSON.stringify(prefs)) return
  prefs = next
  try {
    localStorage.setItem(KEY, JSON.stringify(prefs))
  } catch {
    /* storage blocked: keep it for this visit */
  }
  listeners.forEach((l) => l())
}

export function useNavPrefs(): NavPrefs {
  return useSyncExternalStore(
    (l) => {
      listeners.add(l)
      return () => listeners.delete(l)
    },
    () => prefs,
  )
}

/** Remembers a visited page (path with query) for the "Recent" list in search. */
export function rememberRecent(path: string) {
  setNavPrefs((p) => ({ recent: [path, ...p.recent.filter((r) => r !== path)].slice(0, 6) }))
}
