import type { Role } from './api'

export type Extension = {
  id: number
  number: string
  name: string
  email: string
  sipSecret?: string
  transport: 'udp' | 'tcp' | 'tls'
  srtp: boolean
  maxContacts: number
  outboundCallerId: string
  ringSeconds: number
  voicemail: boolean
  voicemailPin?: string
  voicemailEmail: boolean
  voicemailDelete: boolean
  enabled: boolean
  features: Features
  recordMode: 'off' | 'ondemand' | 'always'
  pickupGroup: string
  outboundClass: 'internal' | 'national' | 'international'
  allowPremium: boolean
  webrtc: boolean
  /** Extension group (0: none). */
  groupId?: number
}

/** Settings an extension group enforces on its members; a missing key stays per extension. */
export type GroupSettings = {
  voicemail?: boolean; voicemailEmail?: boolean; voicemailDelete?: boolean; ringSeconds?: number
  recordMode?: Extension['recordMode']; pickupGroup?: string; outboundClass?: Extension['outboundClass']
  allowPremium?: boolean; webrtc?: boolean; maxContacts?: number
}
export type ExtensionGroup = { id: number; name: string; callerId: string; settings: GroupSettings; keyTemplateIds: number[]; members: number[] }

export type Trunk = {
  id: number
  name: string
  provider: string
  authMode: 'register' | 'ip'
  host: string
  port: number
  transport: 'udp' | 'tcp' | 'tls'
  username: string
  authUsername: string
  secret?: string
  secretSet: boolean
  fromDomain: string
  fromUser: string
  matchIps: string
  didSource: 'ruri' | 'to'
  codecs: string
  maxChannels: number
  callerId: string
  srtp: boolean
  t38: boolean
  enabled: boolean
  /** Phone numbers (DIDs) the trunk carries. */
  numbers: string[]
}

export type TrunkWatchSettings = { alert: boolean; email: string; minutes: number; recover: boolean; /** Where alerts go now; empty: nowhere. */ recipient: string }

/** A trunk number with the inbound route that answers it. */
export type NumberInfo = {
  number: string
  trunkId: number
  trunkName: string
  routeId?: number
  routeName?: string
  destinationType?: string
  destination?: string
}

export type TrunkPreset = {
  id: string; name: string; authMode: 'register' | 'ip'; host: string; port: number; transport: 'udp' | 'tcp' | 'tls'
  didSource: 'ruri' | 'to'; codecs: string; matchIps: string; note: string; guide: string; docsUrl?: string
}

export type InboundRoute = {
  id: number; name: string; did: string; destinationType: DestType; destination: string; cidPrefix: string; enabled: boolean
}

export type DialPattern = { prefix: string; match: string; prepend: string }
export type OutboundRoute = { id: number; name: string; position: number; patterns: DialPattern[]; trunkIds: number[]; callerId: string; groupIds: number[]; enabled: boolean }

export type PbxSettings = {
  digits: number
  countryCode: string
  emergencyCallerId: string
  emergencyTrunkIds: number[]
  externalAddress: string
  localNets: string[]
  sipPort: number
  tlsPort: number
  rtpStart: number
  rtpEnd: number
  codecs: string
  language: 'en' | 'nl'
  nationalCallerId: boolean
  timezone: string
}

export type Range = { purpose: string; from: string; to: string }
export type NumberPlan = { digits: number; ranges: Range[] }

export type PbxStatus = { connected: boolean; version: string; lastApply: string; lastError: string; restartNeeded: boolean }

export type LiveCall = { id: string; from: string; fromName: string; to: string; direction: string; state: string; duration: number; legs?: LiveLeg[] }
export type LiveContact = { endpoint: string; uri: string; status: string; rttMs: number; userAgent: string }
export type Live = {
  connected: boolean
  calls: LiveCall[]
  contacts: LiveContact[]
  trunks: { id: number; name: string; mode: string; status: string; /** End of the pause of a trunk that is recovering. */ until?: string }[]
  extensions: number
  registered: number
  stats: { today: number; answered: number; missed: number; inbound: number; outbound: number }
  quality?: { calls: Record<string, number>; alerts: QualityAlert[]; limits: QualityLimits }
}

export type Cdr = {
  id: number; uniqueId: string; linkedId: string; start: string; answer: string; end: string; duration: number; billsec: number; src: string; dst: string; clid: string
  srcChannel: string; dstChannel: string; disposition: string; direction: string; trunk: string
}

export type MailSettings = {
  enabled: boolean; host: string; port: number; security: 'tls' | 'starttls' | 'none'
  auth: 'none' | 'password' | 'oauth2_m365' | 'oauth2_google'; username: string; password?: string; passwordSet: boolean
  fromAddress: string; fromName: string; tenantId: string; clientId: string; clientSecret?: string; clientSecretSet: boolean
  refreshToken?: string; refreshTokenSet: boolean; skipVerify: boolean; notifyAddress: string
}
export type MailLog = { id: number; at: string; recipient: string; subject: string; kind: string; ok: boolean; error: string }

