---
title: Kiestoon manual
hide:
  - navigation
  - toc
---

<div class="kt-hero kt-hero--split" markdown>

<div markdown>

<p class="kt-eyebrow">Open source phone system · Powered by RHIS</p>

# Your phone system, <span class="kt-grad">in one clear portal</span>

Kiestoon turns one Debian 13 machine or Proxmox container into a complete business phone system. Asterisk 22 LTS
does the calls; a modern web portal does everything else: extensions, phones that set themselves up, a visual IVR
builder, queues, a live switchboard, an on-call rota, branch offices and high availability.

[Install Kiestoon](install.md){ .md-button .md-button--primary }
[See every feature](features.md){ .md-button }
[First setup](first-setup.md){ .md-button }

<ul class="kt-chips">
<li>GPL-3.0</li><li>Debian 13 · Proxmox LXC</li><li>Asterisk 22 LTS</li><li>English & Dutch</li><li>Light & dark</li>
</ul>

</div>

<div class="kt-frame" markdown>

![The Kiestoon dashboard with live calls](shot:dashboard)

</div>

</div>

<div class="kt-stats" markdown>
<div class="kt-stat"><strong>9</strong><span>phone brands provisioned automatically</span></div>
<div class="kt-stat"><strong>5</strong><span>Dutch SIP providers with a ready template</span></div>
<div class="kt-stat"><strong>8</strong><span>backup locations, full and incremental</span></div>
<div class="kt-stat"><strong>2</strong><span>languages, in the portal and on the phones</span></div>
<div class="kt-stat"><strong>0</strong><span>licence costs per extension</span></div>
</div>

<p class="kt-kicker">A quick tour</p>

## What can Kiestoon do?

<div class="kt-row" markdown>
<div class="kt-copy" markdown>
<span class="kt-tag">Call flow</span>

### Draw your IVR instead of configuring it

Drag steps onto a canvas and connect them with lines. Every step has its own audio: typed text spoken by a local
voice or ElevenLabs, a recording from the browser or an upload.

- Check the time first, then a choice menu, a queue or the on-call engineer
- Copy and paste whole branches, rename menus in place
- Callers can also *say* what they want (speech question)
- One click for a test call

[:octicons-arrow-right-24: IVR builder](ivr.md)
</div>

![The IVR builder canvas](shot:ivr-canvas)
</div>

<div class="kt-row" markdown>
<div class="kt-copy" markdown>
<span class="kt-tag">Reception</span>

### A switchboard that works like a whiteboard

Every live call, queue and colleague on one screen. Drag a caller onto a colleague to transfer, choose directly or
ask first, and switch day and night mode with one click.

- Busy lamp field with presence for the whole office
- Listen, whisper and barge in on queue calls
- Callbacks instead of waiting in the queue

[:octicons-arrow-right-24: Switchboard](switchboard.md)
</div>

![The switchboard](shot:switchboard)
</div>

<div class="kt-row" markdown>
<div class="kt-copy" markdown>
<span class="kt-tag">Phones</span>

### Plug in a phone, link it, done

Yealink, Snom, Grandstream, Fanvil, Gigaset, Poly, Htek, Akuvox and Cisco get their settings, keys, ringtones,
language and firmware from Kiestoon.

- Visual key editor with expansion modules and key templates
- Forward key, intercom, hot desks with *55 / *56
- Open the phone's own web interface with one click
- DHCP guides for UniFi, MikroTik, Windows and more

[:octicons-arrow-right-24: Phones and provisioning](phones.md)
</div>

![The visual key editor](shot:phone-keys)
</div>

<div class="kt-row" markdown>
<div class="kt-copy" markdown>
<span class="kt-tag">On-call</span>

### An on-call service that rings the right person

A weekly or daily rota rings the engineer on duty on their own mobile, escalates to a backup and the team lead, and
lets engineers swap shifts or forward to the team from the portal.

- External numbers without a user account
- Escalation steps with their own timings
- Calendar link for every engineer

[:octicons-arrow-right-24: On-call](on-call.md)
</div>

![The on-call rota](shot:on-call-schedule)
</div>

<div class="kt-row" markdown>
<div class="kt-copy" markdown>
<span class="kt-tag">Insight</span>

### Wallboards, reports and call quality

Queue figures live on a TV with its own address per screen, branded PDF reports by mail on a schedule, and MOS,
jitter and packet loss for every call.

- Wallboard designer with tiles, pages and your house style
- SLA thresholds with alerts
- Follow a call step by step in the call journey

[:octicons-arrow-right-24: Wallboard and reports](wallboard.md)
</div>

![A wallboard on a TV](shot:wallboard-tv)
</div>

<div class="kt-row" markdown>
<div class="kt-copy" markdown>
<span class="kt-tag">AI</span>

### AI that listens, summarises and helps you manage

Transcripts and short summaries of recordings and voicemail, computed locally or with Claude. Connect Claude or
another AI assistant through the built-in MCP server and let it look things up, or propose changes for you to approve.

- Local Whisper transcription, nothing leaves the server
- OAuth with scopes, an activity log of every request

