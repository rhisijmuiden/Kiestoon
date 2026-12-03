import {
  Bot, Sparkles, FileChartColumn,
  Activity, Archive, Import, FileText, Gauge, Building2, Network, ServerCog, Sun, AudioLines, AudioWaveform, BookUser, Globe, Monitor, MonitorPlay, Plug, Printer, Clock, Disc3, GitBranch, Headset, History, KeyRound, LayoutGrid, ListOrdered, Mail, MonitorSmartphone,
  MessagesSquare, Phone, Presentation, ScrollText, Settings, Shield, ShieldAlert, Siren, Smartphone, TabletSmartphone, User, UserCog, UsersRound, Voicemail, Waypoints,
  type LucideIcon,
} from 'lucide-react'
import { roleRank, type Role } from '../lib/api'

/** A tab inside a page that search can open directly (?tab=key). label is an i18n key. */
export type NavTab = { tab: string; label: string; min?: Role }

/**
 * min is the lowest role that sees the item (default admin), max the highest. portal items need a linked extension.
 * keywords are extra i18n keys (or plain words) that search matches, e.g. sections inside a page.
 */
export type NavItem = { key: string; path: string; icon: LucideIcon; phase?: number; min?: Role; max?: Role; portal?: boolean; tabs?: NavTab[]; keywords?: string[] }

/** workspace groups show in "My workspace", the others in "Admin". */
export type NavGroup = { key?: string; workspace?: boolean; items: NavItem[] }

