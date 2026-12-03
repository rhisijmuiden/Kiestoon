import { useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Check, Copy, Crown, Eye, EyeOff, Headset, KeyRound, Mail, Pencil, Plus, Shield, ShieldCheck, ShieldPlus, Trash2, UserCog, UserRound, Wand2 } from 'lucide-react'
import { Badge, CopyField, Empty, Modal, Select, Table, Toggle, formatDate, td, useApi } from '../components/kit'
import { IconButton, Segmented } from '../components/pbx'
import { Alert, Button, Card, ErrorMessage, Input, PageHeader } from '../components/ui'
import { ApiError, api, roles, type Role, type User } from '../lib/api'
import { useSession } from '../lib/session'
import type { Extension, SsoProvider, WelcomeResult } from '../lib/types'
import { WelcomeNotice } from '../components/WelcomeNotice'
import { FieldErrorText, useFieldError } from '../components/fielderrors'
import { useCallerLanguage } from '../components/CallerLanguage'

type Form = { id: number; username: string; displayName: string; email: string; role: Role; extensionId: number | null; language: 'en' | 'nl'; enabled: boolean; password: string }

/** How a new account gets its first password. */
type SignIn = 'password' | 'invite' | 'sso'

/** What the admin needs to hand over after creating an account. */
type Created = { username: string; password?: string; welcome?: WelcomeResult }

const minPassword = 12

/** A random password of 16 characters without look-alikes (0/O, 1/l/I), with at least one digit and one symbol. */
function generatePassword(length = 16): string {
  const lower = 'abcdefghijkmnpqrstuvwxyz'
  const upper = 'ABCDEFGHJKLMNPQRSTUVWXYZ'
  const digits = '23456789'
  const symbols = '!#$%*+-=?@_'
  const all = lower + upper + digits + symbols
  const pick = (set: string) => {
    // Rejection sampling keeps every character equally likely.
    const limit = Math.floor(0x100000000 / set.length) * set.length
    const buf = new Uint32Array(1)
    do crypto.getRandomValues(buf)
    while (buf[0] >= limit)
    return set[buf[0] % set.length]
  }
  const chars = [pick(lower), pick(upper), pick(digits), pick(symbols)]
  while (chars.length < length) chars.push(pick(all))
  for (let i = chars.length - 1; i > 0; i--) {
    const j = Math.floor((crypto.getRandomValues(new Uint32Array(1))[0] / 0x100000000) * (i + 1))
    ;[chars[i], chars[j]] = [chars[j], chars[i]]
  }
  return chars.join('')
}

const roleTone = { superadmin: 'danger', admin: 'accent', reception: 'warn', user: 'muted' } as const