export type TrustedNetwork = { cidr: string; description: string }
export type TrustedNetworks = { enabled: boolean; networks: TrustedNetwork[]; roles: Role[] }
export type TrustedNetworksData = { settings: TrustedNetworks; clientIp: string; public: string[]; clientNetwork: string }

export type FirewallConfig = {
  enabled: boolean; sipWhitelist: string[]; allowPrivateSip: boolean; sipOpen: boolean; adminNetworks: string[]
  fail2banEnabled: boolean; banMinutes: number; findMinutes: number; maxRetry: number; ignoreIps: string[]
  geoMode: 'off' | 'allow' | 'block' | ''; geoCountries: string[]; geoPortal: boolean
}
export type FirewallStatus = { active: boolean; pending: boolean; secondsLeft: number; ruleset: string; rolledBack: boolean }
export type Ban = { jail: string; ip: string }

export type BackupTarget = {
  id: number; name: string; kind: 'ftp' | 'ftps' | 'sftp' | 'scp' | 'onedrive' | 's3' | 'webdav' | 'smb'; host: string; port: number; username: string
  password?: string; passwordSet: boolean; privateKey?: string; keySet: boolean; path: string; implicitTls: boolean
  repoPassword?: string; enabled: boolean; onedrive?: OneDrive
  /** s3: provider and region; webdav: vendor; smb: Windows domain; plain: http instead of https. */
  provider?: string; region?: string; domain?: string; plain?: boolean
  /** sftp/scp: SHA256 fingerprint of the trusted SSH host key (learned on first use). */
  hostKeyFingerprint?: string
}
export type OneDrive = {
  tenant: string; clientId: string; clientSecret?: string; secretSet?: boolean; connected?: boolean; driveType?: string; account?: string
}
export type BackupRun = {
  id: number; target: string; kind: string; trigger: string; startedAt: string; finishedAt: string; state: string
  message: string; snapshotId: string; bytesAdded: number; files: number
}
export type Snapshot = { id: string; shortId: string; time: string; hostname: string; tags: string[] }
export type Schedule = { enabled: boolean; time: string; fullWeekday: number; retention: { daily: number; weekly: number; monthly: number } }

export type ProvSettings = { enabled: boolean; username: string; password: string; server: string; adminPasswordMode: 'perPhone' | 'shared'; adminPassword: string; ntpServer: string; language: 'system' | 'en' | 'nl' }
export type PhoneModel = { vendor: 'yealink' | 'snom' | 'grandstream' | 'fanvil' | 'gigaset' | 'poly' | 'htek' | 'akuvox' | 'cisco'; id: string; name: string; keys: number; lines?: number; perPage?: number }
export type KeyType = 'none' | 'line' | 'blf' | 'speed' | 'park' | 'parkslot' | 'intercom' | 'dnd' | 'voicemail' | 'forward'
export type PhoneKey = { type: KeyType; value: string; label: string }
export type PhoneModule = { type: string; keys: PhoneKey[] }
export type ModuleType = { vendor: PhoneModel['vendor']; id: string; name: string; keys: number; perPage: number; max: number; models: string[] }
export type IntercomOptions = { allow: boolean; mute: boolean; tone: boolean; barge: boolean }
export type HotdeskOptions = { enabled: boolean; autoLogout: boolean }
export type KeyTemplate = { id: number; name: string; vendor: PhoneModel['vendor']; model: string; keys: PhoneKey[]; modules: PhoneModule[] }
export type Phone = {
  id: number; mac: string; vendor: PhoneModel['vendor']; model: string; extensionId: number | null; label: string
  keys: PhoneKey[]; lines: number[]; lastSeenAt: string; lastIp: string; userAgent: string
  ztpState?: '' | 'registered' | 'error' | 'elsewhere'; ztpError?: string; ztpAt?: string
  modules?: PhoneModule[]; options?: { intercom: IntercomOptions; hotdesk?: HotdeskOptions }
  hotdeskExtensionId?: number | null; hotdeskAt?: string
}

// ---- phase 2: business features ---------------------------------------------

export type DestType = 'extension' | 'voicemail' | 'ringgroup' | 'queue' | 'ivr' | 'timecondition' | 'conference' | 'oncall' | 'fax' | 'external' | 'hangup' | 'remote' | 'followsun'
export type Destination = { type: DestType | ''; target: string }
export type DestOption = { type: DestType; target: string; label: string }
export type Destinations = { types: DestType[]; options: DestOption[] }

export type FollowMe = { enabled: boolean; numbers: string[]; delay: number; confirm: boolean }
export type Features = {
  dnd: boolean; forwardAlways: string; forwardBusy: string; forwardNoAnswer: string; followMe: FollowMe
  scheduleId: number; closedForward: string
}
export const blankFeatures: Features = {
  dnd: false, forwardAlways: '', forwardBusy: '', forwardNoAnswer: '', followMe: { enabled: false, numbers: [], delay: 0, confirm: false },
  scheduleId: 0, closedForward: '',
}

