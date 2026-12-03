import { Suspense, lazy, useState } from 'react'
import { useOpenParam } from '../lib/tab'
import { useTranslation } from 'react-i18next'
import { GitBranch, Loader2, Pencil, Plus, TextCursorInput, Trash2 } from 'lucide-react'
import { Empty, Modal, Table, td, useApi } from '../components/kit'
import { DestinationLabel, IconButton, resetDestinations } from '../components/pbx'
import { Button, Card, ErrorMessage, Input, PageHeader } from '../components/ui'
import { api } from '../lib/api'
import type { IVR, Prompt } from '../lib/types'
import { blankIVR } from './ivr/flow'
import { IVR_NAME_MAX, ivrNameError } from './ivr/NameEditor'

// The canvas (React Flow) loads only when a menu is opened.
const FlowEditor = lazy(() => import('./ivr/FlowEditor').then((m) => ({ default: m.FlowEditor })))

export function IVRs() {
  const { t } = useTranslation()
  const list = useApi<IVR[]>('/pbx/ivrs')
  const prompts = useApi<Prompt[]>('/pbx/prompts')
  const [edit, setEdit] = useState<IVR | null>(null)
  const [rename, setRename] = useState<IVR | null>(null)
  useOpenParam(list.data, setEdit)
  async function remove(v: IVR) {
    if (!window.confirm(t('common.confirmDelete', { name: v.name }))) return
    await api('DELETE', `/pbx/ivrs/${v.id}`)
    resetDestinations()
    list.reload()
  }
  if (edit) {
    return (
      <Suspense fallback={<div className="flex justify-center py-20"><Loader2 className="size-6 animate-spin text-accent" aria-label={t('common.loading')} /></div>}>
        <FlowEditor value={edit} onClose={() => { setEdit(null); list.reload() }} onSaved={(v) => { setEdit(v); resetDestinations(); list.reload() }} />
      </Suspense>
    )
  }
  const promptName = (id: number) => prompts.data?.find((p) => p.id === id)?.name
  return (
    <>
      <PageHeader title={t('ivr.title')} subtitle={t('ivr.subtitle')}>
        <Button onClick={() => setEdit(blankIVR())}><Plus className="size-4" aria-hidden /> {t('ivr.add')}</Button>
      </PageHeader>
      <ErrorMessage error={list.error} />
      <Card>
        <Table head={[t('common.name'), t('ivr.prompt'), t('ivr.options'), t('ivr.noInput'), '']}
          empty={list.data?.length === 0 && <Empty icon={<GitBranch className="size-7" />} title={t('ivr.emptyTitle')} text={t('ivr.emptyText')} action={<Button onClick={() => setEdit(blankIVR())}>{t('ivr.add')}</Button>} />}>
          {list.data?.map((v) => (
            <tr key={v.id}>
              <td className={`${td} text-ink`}>
                <button type="button" onClick={() => setEdit(v)} className="text-left font-medium hover:text-accent hover:underline">{v.name}</button>
              </td>
              <td className={td}>{promptName(v.promptId) ?? <span className="text-subtle">{t('ivr.noPrompt')}</span>}</td>
              <td className={td}>
                <div className="flex flex-wrap gap-1">{v.options.map((o) => <span key={o.digit} className="inline-flex size-7 items-center justify-center rounded-md border border-accent/40 bg-accent/10 font-mono text-xs text-ink">{o.digit}</span>)}</div>
              </td>
              <td className={td}><DestinationLabel value={v.timeoutDestination} /></td>
              <td className={`${td} whitespace-nowrap text-right`}>
                <IconButton label={t('ivr.rename.button')} onClick={() => setRename(v)}><TextCursorInput className="size-4" aria-hidden /></IconButton>
                <IconButton label={t('common.edit')} onClick={() => setEdit(v)}><Pencil className="size-4" aria-hidden /></IconButton>
                <IconButton label={t('common.delete')} danger onClick={() => remove(v)}><Trash2 className="size-4" aria-hidden /></IconButton>
              </td>
            </tr>
          ))}
        </Table>
      </Card>
      {rename && <RenameIVR ivr={rename} others={(list.data ?? []).filter((x) => x.id !== rename.id).map((x) => x.name)}
        onClose={() => setRename(null)} onSaved={() => { setRename(null); resetDestinations(); list.reload() }} />}
    </>
  )
}

/** Renames a voice menu from the list, without opening the builder. */
function RenameIVR({ ivr, others, onClose, onSaved }: { ivr: IVR; others: string[]; onClose: () => void; onSaved: () => void }) {
  const { t } = useTranslation()
  const [name, setName] = useState(ivr.name)
  const [touched, setTouched] = useState(false)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<unknown>(null)
  const unchanged = name.trim() === ivr.name
  const problem = unchanged ? '' : ivrNameError(name, others)
  async function save() {
    setTouched(true)
    if (unchanged) return onClose()
    if (problem) return
    setBusy(true)
    setError(null)
    try {
      await api('PATCH', `/pbx/ivrs/${ivr.id}/name`, { name: name.trim() })
      onSaved()
    } catch (e) {
      setError(e)
    } finally {
      setBusy(false)
    }
  }
  return (
    <Modal title={t('ivr.rename.title')} subtitle={t('ivr.rename.subtitle')} onClose={onClose}
      footer={<><Button variant="ghost" onClick={onClose}>{t('common.cancel')}</Button><Button busy={busy} onClick={save} disabled={touched && !!problem}>{t('common.save')}</Button></>}>
      <form onSubmit={(e) => { e.preventDefault(); save() }}>
        <ErrorMessage error={error} />
        <Input name="name" label={t('common.name')} value={name} maxLength={IVR_NAME_MAX} autoFocus
          onChange={(e) => { setName(e.target.value); setTouched(true) }}
          aria-invalid={touched && problem ? true : undefined} className={touched && problem ? '!border-danger' : ''}
          hint={touched && problem ? <span role="alert" className="font-medium text-danger">{t(problem)}</span> : t('ivr.rename.hint')} />
      </form>
    </Modal>
  )
}