export function Users() {
  const { t, i18n } = useTranslation()
  const { state } = useSession()
  const me = state.kind === 'ready' ? state.me.user : undefined
  const list = useApi<User[]>('/users')
  const exts = useApi<Extension[]>('/pbx/extensions')
  const callerLang = useCallerLanguage()
  const sso = useApi<{ providers: SsoProvider[] }>('/sso/providers')
  const [edit, setEdit] = useState<Form | null>(null)
  const [error, setError] = useState<unknown>(null)
  const [notice, setNotice] = useState<WelcomeResult | null>(null)
  const [created, setCreated] = useState<Created | null>(null)
  async function sendWelcome(u: User) {
    if (!window.confirm(t('welcome.confirm', { email: u.email }))) return
    setError(null)
    setNotice(null)
    try {
      setNotice(await api<WelcomeResult>('POST', `/users/${u.id}/welcome`, {}))
    } catch (e) {
      setError(e)
    }
  }
  const extName = (id: number | null) => exts.data?.find((e) => e.id === id)
  const provName = (id: number) => sso.data?.providers.find((p) => p.id === id)?.name
  async function act(fn: () => Promise<unknown>) {
    setError(null)
    try {
      await fn()
      list.reload()
    } catch (e) {
      setError(e)
    }
  }
  const newForm = (role: Role): Form => ({ id: 0, username: '', displayName: '', email: '', role, extensionId: null,
    language: callerLang ?? (i18n.language === 'nl' ? 'nl' : 'en'), enabled: true, password: '' })
  const toForm = (u: User): Form => ({ id: u.id, username: u.username, displayName: u.displayName, email: u.email, role: u.role, extensionId: u.extensionId, language: u.language, enabled: u.enabled, password: '' })
  return (
    <>
      <PageHeader title={t('users.title')} subtitle={t('users.subtitle')}>
        <div className="flex flex-wrap gap-2">
          <Button variant="secondary" onClick={() => setEdit(newForm('admin'))}>
            <ShieldPlus className="size-4" aria-hidden /> {t('users.addAdmin')}
          </Button>
          <Button onClick={() => setEdit(newForm('user'))}>
            <Plus className="size-4" aria-hidden /> {t('users.add')}
          </Button>
        </div>
      </PageHeader>
      <ErrorMessage error={list.error || error} />
      {notice && <WelcomeNotice result={notice} />}
      {created && <CreatedNotice value={created} onClose={() => setCreated(null)} />}
      <Card>
        <Table head={[t('users.user'), t('users.role'), t('users.extension'), t('users.signIn'), t('users.lastLogin'), '']}
          empty={list.data?.length === 0 && <Empty icon={<UserCog className="size-7" />} title={t('users.emptyTitle')} />}>
          {list.data?.map((u) => {
            const e = extName(u.extensionId)
            return (
              <tr key={u.id} className={u.enabled ? '' : 'opacity-50'}>
                <td className={td}>
                  <div className="text-ink">{u.displayName} {u.id === me?.id && <span className="text-xs text-subtle">({t('users.you')})</span>}</div>
                  <div className="text-xs text-subtle">{u.username}{u.email && ` · ${u.email}`}</div>
                </td>
                <td className={td}><Badge tone={roleTone[u.role]}>{t(`roles.${u.role}`)}</Badge></td>
                <td className={td}>{e ? <span><span className="font-mono text-ink">{e.number}</span> <span className="text-xs text-subtle">{e.name}</span></span> : '–'}</td>
                <td className={td}>
                  <div className="flex flex-wrap gap-1">
                    {u.ssoProvider ? <Badge tone="accent">{provName(u.ssoProvider) ?? 'SSO'}</Badge> : <Badge>{t('users.password')}</Badge>}
                    {u.mfaEnabled && <Badge tone="ok"><ShieldCheck className="size-3" aria-hidden /> MFA</Badge>}
                  </div>
                </td>
                <td className={`${td} text-xs`}>{u.lastLoginAt ? formatDate(u.lastLoginAt, i18n.language) : t('users.never')}</td>
                <td className={`${td} whitespace-nowrap text-right`}>
                  {u.mfaEnabled && u.id !== me?.id && (
                    <IconButton label={t('users.resetMfa')} onClick={() => window.confirm(t('users.resetMfaConfirm', { name: u.displayName })) && act(() => api('POST', `/users/${u.id}/mfa-reset`))}>
                      <KeyRound className="size-4" aria-hidden />
                    </IconButton>
                  )}
                  {u.email && u.enabled && u.id !== me?.id && (
                    <IconButton label={t('welcome.resend')} onClick={() => sendWelcome(u)}><Mail className="size-4" aria-hidden /></IconButton>
                  )}
                  <IconButton label={t('common.edit')} onClick={() => setEdit(toForm(u))}><Pencil className="size-4" aria-hidden /></IconButton>
                  <IconButton label={t('common.delete')} danger disabled={u.id === me?.id}
                    onClick={() => window.confirm(t('common.confirmDelete', { name: u.displayName })) && act(() => api('DELETE', `/users/${u.id}`))}>
                    <Trash2 className="size-4" aria-hidden />
                  </IconButton>
                </td>
              </tr>
            )
          })}
        </Table>
      </Card>
      {edit && <UserForm value={edit} self={edit.id === me?.id} superadmin={me?.role === 'superadmin'} extensions={exts.data ?? []}
        sso={(sso.data?.providers.length ?? 0) > 0}
        onClose={() => setEdit(null)} onSaved={(c) => { setEdit(null); setNotice(null); setCreated(c); list.reload() }} />}
    </>
  )
}