export type RingGroup = {
  id: number; number: string; name: string; strategy: 'simultaneous' | 'sequential' | 'rotating' | 'paging'; ringSeconds: number
  members: string[]; cidPrefix: string; skipBusy: boolean; failover: Destination; enabled: boolean
}
export type QueueMember = { extensionId: number; number: string; name: string; penalty: number; dynamic: boolean; loggedIn: boolean; paused: boolean }
export type Queue = {
  id: number; number: string; name: string; strategy: string; music: string; announcePosition: boolean; announceFrequency: number
  agentTimeout: number; retry: number; wrapup: number; maxWait: number; maxCallers: number; joinEmpty: boolean; record: boolean
  cidPrefix: string; greetingPrompt: number; overflow: Destination; enabled: boolean; members: QueueMember[]
  remoteMembers?: RemoteMember[]
  options: QueueOptions
}
export type CallbackOptions = { enabled: boolean; offerEvery: number; retries: number; retryDelay: number; expire: number; callerId: string }
export type SLAOptions = { target: number; norm: number; maxWaiting: number; maxWait: number; maxAbandoned: number }
export type ExternalMember = { name: string; number: string; penalty: number; active: boolean }
export type QueueOptions = { supervision: boolean; callback: CallbackOptions; sla?: SLAOptions; language?: 'en' | 'nl'; external?: ExternalMember[] }
export type SLAKind = 'waiting' | 'wait' | 'level' | 'abandoned'
export type SLAAlert = { queueId: number; queue: string; kind: SLAKind; value: number; limit: number; since: string }
export type CallbackStatus = 'scheduled' | 'waiting' | 'calling' | 'done' | 'failed' | 'cancelled'
export type QueueCallback = {
  id: number; queueId: number; number: string; name: string; position: number; status: CallbackStatus; attempts: number
  agent: string; note: string; nextAt: string; createdAt: string; updatedAt: string
}
export type RemoteMember = { peerId: number; number: string; name: string; site: string; penalty: number }
export type QueueAgentLive = { number: string; name: string; status: string; paused: boolean; inCall: boolean; callsTaken: number; lastCall: number }
export type QueueCallerLive = { position: number; callerId: string; name: string; wait: number }
export type QueueView = Queue & {
  live: null | {
    calls: number; longestWait: number; holdtime: number; completed: number; abandoned: number; serviceLevel: number
    callers: QueueCallerLive[] | null; agents: QueueAgentLive[] | null
  }
  alerts?: SLAAlert[]
}

export type WallTotals = {
  offered: number; answered: number; abandoned: number; shortAbandoned: number; left: number; callbacks: number; inTarget: number
  avgWait: number; avgTalk: number; longestWait: number; serviceLevel: number; abandonedPct: number
}
export type WallHour = { answered: number; abandoned: number }
export type WallCaller = { position: number; number: string; name: string; wait: number; callback: boolean }
export type WallQueue = {
  id: number; name: string; number: string; sla: SLAOptions; supervision: boolean; live: boolean; waiting: number; callbacks: number
  longestWait: number; callers: WallCaller[]; free: number; busy: number; paused: number; today: WallTotals; hours: WallHour[]
  lastHour: WallTotals; yesterday: WallTotals; week: WallTotals
}
export type WallAgentState = 'free' | 'ringing' | 'call' | 'internal' | 'paused' | 'offline'
export type WallAgent = {
  number: string; name: string; state: WallAgentState; since: number; queues: number[]; queue?: number; caller?: string; callsToday: number
}
export type WallLayout = 'overview' | 'queue' | 'agents'
export type WallData = {
  now: string; live: boolean; queues: WallQueue[]; agents: WallAgent[]; alerts: SLAAlert[]
  screen?: { name: string; layouts: WallLayout[]; rotate: number; theme: 'dark' | 'light'; design?: WallDesign }
}
export type WallTileType = 'kpi' | 'gauge' | 'trend' | 'queue' | 'callers' | 'compare' | 'callbacks' | 'agents' | 'agentTiles' | 'leaderboard'
  | 'hourly' | 'donut' | 'clock' | 'text' | 'ticker' | 'image' | 'alerts'
export type WallMetric = 'waiting' | 'longestWait' | 'callbacks' | 'free' | 'busy' | 'paused' | 'offered' | 'answered' | 'abandoned'
  | 'abandonedPct' | 'serviceLevel' | 'avgWait' | 'avgTalk' | 'maxWait'
export type WallPeriod = 'today' | 'hour' | 'yesterday' | 'week'
export type WallTile = {
  id: string; type: WallTileType; x: number; y: number; w: number; h: number; title: string; metric: WallMetric | ''; queues: number[]
  period: WallPeriod; warn: number; alarm: number; fromSla: boolean; display: 'big' | 'trend' | 'gauge'; blink: boolean; hideLabel: boolean
  compare: boolean; text: string; image: string
}
export type WallPage = { id: string; name: string; seconds: number; tiles: WallTile[] }
export type WallStyle = {
  theme: 'dark' | 'light' | 'auto'; accent: string; logo: 'kiestoon' | 'own' | 'none'; logoImage: string; background: 'glow' | 'grid' | 'plain'
  tiles: 'glass' | 'solid' | 'outlined'; scale: number; density: 'roomy' | 'normal' | 'compact'; clock: boolean; date: boolean; name: boolean
  dots: boolean; language: 'nl' | 'en' | 'browser'; alarmBanner: boolean; alarmSound: boolean; alarmJump: boolean
}
export type WallDesign = { format: 'landscape' | 'portrait'; pages: WallPage[]; style: WallStyle }
export type WallAccess = 'link' | 'open' | 'pin'
export type WallScreen = {
  id: number; name: string; key: string; queues: number[]; layouts: WallLayout[]; rotate: number; theme: 'dark' | 'light'
  hideNames: boolean; createdAt: string; lastSeen: string
  slug: string; access: WallAccess; pin?: string; hasPin: boolean; networks: string[]
  design: WallDesign | null; published: WallDesign | null; publishedAt: string
}
export type AlertSettings = { screens: boolean; email: boolean; recipients: string[]; quiet: number; timeCondition: number; recovered: boolean }
export type WallSettings = {
  screens: WallScreen[]; alerts: AlertSettings; timeConditions: { id: number; name: string }[]
  queues: { id: number; name: string; number: string; sla: SLAOptions; alerts: SLAKind[] }[]
}