export const nav: NavGroup[] = [
  { items: [{ key: 'dashboard', path: '/', icon: LayoutGrid, min: 'reception' }] },
  {
    key: 'workspace',
    workspace: true,
    items: [
      { key: 'myPhone', path: '/me', icon: Phone, min: 'user', portal: true },
      { key: 'voicemail', path: '/me/voicemail', icon: Voicemail, min: 'user', portal: true },
      { key: 'myCalls', path: '/me/calls', icon: History, min: 'user', portal: true },
      { key: 'myQueues', path: '/me/queues', icon: Headset, min: 'user', portal: true },
      { key: 'colleagues', path: '/me/colleagues', icon: UsersRound, min: 'user', portal: true },
      { key: 'myOnCall', path: '/me/oncall', icon: Siren, min: 'user' },
      { key: 'devices', path: '/me/devices', icon: MonitorSmartphone, min: 'user', portal: true },
      { key: 'myAssistants', path: '/me/assistants', icon: Bot, min: 'user', max: 'reception' },
      { key: 'phonebook', path: '/phonebook', icon: BookUser, min: 'user' },
    ],
  },
  {
    key: 'monitor',
    items: [
      { key: 'switchboard', path: '/reception', icon: Activity, min: 'reception' },
      { key: 'wallboard', path: '/wallboard', icon: MonitorPlay, min: 'reception' },
      { key: 'history', path: '/history', icon: ScrollText, min: 'reception' },
      { key: 'reports', path: '/reports', icon: FileChartColumn },
      { key: 'recordings', path: '/recordings', icon: Disc3, min: 'reception' },
      { key: 'quality', path: '/quality', icon: Gauge, keywords: ['MOS', 'jitter'] },
    ],
  },
  {
    key: 'callFlow',
    items: [
      { key: 'ivr', path: '/ivr', icon: GitBranch, keywords: ['IVR'] },
      { key: 'queues', path: '/queues', icon: ListOrdered },
      { key: 'ringGroups', path: '/ring-groups', icon: UsersRound, keywords: ['paging', 'intercom', 'omroepen'] },
      { key: 'timeConditions', path: '/time-conditions', icon: Clock, tabs: [{ tab: 'holidays', label: 'timeConditions.holidays' }], keywords: ['time conditions', 'tijdcondities'] },
      { key: 'onCall', path: '/on-call', icon: Siren, tabs: [{ tab: 'schedule', label: 'onCall.tabs.schedule' }, { tab: 'escalation', label: 'onCall.tabs.escalation' }, { tab: 'changes', label: 'onCall.tabs.changes' }] },
      { key: 'conferences', path: '/conferences', icon: Presentation },
      { key: 'prompts', path: '/prompts', icon: AudioLines },
      { key: 'speech', path: '/speech', icon: AudioWaveform, keywords: ['ElevenLabs', 'Piper', 'Whisper', 'TTS'] },
    ],
  },
  {
    key: 'people',
    items: [
      { key: 'users', path: '/users', icon: UserCog },
      { key: 'sso', path: '/sso', icon: KeyRound, keywords: ['OIDC', 'Entra', 'Azure'] },
      { key: 'extensions', path: '/extensions', icon: User, tabs: [{ tab: 'groups', label: 'extGroups.tab' }] },
      {
        key: 'phones', path: '/phones', icon: Smartphone, keywords: ['Yealink', 'provisioning'],
        tabs: [{ tab: 'templates', label: 'keys.tabTemplates' }, { tab: 'firmware', label: 'phones.tabFirmware' }, { tab: 'dhcp', label: 'dhcp.tab' }, { tab: 'ztp', label: 'phones.tabZtp' }, { tab: 'ringtones', label: 'ringtones.tab' }],
      },
      { key: 'mobileApp', path: '/mobile-app', icon: TabletSmartphone },
      { key: 'windowsSoftphone', path: '/softphone', icon: Monitor },
    ],
  },
  {
    key: 'connections',
    items: [
      { key: 'trunks', path: '/trunks', icon: Waypoints, tabs: [{ tab: 'inbound', label: 'trunks.tabInbound' }, { tab: 'outbound', label: 'trunks.tabOutbound' }], keywords: ['SIP', 'DID'] },
      { key: 'teams', path: '/teams', icon: MessagesSquare, tabs: [{ tab: 'users', label: 'teams.tabUsers' }, { tab: 'setup', label: 'teams.tabSetup' }] },
      { key: 'fax', path: '/fax', icon: Printer, min: 'reception' },
      { key: 'sites', path: '/sites', icon: Building2 },
      { key: 'federation', path: '/federation', icon: Network },
      { key: 'sunRoutes', path: '/follow-the-sun', icon: Sun },
    ],
  },
  {
    key: 'integrationsAi',
    items: [
      { key: 'integrations', path: '/integrations', icon: Plug, tabs: [{ tab: 'crm', label: 'integrations.crm' }, { tab: 'tokens', label: 'integrations.tokens' }, { tab: 'webhooks', label: 'integrations.webhooks' }] },
      { key: 'mcp', path: '/mcp-server', icon: Bot, keywords: ['MCP', 'Claude', 'ChatGPT'] },
      { key: 'ai', path: '/ai', icon: Sparkles },
    ],
  },
  {
    key: 'security',
    items: [
      { key: 'firewall', path: '/firewall', icon: Shield },
      { key: 'internet', path: '/internet', icon: Globe, keywords: ["Let's Encrypt", 'Caddy'] },
      { key: 'features', path: '/features', icon: ShieldAlert, keywords: ['parking', 'parkeren'] },
      { key: 'audit', path: '/audit', icon: ScrollText },
    ],
  },
  {
    key: 'system',
    items: [
      { key: 'settings', path: '/settings', icon: Settings, keywords: ['settings.emergency', 'settings.network', 'settings.changePlan', 'callerLanguage.title'] },
      { key: 'mail', path: '/mail', icon: Mail, keywords: ['SMTP'] },
      { key: 'backups', path: '/backups', icon: Archive, keywords: ['restore', 'FTP', 'SFTP'] },
      { key: 'cluster', path: '/cluster', icon: ServerCog },
      { key: 'import', path: '/import', icon: Import, keywords: ['3CX', 'FreePBX', 'UniFi Talk'] },
      { key: 'logs', path: '/logs', icon: FileText },
    ],
  },
]

export const allItems = nav.flatMap((g) => g.items)

export function visible(item: NavItem, role: Role | undefined, hasExtension: boolean) {
  return roleRank(role) >= roleRank(item.min ?? 'admin') && (!item.max || roleRank(role) <= roleRank(item.max)) && (!item.portal || hasExtension)
}

/** True when the path belongs to a "My workspace" page. */
export function isWorkspacePath(path: string) {
  return nav.some((g) => g.workspace && g.items.some((i) => (i.path === '/me' ? path === '/me' : path === i.path || path.startsWith(i.path + '/'))))
}