/** Shown once after creating an account: the sign-in details to hand over, or how the welcome e-mail went. */
function CreatedNotice({ value, onClose }: { value: Created; onClose: () => void }) {
  const { t } = useTranslation()
  if (value.welcome) return <WelcomeNotice result={value.welcome} />
  if (!value.password) return <Alert tone="ok">{t('users.createdSso', { username: value.username })}</Alert>
  const address = window.location.origin
  return (
    <div className="card flex flex-col gap-3 border-ok/40 p-4">
      <Alert tone="ok">{t('users.created', { username: value.username })}</Alert>
      <div className="grid gap-3 sm:grid-cols-3">
        <CopyField label={t('users.signInAt')} value={address} />
        <CopyField label={t('users.username')} value={value.username} />
        <CopyField label={t('users.password')} value={value.password} secret />
      </div>
      <div className="flex flex-wrap items-center justify-between gap-2">
        <p className="text-xs text-subtle">{t('users.createdHint')}</p>
        <Button variant="ghost" onClick={onClose}>{t('common.close')}</Button>
      </div>
    </div>
  )
}

const roleIcons = { user: UserRound, reception: Headset, admin: Shield, superadmin: Crown } as const

/** The role as four cards, so picking an administrator is one click and each role says what it may do. */
function RolePicker({ value, onChange, superadmin, disabled }: { value: Role; onChange: (r: Role) => void; superadmin: boolean; disabled: boolean }) {
  const { t } = useTranslation()
  const ref = useRef<HTMLDivElement>(null)
  const err = useFieldError('role', t('users.role'), ref)
  const shown = roles.filter((r) => r !== 'superadmin' || superadmin || value === 'superadmin')
  return (
    <div className="flex flex-col gap-1.5">
      <span className={`text-sm font-medium ${err.message ? 'text-danger-ink' : 'text-ink-2'}`}>{t('users.role')}</span>
      <div ref={ref} tabIndex={-1} role="radiogroup" aria-label={t('users.role')} aria-invalid={err.message ? true : undefined}
        className={`grid gap-2 rounded-xl outline-none ${shown.length > 3 ? 'sm:grid-cols-2' : 'sm:grid-cols-3'} ${err.message ? 'ring-2 ring-danger/50' : ''}`}>
        {shown.map((r) => {
          const Icon = roleIcons[r]
          const on = value === r
          return (
            <button key={r} type="button" role="radio" aria-checked={on} disabled={disabled || (r === 'superadmin' && !superadmin)}
              onClick={() => { err.clear(); onChange(r) }}
              className={`flex items-start gap-3 rounded-xl border p-3 text-left transition disabled:cursor-not-allowed disabled:opacity-60 ${on ? 'border-accent/60 bg-accent/10 shadow-[inset_0_0_0_1px_rgb(34_211_238_/_0.25)]' : 'border-line bg-surface-2/50 hover:border-accent/30'}`}>
              <span className={`mt-0.5 inline-flex size-8 flex-none items-center justify-center rounded-lg ${on ? 'bg-accent/20 text-accent' : 'bg-tint/5 text-muted'}`}>
                <Icon className="size-4" aria-hidden />
              </span>
              <span className="flex flex-col">
                <span className={`text-sm font-medium ${on ? 'text-ink' : 'text-ink-2'}`}>{t(`roles.${r}`)}</span>
                <span className="text-xs text-subtle">{t(`roles.hints.${r}`)}</span>
              </span>
            </button>
          )
        })}
      </div>
      {err.message && <FieldErrorText id="role-err">{err.message}</FieldErrorText>}
    </div>
  )
}