export type IVROption = { digit: string; destination: Destination }
export type FlowNodeType = 'entry' | 'key' | 'timeout' | 'audio' | 'destination' | 'time' | 'repeat' | 'speech' | 'menu'
export type SpeechIntent = { label: string; keywords: string[] }
export type FlowNode = {
  id: string; type: FlowNodeType; x: number; y: number; digit?: string; label?: string; promptId?: number; destination?: Destination
  intents?: SpeechIntent[]; ai?: boolean; menu?: string
}
export type FlowPort = 'out' | 'open' | 'closed' | 'nomatch' | `i${number}`
export type FlowEdge = { from: string; port: FlowPort; to: string }
export type Flow = { nodes: FlowNode[]; edges: FlowEdge[]; language?: 'en' | 'nl' }
export type IVR = {
  id: number; name: string; promptId: number; timeout: number; retries: number; directDial: boolean; options: IVROption[]
  timeoutDestination: Destination; flow: Flow | null
}

export type TimeRange = { days: number[]; from: string; to: string }
export type TimeCondition = {
  id: number; name: string; schedule: TimeRange[]; useHolidays: boolean; mode: 'auto' | 'open' | 'closed'
  open: Destination; closed: Destination; holiday: Destination
}
export type CustomHoliday = { date: string; name: string; annual: boolean }
export type HolidayCalendar = { preset: string[]; custom: CustomHoliday[] }
export type HolidaysView = { calendar: HolidayCalendar; year: number; days: { date: string; key?: string; name?: string }[]; presets: string[] }

export type Conference = {
  id: number; number: string; name: string; pin: string; adminPin: string; maxMembers: number; record: boolean; waitAdmin: boolean; enabled: boolean
}
/** Live state for the IVR canvas: time conditions open now, and destinations keyed "type:target". */
export type IvrLive = {
  open: Record<string, boolean>
  dests: Record<string, { state?: string; members?: number; online?: number; waiting?: number; onDuty?: string; backup?: string; off?: boolean }>
}
export type Prompt = { id: number; name: string; durationMs: number; createdAt: string; source?: PromptSource }
/** How a prompt was spoken from text, so it can be spoken again with another voice. */
export type PromptSource = { engine: 'piper' | 'elevenlabs'; voice: string; voiceName?: string; model?: string; language?: string; text: string }
export type TTSResult = { audio: string; source: PromptSource; cached: boolean; fellBack: boolean; characters: number }

export type FraudSettings = {
  premiumPrefixes: string[]; blockedCountries: string[]; maxOutbound: number; alertEmail: string; alertOutboundPerHour: number
  alertInternationalPerHour: number; blockOnAlert: boolean
}
export type FeatureSettings = { parkingSlots: number; parkingTimeout: number; recordingDays: number; recordingBeep: boolean; journeyDays: number; cdrDays: number; auditDays: number; fraud: FraudSettings }
export type FeatureCode = { code: string; key: string }

export type Recording = {
  name: string; date: string; uniqueId: string; from: string; to: string; size: number; duration: number
  ai?: { status: 'done' | 'failed'; topic?: string; sentiment?: AISentiment }
}
export type BlfEntry = { number: string; name: string; state: string; dnd: boolean }
export type TransferTarget = { kind: 'extension' | 'ringgroup' | 'queue'; number: string; name: string; state?: string; dnd?: boolean; members?: number; waiting?: number }
export type ActiveCall = {
  channel: string; peer: string; peerName: string; state: 'ringing' | 'talking'; duration: number; device: 'phone' | 'web' | 'app'
  consult?: { target: string; targetName: string; answered: boolean }
}
export type LiveLeg = { channel: string; endpoint: string; callerNum: string; callerName: string; connected: string; connectedName: string; state: string; duration: number }

export type RoleMapping = { group: string; role: string }
export type SsoProvider = {
  id: number; name: string; kind: 'entra' | 'google' | 'keycloak' | 'authentik' | 'generic' | 'saml'; issuer: string; clientId: string
  clientSecret?: string; secretSet: boolean; scopes: string; groupsClaim: string; roleMap: RoleMapping[]; defaultRole: string
  autoCreate: boolean; trustMfa: boolean; enabled: boolean; protocol?: 'oidc' | 'saml'; samlMetadata?: string
}

