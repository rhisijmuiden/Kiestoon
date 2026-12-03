import { Fragment, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Check, Copy, ExternalLink, Eye, EyeOff, Network, ShieldAlert, Stethoscope } from 'lucide-react'
import { CopyField, SectionTitle, Table, Toggle, td, useApi } from '../components/kit'
import { Alert, Card, ErrorMessage, Input } from '../components/ui'
import { localDocsUrl, DOCS_URL } from '../components/help'
import type { ProvSettings } from '../lib/types'

/** URL-encodes a credential so it is safe in a URL and in every DHCP config syntax ($, quotes, backslash). */
const cred = (v: string) => encodeURIComponent(v).replace(/['()*!]/g, (c) => `%${c.charCodeAt(0).toString(16).toUpperCase()}`)

/** The provisioning address phones use, with the provisioning credentials in it. */
export function provBaseUrl(s: ProvSettings): string {
  const host = s.server || window.location.hostname
  const port = window.location.port || '8080'
  const auth = s.username ? `${cred(s.username)}:${cred(s.password)}@` : ''
  return `http://${auth}${host}${host.includes(':') ? '' : `:${port}`}/prov/`
}

export const gateways = ['mikrotik', 'windows', 'unifi', 'pfsense', 'opnsense', 'fortigate', 'draytek', 'fritzbox', 'linux'] as const
export type Gateway = (typeof gateways)[number]
const gatewayNames: Record<Gateway, string> = {
  mikrotik: 'MikroTik', windows: 'Windows Server', unifi: 'UniFi', pfsense: 'pfSense', opnsense: 'OPNsense',
  fortigate: 'FortiGate', draytek: 'DrayTek', fritzbox: 'FRITZ!Box', linux: 'Linux / dnsmasq',
}

type Opt = { code: number; name: string; value: string; why: string }

/** Splits "a.b.c.d/nn" into network address and prefix; falls back to an example. */
function subnetParts(v: string): { net: string; prefix: string } {
  const m = v.trim().match(/^(\d{1,3}(?:\.\d{1,3}){3})(?:\/(\d{1,2}))?$/)
  return m ? { net: m[1], prefix: m[2] ?? '24' } : { net: '192.168.1.0', prefix: '24' }
}

/** Renders **bold** and `code` in a translated step. */
function Rich({ text }: { text: string }) {
  const parts = text.split(/(\*\*[^*]+\*\*|`[^`]+`)/g)
  return <>{parts.map((p, i) => p.startsWith('**') ? <strong key={i} className="font-medium text-ink">{p.slice(2, -2)}</strong>
    : p.startsWith('`') ? <code key={i} className="rounded bg-field px-1 py-0.5 font-mono text-[12px] text-ink">{p.slice(1, -1)}</code>
      : <Fragment key={i}>{p}</Fragment>)}</>
}

/** A copyable block of commands or config; secrets are hidden until shown. */
function CodeBlock({ title, code, secrets }: { title: string; code: string; secrets: string[] }) {
  const { t } = useTranslation()
  const [shown, setShown] = useState(false)
  const [copied, setCopied] = useState(false)
  let view = code
  if (!shown) for (const s of secrets) if (s) view = view.split(s).join('••••••••')
  return (
    <div className="overflow-hidden rounded-xl border border-line bg-field">
      <div className="flex items-center justify-between gap-2 border-b border-line px-3 py-1.5">
        <span className="text-xs text-muted">{title}</span>
        <div className="flex items-center">
          {secrets.some(Boolean) && (
            <button type="button" onClick={() => setShown(!shown)} aria-label={shown ? t('common.hide') : t('common.show')} className="inline-flex size-8 items-center justify-center text-muted hover:text-ink">
              {shown ? <EyeOff className="size-4" aria-hidden /> : <Eye className="size-4" aria-hidden />}
            </button>
          )}
          <button type="button" aria-label={t('common.copy')} className="inline-flex size-8 items-center justify-center text-muted hover:text-ink"
            onClick={() => navigator.clipboard?.writeText(code).then(() => { setCopied(true); window.setTimeout(() => setCopied(false), 1500) })}>
            {copied ? <Check className="size-4 text-ok" aria-hidden /> : <Copy className="size-4" aria-hidden />}
          </button>
        </div>
      </div>
      <pre className="overflow-x-auto p-3 font-mono text-[12.5px] leading-relaxed text-ink-2">{view}</pre>
    </div>
  )
}

/** Config snippets per gateway, built from the options to send. */
function snippets(gw: Gateway, opts: Opt[], subnet: string): { title: string; code: string }[] {
  const { net, prefix } = subnetParts(subnet)
  const custom = opts.filter((o) => o.code !== 66)
  switch (gw) {
    case 'mikrotik':
      return [{
        title: 'RouterOS 7 – Terminal',
        code: [
          '/ip dhcp-server option',
          ...opts.map((o) => `add name=kiestoon-${o.code} code=${o.code} value="'${o.value}'"`),
          '/ip dhcp-server option sets',
          `add name=kiestoon options=${opts.map((o) => `kiestoon-${o.code}`).join(',')}`,
          '/ip dhcp-server network',
          `set [find address="${net}/${prefix}"] dhcp-option-set=kiestoon`,
        ].join('\n'),
      }]
    case 'windows':
      return [{
        title: 'PowerShell (DHCP Server)',
        code: [
          ...custom.map((o) => `Add-DhcpServerv4OptionDefinition -OptionId ${o.code} -Name "${o.name}" -Type String`),
          ...opts.map((o) => `Set-DhcpServerv4OptionValue -ScopeId ${net} -OptionId ${o.code} -Value "${o.value}"`),
          `Get-DhcpServerv4OptionValue -ScopeId ${net}`,
        ].join('\n'),
      }]
    case 'fortigate':
      return [{
        title: 'FortiOS CLI',
        code: [
          'config system dhcp server',
          '    edit <id>          # show system dhcp server',
          '        config options',
          ...opts.flatMap((o) => ['            edit 0', `                set code ${o.code}`, '                set type string', `                set value "${o.value}"`, '            next']),
          '        end',
          '    next',
          'end',
        ].join('\n'),
      }]
    case 'linux':
      return [
        {
          title: 'dnsmasq (Pi-hole, OpenWrt) – /etc/dnsmasq.d/kiestoon.conf',
          code: opts.map((o) => `dhcp-option=${o.code},"${o.value}"`).join('\n'),
        },
        {
          title: 'OpenWrt – uci',
          code: [...opts.map((o) => `uci add_list dhcp.lan.dhcp_option='${o.code},${o.value}'`), 'uci commit dhcp', 'service dnsmasq restart'].join('\n'),
        },
        {
          title: 'ISC dhcpd – /etc/dhcp/dhcpd.conf',
          code: [
            ...custom.map((o) => `option kiestoon-${o.code} code ${o.code} = text;`),
            `subnet ${net} netmask ${maskOf(prefix)} {`,
            '  # ...',
            ...opts.map((o) => o.code === 66 ? `  option tftp-server-name "${o.value}";` : `  option kiestoon-${o.code} "${o.value}";`),
            '}',
          ].join('\n'),
        },
        {
          title: 'Kea – kea-dhcp4.conf',
          code: JSON.stringify({
            ...(custom.length ? { 'option-def': custom.map((o) => ({ name: `kiestoon-${o.code}`, code: o.code, type: 'string' })) } : {}),
            'option-data': opts.map((o) => o.code === 66 ? { name: 'tftp-server-name', data: o.value } : { name: `kiestoon-${o.code}`, data: o.value }),
          }, null, 2),
        },
      ]
    default:
      return []
  }
}

function maskOf(prefix: string): string {
  const n = Math.min(32, Math.max(0, Number(prefix) || 24))
  const m = n === 0 ? 0 : (0xffffffff << (32 - n)) >>> 0
  return [24, 16, 8, 0].map((s) => (m >>> s) & 255).join('.')
}

/** Step-by-step guides to hand out the provisioning address with DHCP, on the most used routers and servers. */
export function DhcpGuidePanel() {
  const { t, i18n } = useTranslation()
  const s = useApi<ProvSettings>('/provisioning/settings')
  const [gw, setGw] = useState<Gateway>('mikrotik')
  const [poly, setPoly] = useState(true)
  const [gigaset, setGigaset] = useState(false)
  const [snom, setSnom] = useState(false)
  const [subnet, setSubnet] = useState('192.168.1.0/24')
  if (!s.data) return <ErrorMessage error={s.error} />
  const base = provBaseUrl(s.data)
  const secrets = [s.data.password ? cred(s.data.password) : '']
  const opts: Opt[] = [
    { code: 66, name: 'Boot Server Host Name', value: snom ? `${base}snom{model}.htm` : base, why: snom ? t('dhcp.why66Snom') : t('dhcp.why66') },
    ...(poly ? [{ code: 160, name: 'Provisioning URL', value: base, why: t('dhcp.why160') }] : []),
    ...(gigaset ? [{ code: 114, name: 'Gigaset provisioning', value: `${base}gigaset/`, why: t('dhcp.why114') }] : []),
  ]
  const steps = (key: string) => {
    const v = t(`dhcp.gw.${gw}.${key}`, { returnObjects: true }) as unknown
    return Array.isArray(v) ? (v as string[]) : []
  }
  const code = snippets(gw, opts, subnet)
  const num = (i: number) => <span className="flex size-6 flex-none items-center justify-center rounded-full bg-accent/15 font-mono text-xs text-accent">{i}</span>
  const list = (items: string[], vars: Record<string, string>) => (
    <ol className="flex flex-col gap-2.5">
      {items.map((x, i) => (
        <li key={i} className="flex gap-3 text-sm text-ink-2">{num(i + 1)}<span className="pt-0.5"><Rich text={Object.entries(vars).reduce((a, [k, v]) => a.split(`{${k}}`).join(v), x)} /></span></li>
      ))}
    </ol>
  )
  const vars = { codes: opts.map((o) => o.code).join(', '), net: subnetParts(subnet).net, subnet }
  return (
    <>
      <Card>
        <SectionTitle><span className="inline-flex items-center gap-2"><Network className="size-5 text-accent" aria-hidden />{t('dhcp.title')}</span></SectionTitle>
        <p className="mb-4 max-w-3xl text-sm text-muted">{t('dhcp.intro')}</p>
        {!s.data.enabled && <div className="mb-4"><Alert tone="warn">{t('dhcp.provOff')}</Alert></div>}
        <div className="mb-4 grid gap-3 lg:grid-cols-3">
          <Toggle label={t('dhcp.hasPoly')} hint={t('dhcp.hasPolyHint')} checked={poly} onChange={setPoly} />
          <Toggle label={t('dhcp.hasGigaset')} hint={t('dhcp.hasGigasetHint')} checked={gigaset} onChange={setGigaset} />
          <Toggle label={t('dhcp.onlySnom')} hint={t('dhcp.onlySnomHint')} checked={snom} onChange={setSnom} />
        </div>
        <Table head={[t('dhcp.option'), t('dhcp.optionFor'), t('dhcp.value')]}>
          {opts.map((o) => (
            <tr key={o.code}>
              <td className={`${td} whitespace-nowrap font-mono text-ink`}>{o.code}</td>
              <td className={`${td} max-w-[280px] text-xs`}>{o.why}</td>
              <td className={`${td} min-w-[280px]`}><CopyField label={t('dhcp.typeText')} value={o.value} secret /></td>
            </tr>
          ))}
        </Table>
      </Card>

      <Card>
        <SectionTitle>{t('dhcp.pickTitle')}</SectionTitle>
        <div role="radiogroup" aria-label={t('dhcp.pickTitle')} className="mb-5 flex flex-wrap gap-2">
          {gateways.map((g) => (
            <button key={g} type="button" role="radio" aria-checked={gw === g} onClick={() => setGw(g)}
              className={`min-h-11 whitespace-nowrap rounded-xl border px-4 text-sm transition ${gw === g ? 'border-accent/50 bg-accent/15 text-ink shadow-[inset_0_0_0_1px_rgb(34_211_238_/_0.35)]' : 'border-line bg-surface-2/60 text-muted hover:text-ink'}`}>
              {gatewayNames[g]}
            </button>
          ))}
        </div>
        <div className="grid gap-6 xl:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]">
          <div className="flex flex-col gap-4">
            <p className="text-sm text-muted"><Rich text={t(`dhcp.gw.${gw}.intro`)} /></p>
            {list(steps('steps'), vars)}
            {steps('notes').length > 0 && (
              <ul className="flex list-disc flex-col gap-1.5 pl-5 text-xs text-subtle">
                {steps('notes').map((n, i) => <li key={i}><Rich text={n} /></li>)}
              </ul>
            )}
          </div>
          <div className="flex flex-col gap-3">
            {code.length > 0 && ['mikrotik', 'windows', 'linux'].includes(gw) && (
              <Input label={t('dhcp.subnet')} value={subnet} onChange={(e) => setSubnet(e.target.value)} hint={t('dhcp.subnetHint')} className="font-mono" />
            )}
            {code.map((c) => <CodeBlock key={c.title} title={c.title} code={c.code} secrets={secrets} />)}
            {code.length === 0 && (
              <div className="flex flex-col gap-3">
                {opts.map((o) => <CopyField key={o.code} label={t('dhcp.valueFor', { code: o.code })} value={o.value} secret />)}
              </div>
            )}
          </div>
        </div>
      </Card>

      <Card>
        <SectionTitle><span className="inline-flex items-center gap-2"><Stethoscope className="size-5 text-accent" aria-hidden />{t('dhcp.checkTitle')}</span></SectionTitle>
        {list(t('dhcp.check', { returnObjects: true }) as string[], vars)}
        <div className="mt-4 flex items-start gap-3 rounded-xl border border-warn/40 bg-warn/10 p-3 text-sm text-warn-ink">
          <ShieldAlert className="mt-0.5 size-4 flex-none" aria-hidden /><span>{t('dhcp.security')}</span>
        </div>
        <a href={localDocsUrl(`${DOCS_URL}dhcp/`, i18n.language)} target="_blank" rel="noreferrer" className="mt-4 inline-flex items-center gap-1.5 text-sm text-accent hover:underline">
          {t('dhcp.docs')} <ExternalLink className="size-3.5" aria-hidden />
        </a>
      </Card>
    </>
  )
}