/** A password field with show/hide, copy and "Generate password". */
function PasswordField({ label, value, onChange, hint, required }: { label: string; value: string; onChange: (v: string) => void; hint: string; required?: boolean }) {
  const { t } = useTranslation()
  const [shown, setShown] = useState(false)
  const [copied, setCopied] = useState(false)
  const short = value.length > 0 && value.length < minPassword
  const iconBtn = 'inline-flex size-11 flex-none items-center justify-center rounded-[10px] border border-line text-muted transition hover:bg-tint/5 hover:text-ink disabled:opacity-40'
  return (
    <div className="flex flex-col gap-2">
      <div className="flex items-end gap-2">
        <div className="min-w-0 flex-1">
          <Input name="password" label={label} type={shown ? 'text' : 'password'} value={value} onChange={(e) => onChange(e.target.value)}
            autoComplete="new-password" className="font-mono" required={required}
            hint={value ? (short ? t('users.passwordShort', { n: value.length, min: minPassword }) : t('users.passwordOk', { n: value.length })) : hint} />
        </div>
        <div className={`flex gap-2 ${value || hint ? 'mb-[22px]' : ''}`}>
          <button type="button" className={iconBtn} onClick={() => setShown(!shown)} aria-label={shown ? t('common.hide') : t('common.show')} title={shown ? t('common.hide') : t('common.show')}>
            {shown ? <EyeOff className="size-4" aria-hidden /> : <Eye className="size-4" aria-hidden />}
          </button>
          <button type="button" className={iconBtn} disabled={!value} aria-label={t('common.copy')} title={t('common.copy')}
            onClick={() => navigator.clipboard?.writeText(value).then(() => { setCopied(true); window.setTimeout(() => setCopied(false), 1500) })}>
            {copied ? <Check className="size-4 text-ok" aria-hidden /> : <Copy className="size-4" aria-hidden />}
          </button>
        </div>
      </div>
      <Button type="button" variant="secondary" className="w-max" onClick={() => { onChange(generatePassword()); setShown(true) }}>
        <Wand2 className="size-4" aria-hidden /> {t('users.generatePassword')}
      </Button>
    </div>
  )
}