export type PortalMe = {
  id: number; number: string; name: string; email: string; features: Features; voicemail: boolean; voicemailEmail: boolean
  webrtc: boolean; recordMode: string; outboundClass: string; schedules: { id: number; name: string }[]; codes: FeatureCode[]
  /** On-call teams this user may forward their phone to. */
  onCallTargets?: OnCallTarget[]
}
export type VoicemailMessage = { folder: string; id: number; callerId: string; date: string; duration: number; transcript?: string; summary?: AISummary }
export type RingGroupStatus = { id: number; number: string; name: string; strategy: string; members: { number: string; name: string; state: string }[] }
export type WebRTCAccount = { wsPath: string; username: string; password: string; number: string; name: string; domain: string; secureContext: boolean }

// ---- phase 3: integrations --------------------------------------------------

export type InternetSettings = { enabled: boolean; domain: string; portalDomain: string; email: string; staging: boolean; useForSip: boolean }
export type CertInfo = { subject: string; issuer: string; notAfter: string; dnsNames: string[] }
export type InternetData = {
  settings: InternetSettings; status: { installed: boolean; active: boolean; certificate: CertInfo | null; portalCertificate?: CertInfo | null }; helperAvailable: boolean; dns?: string[]; portalDns?: string[]
}
export type GeoStatus = { available: boolean; updatedAt?: string; attribution: string }

export type FaxBox = {
  id: number; name: string; emails: string; keepDays: number; ecm: boolean; enabled: boolean
  number: string; sendEnabled: boolean; senders: string; sendPin?: string; sendPinSet?: boolean
}
export type Fax = {
  id: number; boxId: number | null; boxName: string; receivedAt: string; caller: string; callerName: string; did: string
  remoteStation: string; pages: number; status: 'success' | 'failed'; error: string; size: number; mailed: boolean
}

export type Contact = { id: number; name: string; company: string; work: string; mobile: string; other: string; email: string; notes: string }
export type PhonebookSettings = {
  includeExtensions: boolean; callerIdLookup: boolean; xmlEnabled: boolean; ldapEnabled: boolean; ldapPort: number; ldapsPort: number; ldapAuth: boolean
}
export type PhonebookInfo = { settings: PhonebookSettings; baseDn: string; bindDn: string; server: string; ldapRunning: boolean; xmlBase: string }

export type ApiToken = {
  id: number; name: string; prefix: string; userId: number; username: string; role: string; readOnly: boolean; expiresAt: string
  lastUsedAt: string; lastIp: string; createdAt: string
}
export type Webhook = { id: number; name: string; url: string; events: string[]; secret: string; enabled: boolean; createdAt: string }
export type WebhookDelivery = { id: number; at: string; event: string; attempt: number; status: number; error: string; durationMs: number }

export type Passkey = { id: number; name: string; createdAt: string; lastUsedAt: string }

// ---- phase 4: extensions -----------------------------------------------------

export type Firmware = {
  id: number; vendor: string; models: string[]; version: string; filename: string; size: number; sha256: string
  active: boolean; createdAt: string; files: number
}
/** A custom phone language pack (Dutch for phones without Dutch on board). */
export type LanguagePack = {
  id: number; vendor: string; language: string; models: string[]; gui: string; web: string; note: string
  guiName: string; webName: string; size: number; source: string; createdAt: string
}
export type FirmwareRelease = { vendor: string; models: string[]; version: string; url: string; sha256?: string; notes?: string; source: string }
export type FirmwareModelState = {
  vendor: string; model: string; name: string; phones: number; behind: number
  versions: { version: string; phones: number }[]
  latest: FirmwareRelease | null; active: Firmware | null
  state: 'current' | 'update' | 'rolling' | 'nosource'
}
export type FirmwareLatest = {
  mode: 'off' | 'notify' | 'auto'; catalogUrl: string; defaultCatalogUrl: string; checkedAt: string; errors: string[]
  models: FirmwareModelState[]
}
export type ZtpGuide = { vendor: string; service: string; portal: string; path: string }
export type ZtpSettings = { serverUrl: string; yealink: { enabled: boolean; accessKey: string; secret?: string; secretSet: boolean; api: string } }
export type ZtpData = { settings: ZtpSettings; guides: ZtpGuide[]; effectiveUrl: string; username: string; password: string }

export type SpeechProgress = { done: number; total: number; error?: string }
export type SpeechItem = {
  id: string; name: string; language?: string; licence?: string; speed?: string; size: number; downloaded: boolean; progress?: SpeechProgress
}
export type SpeechSettings = {
  tts: { enabled: boolean; voiceEn: string; voiceNl: string }
  stt: { enabled: boolean; model: string; language: 'auto' | 'nl' | 'en'; voicemail: boolean }
}
export type AISentiment = 'positive' | 'neutral' | 'negative'
export type AISummary = { summary: string; actions: string[]; topic: string; sentiment: AISentiment }
export type AISettings = {
  calls: boolean; voicemail: boolean; engine: 'local' | 'cloud'; llm: string; cloudModel: string; language: 'auto' | 'nl' | 'en'; keepDays: number
}
export type AIData = {
  settings: AISettings; llms: (SpeechItem & { ram: number })[]; llmInstalled: boolean; cloudModels: string[]
  keySet: boolean; keyHint: string; sttReady: boolean
}
export type AIResult = { status: 'none' | 'done' | 'failed'; transcript?: string; summary?: AISummary; engine?: string; error?: string; at?: string }
export type SpeechData = { settings: SpeechSettings; ttsInstalled: boolean; sttInstalled: boolean; voices: SpeechItem[]; models: SpeechItem[]; pbxLanguage?: 'en' | 'nl' }