[:octicons-arrow-right-24: MCP server](mcp.md)
</div>

![The MCP server](shot:mcp)
</div>

<div class="kt-row" markdown>
<div class="kt-copy" markdown>
<span class="kt-tag">For every employee</span>

### A portal and softphones for the whole team

Employees set do not disturb, forwarding and follow me, listen to voicemail, see colleagues and transfer by dragging.
They call from the browser, the Windows softphone or the mobile app.

[:octicons-arrow-right-24: User portal](portal.md)
</div>

![Colleagues in the user portal](shot:colleagues)
</div>

<p class="kt-kicker">Made to fit</p>

## Light or dark, English or Dutch

Every screen exists in a light and a dark theme, and in English and Dutch. Each user picks their own; this manual
follows your browser and shows the screenshots in the theme you read it in.

<div class="kt-compare" markdown>
<figure markdown>
![Light theme](assets/screenshots/en/light/extensions.png){ loading=lazy }
<figcaption>Light theme</figcaption>
</figure>
<figure markdown>
![Dark theme](assets/screenshots/en/dark/extensions.png){ loading=lazy }
<figcaption>Dark theme</figcaption>
</figure>
</div>

<p class="kt-kicker">Everything in one place</p>

## All areas

<div class="grid cards" markdown>

-   :material-phone-classic: **Telephony**

    ---

    Extensions with voicemail, ring groups and paging, call queues, conference rooms, time conditions with Dutch
    holidays, call recording, fax-to-mail and mail-to-fax.

    [:octicons-arrow-right-24: Extensions](extensions.md)

-   :material-sitemap: **Visual IVR builder**

    ---

    Steps on a canvas, lines between them, audio per step and a test call with one click.

    [:octicons-arrow-right-24: IVR builder](ivr.md)

-   :material-deskphone: **Phones that set themselves up**

    ---

    Nine brands, a visual key editor, modules, ringtones, Dutch language packs, firmware and zero-touch provisioning.

    [:octicons-arrow-right-24: Phones](phones.md)

-   :material-account-hard-hat: **On-call**

    ---

    Rota, escalation, swaps, external numbers and forwarding to the team on duty.

    [:octicons-arrow-right-24: On-call](on-call.md)

-   :material-account-group: **Reception and user portal**

    ---

    Live switchboard, wallboard, reports, a user portal with drag-and-drop transfer, a Windows softphone and a mobile
    app.

    [:octicons-arrow-right-24: User portal](portal.md)

-   :material-microsoft-teams: **Providers and Teams**

    ---

    Templates for Voys, Cheapconnect, Speakup, KPN and Vodafone Ziggo, and Microsoft Teams Direct Routing.

    [:octicons-arrow-right-24: Trunks](trunks.md)

-   :material-office-building-marker: **Multi-site and high availability**

    ---

    Branch offices through Kiestoon Edge (no port forwarding), linked systems with one phone book, and an
    active/passive pair that takes over when one node fails.

    [:octicons-arrow-right-24: Branch offices](edge.md)

-   :material-shield-lock: **Secure by default**

    ---

    Mandatory MFA for admins, passkeys, SSO (Entra ID, Google, Keycloak, SAML), a managed firewall with safe mode,
    fail2ban, geo-blocking, trusted networks and outbound fraud protection.

    [:octicons-arrow-right-24: Security](users.md)

-   :material-backup-restore: **Backups and updates**

    ---

    Encrypted full and incremental backups to FTP, FTPS, SFTP, SCP, S3, WebDAV, SMB or OneDrive, restore from the
    remote location, and signed one-click updates on a production or testing channel.

    [:octicons-arrow-right-24: Backups](backups.md)

-   :material-api: **Integrations**

    ---

    CRM pop-up for HubSpot, Salesforce, Pipedrive and Exact Online, a REST API, signed webhooks, Prometheus metrics,
    an MCP server and your own SMTP server with OAuth2.

    [:octicons-arrow-right-24: API and webhooks](api.md)

-   :material-import: **Move over from another system**

    ---

    Take over extensions, groups, queues, voice menus, opening hours, trunks and numbers from UniFi Talk, Asterisk,
    FreePBX, FreeSWITCH/FusionPBX and 3CX.

    [:octicons-arrow-right-24: Import](import.md)

-   :material-magnify: **Find anything**

    ---

    A menu ordered by task and a search box (++ctrl+k++) that finds pages, settings, extensions and phones.

    [:octicons-arrow-right-24: How Kiestoon works](concepts.md#finding-your-way-menu-and-search)

</div>

<div class="kt-cta" markdown>

## Ready to start?

An ISO for an empty machine, a ready-made Proxmox container, or one command on Debian 13. The first setup walks you through the administrator,
number plan, trunk, extensions and phones.

[Install Kiestoon](install.md){ .md-button .md-button--primary }
[First setup](first-setup.md){ .md-button }
[How Kiestoon works](concepts.md){ .md-button }

</div>

!!! tip "Help from inside the portal"
    Every page in the Kiestoon portal has a **Help** button at the top. It opens the matching page of this manual,
    in the language you use the portal in.