function UserForm({ value, self, superadmin, sso, extensions, onClose, onSaved }: {
  value: Form; self: boolean; superadmin: boolean; sso: boolean; extensions: Extension[]; onClose: () => void; onSaved: (c: Created | null) => void
}) {
  const { t } = useTranslation()
  const [u, setU] = useState(value)
  const [signIn, setSignIn] = useState<SignIn>('password')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<unknown>(null)
  const set = <K extends keyof Form>(k: K, v: Form[K]) => setU((x) => ({ ...x, [k]: v }))
  const isNew = !u.id
  const admin = u.role === 'admin' || u.role === 'superadmin'

  /** Checks in the browser what the server would refuse anyway, so the right field turns red straight away. */
  function check(): ApiError | null {
    if (!u.username.trim()) return new ApiError(400, 'required', 'username')
    if (isNew && signIn === 'password' && !u.password) return new ApiError(400, 'password_required', 'password')
    if (u.password && u.password.length < minPassword) return new ApiError(400, 'weak_password', 'password')
    if (isNew && signIn === 'invite' && !u.email.trim()) return new ApiError(400, 'email_needed', 'email')
    return null
  }

  async function save() {
    setError(null)
    const bad = check()
    if (bad) {
      setError(bad)
      return
    }
    setBusy(true)
    try {
      const { id, ...rest } = u
      const body = { ...rest, password: isNew && signIn !== 'password' ? '' : rest.password }
      const saved = await api<User>(id ? 'PUT' : 'POST', id ? `/users/${id}` : '/users', body)
      if (!isNew) {
        onSaved(null)
        return
      }
      if (signIn === 'invite') {
        let welcome: WelcomeResult
        try {
          welcome = await api<WelcomeResult>('POST', `/users/${saved.id}/welcome`, {})
        } catch {
          welcome = { sent: false, created: true, username: saved.username, email: saved.email, error: 'mail_failed' }
        }
        onSaved({ username: saved.username, welcome })
        return
      }
      onSaved({ username: saved.username, password: signIn === 'password' ? body.password : undefined })
    } catch (e) {
      setError(e)
    } finally {
      setBusy(false)
    }
  }

  const signInOptions: { key: SignIn; label: string }[] = [
    { key: 'password', label: t('users.signInPassword') },
    { key: 'invite', label: t('users.signInInvite') },
    ...(sso ? [{ key: 'sso' as const, label: t('users.signInSso') }] : []),
  ]
  const title = u.id ? t('users.edit', { name: value.displayName }) : value.role === 'admin' ? t('users.addAdmin') : t('users.add')
  return (
    <Modal title={title} onClose={onClose} wide
      footer={<><Button variant="ghost" onClick={onClose}>{t('common.cancel')}</Button><Button busy={busy} onClick={save}>{isNew ? t('users.create') : t('common.save')}</Button></>}>
      <ErrorMessage error={error} />
      <RolePicker value={u.role} onChange={(r) => set('role', r)} superadmin={superadmin} disabled={self} />
      {self && <p className="-mt-2 text-xs text-subtle">{t('errors.cannot_change_self')}</p>}
      <div className="grid gap-4 sm:grid-cols-2">
        <Input name="username" label={t('users.username')} value={u.username} onChange={(e) => set('username', e.target.value.toLowerCase())} autoFocus autoComplete="off"
          hint={t('users.usernameHint')} />
        <Input name="displayName" label={t('users.displayName')} value={u.displayName} onChange={(e) => set('displayName', e.target.value)} />
      </div>
      <div className="grid gap-4 sm:grid-cols-2">
        <Input name="email" label={t('users.email')} type="email" value={u.email} onChange={(e) => set('email', e.target.value)} hint={t('users.emailHint')} />
        <Select name="language" label={t('account.language')} value={u.language} onChange={(e) => set('language', e.target.value as 'en' | 'nl')}>
          <option value="en">English</option>
          <option value="nl">Nederlands</option>
        </Select>
      </div>
      <Select name="extensionId" label={t('users.extension')} value={u.extensionId ?? 0} onChange={(e) => set('extensionId', Number(e.target.value) || null)} hint={t('users.extensionHint')}>
        <option value={0}>{t('users.noExtension')}</option>
        {extensions.map((e) => <option key={e.id} value={e.id}>{e.number} {e.name}</option>)}
      </Select>
      <div className="flex flex-col gap-3 border-t border-line pt-4">
        <h3 className="flex items-center gap-2 text-sm font-medium text-ink-2"><KeyRound className="size-4 text-accent" aria-hidden />{t('users.signInTitle')}</h3>
        {isNew && <Segmented value={signIn} onChange={(v) => { setSignIn(v); setError(null) }} options={signInOptions} />}
        {(!isNew || signIn === 'password') && (
          <PasswordField label={isNew ? t('users.password') : t('users.newPassword')} value={u.password} onChange={(v) => set('password', v)}
            hint={isNew ? t('users.passwordHint') : t('users.newPasswordHint')} required={isNew} />
        )}
        {isNew && signIn === 'invite' && <p className="rounded-xl border border-line bg-surface-2/60 p-3 text-sm text-muted">{t('users.signInInviteText')}</p>}
        {isNew && signIn === 'sso' && <p className="rounded-xl border border-line bg-surface-2/60 p-3 text-sm text-muted">{t('users.signInSsoText')}</p>}
        {admin && <p className="flex items-center gap-2 text-xs text-subtle"><ShieldCheck className="size-3.5 text-accent" aria-hidden />{t('users.adminMfa')}</p>}
      </div>
      <Toggle name="enabled" label={t('common.enabled')} hint={t('users.enabledHint')} checked={u.enabled} disabled={self} onChange={(v) => set('enabled', v)} />
    </Modal>
  )
}