/** ElevenLabs cloud voices (System > Speech). */
export type VoiceRef = { id: string; name: string }
export type ElevenSettings = {
  enabled: boolean; model: string; defaultEngine: 'piper' | 'elevenlabs'; voiceNl: VoiceRef; voiceEn: VoiceRef; stability: number; speed: number
  similarity: number; style: number; speakerBoost: boolean; locked: boolean; fallback: boolean
}
export type ElevenData = {
  settings: ElevenSettings; keySet: boolean; keyHint: string; models: { id: string; name: string; maxChars: number }[]; pbxLanguage: 'en' | 'nl'; maxText: number
}
export type ElevenUsage = { tier: string; status: string; characterCount: number; characterLimit: number; resetUnix: number }
export type ElevenVoice = {
  id: string; ownerId?: string; name: string; language?: string; languages?: string[]; gender?: string; age?: string; accent?: string
  useCase?: string; descriptive?: string; description?: string; category?: string; mine: boolean
}

export type FaxJob = {
  id: number; boxId: number | null; boxName: string; userId: number | null; source: 'portal' | 'email'; sender: string; number: string
  document: string; pages: number; status: 'queued' | 'sending' | 'success' | 'failed'; attempts: number; error: string
  createdAt: string; updatedAt: string; nextAt: string
}
export type FaxSendBox = { id: number; name: string; number: string }
export type FaxMail = {
  enabled: boolean; host: string; port: number; security: 'tls' | 'starttls'; username: string; password?: string; passwordSet: boolean
  folder: string; delete: boolean; lastCheck?: string; lastError?: string
}

export type ProxySettings = { enabled: boolean; trustedProxies: string[]; publicUrl: string; portalUrl: string }
export type Hostnames = {
  pbxUrl: string; portalUrl: string; blockAdmin: boolean; pbxHost: string; portalHost: string; separate: boolean; requestHost: string; onPortal: boolean
}
export type HostnamesData = { hostnames: Hostnames; ssoCallbacks: string[] }
export type ProxyData = {
  settings: ProxySettings; remoteAddr: string; clientIp: string; forwardedFor: string; forwardedProto: string; secure: boolean; host: string
}
export type MetricsSettings = { enabled: boolean; token: string; allowFrom: string[] }

// ---- Multi-site and high availability ----------------------------------------

export type HubSettings = { enabled: boolean; subnet: string; publicKey: string; listenPort: number; host: string }
export type EdgeSite = {
  id: number; name: string; paired: boolean; pairExpires: string; publicKey: string; tunnelIp: string; hostname: string; version: string
  lanAddress: string; lanNet: string; services: Record<string, string> | null; lastSeen: string; pairedAt: string; createdAt: string
  connected: boolean; remote: string
}
export type SitesView = {
  hub: HubSettings; edges: EdgeSite[]; helperAvailable: boolean; wireguardInstalled: boolean; tunnelsUp: string[] | null
  tunnelErrors: Record<string, string> | null; portalUrl: string; pinned: boolean
}
export type DirectoryEntry = { number: string; name: string; kind: string }
export type FedPeer = {
  id: number; name: string; prefix: string; role: 'hosted' | 'joined'; state: string; inviteExpires: string; publicKey: string
  tunnelIp: string; localIp: string; endpoint: string; sipPort: number; portalPort: number; directDial: boolean
  directory: { name: string; timezone: string; version: string; entries: DirectoryEntry[] | null }
  version: string; lastSeen: string; createdAt: string; connected: boolean; states: Record<string, string> | null
}
export type FederationView = { name: string; hubEnabled: boolean; peers: FedPeer[]; helperAvailable: boolean }
export type SunRule = { label: string; timezone: string; days: number[]; from: string; to: string; destination: Destination }
export type SunRoute = { id: number; name: string; rules: SunRule[]; fallback: Destination; enabled: boolean }

export type ClusterNode = {
  enabled: boolean; mode: 'vip' | 'manual' | ''; name: string; address: string; interface: string; vip: string; tunnel: string
  peer: { name: string; address: string; publicKey: string; tunnel: string } | null; joinOpen: boolean
}
export type ClusterRole = { role: 'primary' | 'standby'; epoch: number; lastSeq: number; changedAt: string; reason: string }
export type SnapshotMeta = { seq: number; epoch: number; at: string; size: number; sha256: string }
export type ClusterStatusHelper = { keepalivedInstalled: boolean; keepalivedActive: boolean; vrrpState: string; vipHere: boolean; interface: string; asteriskActive: boolean }
export type ClusterView = {
  node: ClusterNode; role: ClusterRole; status: ClusterStatusHelper; helperAvailable: boolean; busy: boolean; lastError: string; version: string
  defaultAddress: string; snapshot: SnapshotMeta
  peerState: null | { lastSeen: string; version: string; replica: SnapshotMeta; lastFileSync: string; files: number; lagSeconds: number; inSync: boolean; online: boolean }
}
export type StandbyView = {
  node: ClusterNode; role: ClusterRole; status: ClusterStatusHelper; helperAvailable: boolean; version: string; hostname: string
  replication: {
    primaryReachable: boolean; primaryName: string; primaryVersion: string; lastContact: string; lastDbSync: string; lastFileSync: string
    files: number; replica: SnapshotMeta; primary: SnapshotMeta; lastError: string
  }
}

