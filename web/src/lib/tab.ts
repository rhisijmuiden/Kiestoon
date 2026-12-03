import { useEffect } from 'react'
import { useSearchParams } from 'react-router'

/** The open tab of a page, kept in ?tab= so search, help and links can open a tab directly. */
export function useTab<T extends string>(tabs: readonly T[], fallback: T = tabs[0]): [T, (v: T) => void] {
  const [params, setParams] = useSearchParams()
  const raw = params.get('tab') as T | null
  const tab = raw && tabs.includes(raw) ? raw : fallback
  const setTab = (v: T) =>
    setParams(
      (p) => {
        const next = new URLSearchParams(p)
        if (v === fallback) next.delete('tab')
        else next.set('tab', v)
        return next
      },
      { replace: true },
    )
  return [tab, setTab]
}

/** Opens the record named in ?open=<id> once the list has loaded (used by search), then clears the parameter. */
export function useOpenParam<T extends { id: number }>(items: T[] | null | undefined, open: (item: T) => void) {
  const [params, setParams] = useSearchParams()
  const id = Number(params.get('open'))
  useEffect(() => {
    if (!id || !items) return
    const item = items.find((i) => i.id === id)
    if (item) open(item)
    setParams(
      (p) => {
        const next = new URLSearchParams(p)
        next.delete('open')
        return next
      },
      { replace: true },
    )
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [id, items])
}
