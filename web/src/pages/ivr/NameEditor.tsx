import { useEffect, useId, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Check, Pencil, X } from 'lucide-react'

export const IVR_NAME_MAX = 60

/** Checks a menu name the same way the server does; returns the error key, or '' when it is fine. */
export function ivrNameError(name: string, others: string[]): string {
  const n = name.trim()
  if (!n) return 'ivr.rename.required'
  if (others.some((o) => o.trim().toLowerCase() === n.toLowerCase())) return 'ivr.rename.taken'
  return ''
}

/**
 * The menu name in the top bar of the builder. Click the name or the pencil to edit it in place;
 * Enter or the tick keeps it, Escape or the cross puts the old name back.
 */
export function NameEditor({ value, others, onChange, startEditing }: {
  value: string
  others: string[]
  onChange: (name: string) => void
  startEditing?: boolean
}) {
  const { t } = useTranslation()
  const [editing, setEditing] = useState(!!startEditing)
  const [draft, setDraft] = useState(value)
  const [touched, setTouched] = useState(false)
  const input = useRef<HTMLInputElement>(null)
  const errId = useId()

  useEffect(() => {
    if (editing) input.current?.select()
  }, [editing])

  const error = ivrNameError(draft, others)
  const showError = touched && error

  function open() {
    setDraft(value)
    setTouched(false)
    setEditing(true)
  }
  function cancel() {
    setDraft(value)
    setTouched(false)
    setEditing(false)
  }
  function keep() {
    if (draft.trim() === value && value) {
      cancel()
      return
    }
    setTouched(true)
    if (error) {
      input.current?.focus()
      return
    }
    const name = draft.trim()
    if (name !== value) onChange(name)
    setEditing(false)
  }

  if (!editing) {
    return (
      <div className="group flex min-w-0 max-w-[min(32rem,55vw)] shrink-0 items-center gap-1.5">
        <h1 className="min-w-0 truncate font-display text-[24px] font-semibold tracking-tight">
          <button type="button" onClick={open} title={t('ivr.rename.click')}
            className={`max-w-full truncate rounded-md px-1 text-left hover:bg-tint/5 focus-visible:outline-2 focus-visible:outline-accent ${value ? '' : 'text-subtle'}`}>
            {value || t('ivr.untitled')}
          </button>
        </h1>
        <button type="button" onClick={open} aria-label={t('ivr.rename.button')} title={t('ivr.rename.button')}
          className="inline-flex size-8 shrink-0 items-center justify-center rounded-lg text-subtle opacity-70 transition hover:bg-tint/5 hover:text-ink group-hover:opacity-100">
          <Pencil className="size-4" aria-hidden />
        </button>
      </div>
    )
  }

  return (
    <div className="relative flex min-w-0 items-center gap-1.5">
      <input ref={input} value={draft} maxLength={IVR_NAME_MAX} autoFocus
        aria-label={t('ivr.rename.label')} aria-invalid={!!showError} aria-describedby={showError ? errId : undefined}
        placeholder={t('ivr.rename.placeholder')}
        onChange={(e) => { setDraft(e.target.value); setTouched(true) }}
        onKeyDown={(e) => {
          if (e.key === 'Enter') { e.preventDefault(); keep() }
          if (e.key === 'Escape') { e.preventDefault(); e.stopPropagation(); cancel() }
          e.stopPropagation() // keep canvas shortcuts (delete, copy, undo) away from the text
        }}
        className={`h-10 w-[min(26rem,60vw)] min-w-0 rounded-[10px] border bg-field px-3 font-display text-[20px] font-semibold tracking-tight text-ink outline-none focus:ring-2 ${showError ? 'border-danger focus:ring-danger/30' : 'border-accent/60 focus:ring-accent/30'}`} />
      <button type="button" onClick={keep} aria-label={t('ivr.rename.keep')} title={t('ivr.rename.keep')}
        className="inline-flex size-9 shrink-0 items-center justify-center rounded-[10px] border border-line text-ok hover:bg-ok/10">
        <Check className="size-4" aria-hidden />
      </button>
      <button type="button" onClick={cancel} aria-label={t('common.cancel')} title={t('common.cancel')}
        className="inline-flex size-9 shrink-0 items-center justify-center rounded-[10px] border border-line text-muted hover:bg-tint/5 hover:text-ink">
        <X className="size-4" aria-hidden />
      </button>
      {showError && (
        <p id={errId} role="alert" className="absolute left-0 top-full z-20 mt-1 whitespace-nowrap rounded-md bg-surface px-2 py-0.5 text-xs font-medium text-danger shadow-sm">
          {t(error)}
        </p>
      )}
    </div>
  )
}