/** What happened to a welcome e-mail. The link is only there when the mail could not be sent. */
export type WelcomeResult = { sent: boolean; created: boolean; username: string; email: string; error?: string; link?: string }

// ---- linking phones to extensions -------------------------------------------

/** A phone that asked for its configuration but is not known yet. */
export type DiscoveredPhone = {
  mac: string; vendor: PhoneModel['vendor'] | ''; model: string; ip: string; userAgent: string; file: string
  hits: number; firstSeen: string; lastSeen: string
}
export type ResyncState = 'sent' | 'not_registered' | 'failed' | 'skipped'
export type ResyncResult = { resync: ResyncState; message?: string }

export type JourneyParty = { kind: 'ext' | 'caller' | 'remote' | 'system'; number?: string; name?: string }
export type JourneySub = {
  kind: 'key' | 'timeout' | 'invalid' | 'repeat' | 'speech' | 'ring' | 'ocstep'; at: string; durationMs: number; value?: string; party?: JourneyParty; result?: string
}
export type JourneyStep = {
  id: number; kind: string; at: string; durationMs: number; ref?: string; name?: string; number?: string; result?: string
  tone: 'ok' | 'warn' | 'danger' | 'info' | 'accent'; party?: JourneyParty; detail?: Record<string, string>; subs?: JourneySub[]
}
export type Journey = {
  linkedId: string; start: string; end: string; durationMs: number; talkMs: number; waitMs: number
  direction: 'inbound' | 'outbound' | 'internal'; from: JourneyParty; to: string
  result: 'answered' | 'voicemail' | 'abandoned' | 'missed' | 'busy' | 'failed'; complete: boolean; partial: boolean
  steps: JourneyStep[]; recordings: { name: string; durationMs: number; from: string; to: string }[]
  quality?: QualityCall
}

export type ReportPeriod = 'daily' | 'weekly' | 'monthly'
export type ReportSection = 'summary' | 'perDay' | 'heatmap' | 'direction' | 'numbers' | 'employees' | 'queues' | 'missed' | 'quality' | 'oncall'
export type ReportRange = 'today' | 'yesterday' | 'thisWeek' | 'lastWeek' | 'thisMonth' | 'lastMonth' | 'custom'
export type Report = {
  id: number; name: string; range: ReportRange; from: string; to: string; compare: boolean; sections: ReportSection[]
  numbers: string[]; queues: number[]; extensions: string[]; language: 'en' | 'nl'
  enabled: boolean; period: ReportPeriod; time: string; weekday: number; workdays: boolean; recipients: string[]; subject: string
  attachPdf: boolean; attachCsv: boolean; skipEmpty: boolean; lastSent: string
  nextSend?: string; covers?: string
}
export type ReportList = { reports: Report[]; company: string; hasLogo: boolean }
export type ReportOption = { value: string; label: string }
export type ReportOptions = { numbers: ReportOption[]; queues: ReportOption[]; extensions: ReportOption[]; sections: ReportSection[] }

export type MobileDevice = {
  id: number; userId: number; user: string; userName: string; extension: string; name: string
  platform: 'apns' | 'fcm'; createdAt: string; lastSeen: string; lastPush: string
}
export type MobileAdmin = { enabled: boolean; relayURL: string; defaultRelayURL: string; publicKey: string; devices: MobileDevice[] }

// ---- call quality ----

export type QualityLimits = { good: number; poor: number; jitter: number; loss: number; rtt: number }
export type QualityCause = 'ok' | 'lossTo' | 'lossFrom' | 'jitterTo' | 'jitterFrom' | 'rtt' | 'mixed'
export type QualityDirection = { mos: number; jitter: number; jitterMax: number; loss: number; reports: number }
export type QualityLeg = {
  linkedId: string; uniqueId: string; channel: string; endpoint: string; kind: 'trunk' | 'extension' | 'other'; trunkId?: number; ext?: string
  codec: string; remote: string; start: string; end: string; rx: QualityDirection; tx: QualityDirection; rtt: number; rttMax: number
  mos: number; mosMin: number; samples: number[]; name: string; rating: 'good' | 'fair' | 'poor'
}
export type QualityCall = { mos: number; rating: 'good' | 'fair' | 'poor'; cause: QualityCause; where: string; legs: QualityLeg[]; limits: QualityLimits }
export type QualityFigures = {
  legs: number; calls: number; mos: number; poor: number; poorPct: number; rxJitter: number; txJitter: number; rxLoss: number; txLoss: number
  rtt: number; jitter: number; loss: number; cause: QualityCause
}
export type QualityGroup = QualityFigures & { key: string; name: string; remote: string; buckets: number[] }
export type QualityAlert = {
  id: number; key: string; kind: 'trunk' | 'phone'; ref: string; name: string; calls: number; poor: number; mos: number; jitter: number
  loss: number; rtt: number; cause: QualityCause; started: string; ended?: string; mailed?: string
}
export type QualityLive = {
  id: string; from: string; fromName: string; to: string; direction: string; route: string; codec: string; duration: number
  mos: number; jitter: number; loss: number; rtt: number
}
export type QualityOverview = {
  overview: { from: string; bucket: number; total: QualityFigures; trunks: QualityGroup[]; phones: QualityGroup[]; buckets: number[] }
  live: QualityLive[]; alerts: QualityAlert[]; lastCleared: string; limits: QualityLimits; connected: boolean
}
export type QualityRule = { enabled: boolean; minutes: number; count: number }
export type QualitySettings = QualityLimits & {
  trunk: QualityRule; phone: QualityRule; eachCall: boolean; recovered: boolean; email: boolean; recipients: string[]; quiet: number; keepDays: number
}

// ---- on-call (storingsdienst) -------------------------------------------------

export type OnCallStepKind = 'primary' | 'backup' | 'lead' | 'all' | 'user' | 'number'
export type OnCallStep = { kind: OnCallStepKind; target: string; seconds: number }
export type OnCallTeam = {
  id: number; number: string; name: string; enabled: boolean
  mode: 'weekly' | 'daily' | 'manual' | 'free'; handoverDay: number; handoverTime: string; startDate: string
  members: number[]; backup: 'next' | 'fixed' | 'none'; backupUser: number; leadUser: number
  steps: OnCallStep[]; repeat: number; confirm: boolean; ringExtension: boolean; music: boolean
  greetingPrompt: number; cidPrefix: string; final: Destination
  swapApproval: 'none' | 'lead' | 'admin'; reminders: boolean; icalToken?: string
  forwardBlocked: boolean; forwardWho: 'admins' | 'users' | 'all'; forwardUsers: number[]
}
export type OnCallShift = {
  id: number; teamId: number; line: 1 | 2; userId: number; start: string; end: string
  kind: 'shift' | 'override' | 'handover' | 'swap' | 'takeover'; status: 'pending' | 'approved' | 'declined' | 'cancelled'
  requestedBy: number; fromUser: number; pairId: number; accepted: boolean; note: string; decidedBy: number; createdAt: string
}
export type OnCallSegment = { line: 1 | 2; userId: number; start: string; end: string; kind: string; shiftId?: number }
export type OnCallWarning = { kind: 'gap' | 'nomobile' | 'noemail'; line?: number; userId?: number; start?: string; end?: string }
export type OnCallView = {
  team: OnCallTeam; segments: OnCallSegment[]; shifts: OnCallShift[]; primary: number; backup: number; until: string; warnings: OnCallWarning[]
}
export type OnCallUser = {
  id: number; name: string; mobile: string; extension: string; email: boolean
  /** An external number (negative id): no account, its numbers ring together or one after another. */
  external?: boolean; numbers?: string[]; ringMode?: 'together' | 'sequential'
}
export type OnCallNumber = { label: string; number: string }
export type OnCallContact = {
  id: number; name: string; description: string; numbers: OnCallNumber[]; ringMode: 'together' | 'sequential'
  email: string; language: string; lastTestAt: string; lastTestOk: boolean; usedIn: number[]
}
export type OnCallForward = { extensionId: number; number: string; name: string }
export type OnCallTarget = { id: number; name: string; number: string; code: string }

// ---- MCP server ---------------------------------------------------------------

export type McpKind = 'read' | 'act' | 'write'
export type McpScope = { key: string; kind: McpKind; tools: string[]; available: boolean }
export type McpSettings = {
  enabled: boolean; defaultReadOnly: boolean; confirmWrites: boolean; maskNumbers: boolean; shareMedia: boolean
  anthropicOnly: boolean; allowUsers: boolean; disabledTools: string[]
}
export type McpOverview = {
  enabled: boolean; allowUsers: boolean; endpoint: string; version: string; internet: boolean; scopes: McpScope[]
  defaultRead: boolean; maxRole: 'admin' | 'reception' | 'user'; canConnect: boolean
  settings?: McpSettings
  stats?: { connections: number; oauth: number; tokens: number; calls: number; changes: number; denied: number }
}
export type McpConnection = {
  id: number; name: string; kind: 'token' | 'oauth'; clientId: string; userId: number; username: string; role: string
  scopes: string[]; allowedIps: string[]; prefix: string; expiresAt: string; lastUsedAt: string; lastIp: string; createdAt: string; callsToday: number
}
export type McpTool = { name: string; scope: string; kind: McpKind; minRole: string; disabled: boolean; description: string }
export type McpCall = {
  id: number; at: string; connId: number; connName: string; username: string; tool: string; kind: McpKind
  input: string; result: string; status: 'ok' | 'proposal' | 'denied' | 'error'; ip: string
}
