---
title: Handleiding Kiestoon
hide:
  - navigation
  - toc
---

<div class="kt-hero kt-hero--split" markdown>

<div markdown>

<p class="kt-eyebrow">Open source telefooncentrale · Powered by RHIS</p>

# Je telefooncentrale, <span class="kt-grad">in één helder portaal</span>

Kiestoon maakt van één Debian 13-machine of Proxmox-container een complete zakelijke telefooncentrale. Asterisk 22
LTS doet de gesprekken; een modern webportaal doet de rest: toestellen, telefoons die zichzelf instellen, een
visuele keuzemenu-bouwer, wachtrijen, een live schakelbord, een storingsdienstrooster, vestigingen en hoge
beschikbaarheid.

[Kiestoon installeren](install.md){ .md-button .md-button--primary }
[Alle functies](features.md){ .md-button }
[Eerste inrichting](first-setup.md){ .md-button }

<ul class="kt-chips">
<li>GPL-3.0</li><li>Debian 13 · Proxmox LXC</li><li>Asterisk 22 LTS</li><li>Nederlands & Engels</li><li>Licht & donker</li>
</ul>

</div>

<div class="kt-frame" markdown>

![Het Kiestoon-dashboard met live gesprekken](shot:dashboard)

</div>

</div>

<div class="kt-stats" markdown>
<div class="kt-stat"><strong>9</strong><span>telefoonmerken die zichzelf instellen</span></div>
<div class="kt-stat"><strong>5</strong><span>Nederlandse SIP-providers met een kant-en-klaar sjabloon</span></div>
<div class="kt-stat"><strong>8</strong><span>back-uplocaties, volledig en incrementeel</span></div>
<div class="kt-stat"><strong>2</strong><span>talen, in het portaal en op de telefoons</span></div>
<div class="kt-stat"><strong>0</strong><span>licentiekosten per toestel</span></div>
</div>

<p class="kt-kicker">Een korte rondleiding</p>

## Wat kan Kiestoon?

<div class="kt-row" markdown>
<div class="kt-copy" markdown>
<span class="kt-tag">Belstroom</span>

### Teken je keuzemenu in plaats van het in te stellen

Sleep stappen op een canvas en verbind ze met lijnen. Elke stap heeft eigen audio: getypte tekst uitgesproken door
een lokale stem of ElevenLabs, een opname in de browser of een upload.

- Eerst de tijd controleren, dan een keuzemenu, een wachtrij of de storingsdienst
- Hele takken kopiëren en plakken, menu's direct hernoemen
- Bellers kunnen ook *zeggen* wat ze willen (spraakvraag)
- Eén klik voor een testgesprek

[:octicons-arrow-right-24: Keuzemenu's (IVR)](ivr.md)
</div>

![Het canvas van de keuzemenu-bouwer](shot:ivr-canvas)
</div>

<div class="kt-row" markdown>
<div class="kt-copy" markdown>
<span class="kt-tag">Receptie</span>

### Een schakelbord dat werkt als een whiteboard

Elk live gesprek, elke wachtrij en elke collega op één scherm. Sleep een beller naar een collega om door te
verbinden, kies direct of eerst overleggen, en zet dag- en nachtstand met één klik.

- Statusoverzicht met beschikbaarheid van het hele kantoor
- Meeluisteren, influisteren en inbreken op wachtrijgesprekken
- Terugbellen in plaats van wachten in de wachtrij

[:octicons-arrow-right-24: Schakelbord](switchboard.md)
</div>

![Het schakelbord](shot:switchboard)
</div>

<div class="kt-row" markdown>
<div class="kt-copy" markdown>
<span class="kt-tag">Telefoons</span>

### Telefoon aansluiten, koppelen, klaar

Yealink, Snom, Grandstream, Fanvil, Gigaset, Poly, Htek, Akuvox en Cisco halen hun instellingen, toetsen, beltonen,
taal en firmware bij Kiestoon.

- Visuele toetseneditor met uitbreidingsmodules en toetssjablonen
- Doorschakeltoets, intercom, flexplekken met *55 / *56
- Met één klik naar de eigen webinterface van de telefoon
- DHCP-handleidingen voor UniFi, MikroTik, Windows en meer

[:octicons-arrow-right-24: Telefoons en provisioning](phones.md)
</div>

![De visuele toetseneditor](shot:phone-keys)
</div>

<div class="kt-row" markdown>
<div class="kt-copy" markdown>
<span class="kt-tag">Storingsdienst</span>

### Een storingsdienst die de juiste persoon belt

Een week- of dagrooster belt de monteur van dienst op zijn eigen mobiel, escaleert naar een reserve en de
teamleider, en laat monteurs diensten ruilen of doorschakelen naar het team vanuit het portaal.

- Externe nummers zonder gebruikersaccount
- Escalatiestappen met eigen tijden
- Agendalink voor elke monteur

[:octicons-arrow-right-24: Storingsdienst](on-call.md)
</div>

![Het storingsdienstrooster](shot:on-call-schedule)
</div>

<div class="kt-row" markdown>
<div class="kt-copy" markdown>
<span class="kt-tag">Inzicht</span>

### Wallboards, rapportages en gesprekskwaliteit

Wachtrijcijfers live op een tv met een eigen adres per scherm, PDF-rapportages in je huisstijl volgens schema in je
mailbox, en MOS, jitter en pakketverlies van elk gesprek.

- Wallboard-ontwerper met tegels, pagina's en je eigen huisstijl
- SLA-drempels met meldingen
- Volg een gesprek stap voor stap in het gespreksverloop

[:octicons-arrow-right-24: Wallboard en rapportages](wallboard.md)
</div>

![Een wallboard op een tv](shot:wallboard-tv)
</div>

<div class="kt-row" markdown>
<div class="kt-copy" markdown>
<span class="kt-tag">AI</span>

### AI die luistert, samenvat en helpt beheren

Uitgeschreven tekst en korte samenvattingen van opnames en voicemail, lokaal of met Claude. Koppel Claude of een
andere AI-assistent via de ingebouwde MCP-server en laat hem dingen opzoeken, of wijzigingen voorstellen die jij
goedkeurt.

- Lokale Whisper-transcriptie, er gaat niets van de server af
- OAuth met rechten en een logboek van elk verzoek

[:octicons-arrow-right-24: MCP-server](mcp.md)
</div>

![De MCP-server](shot:mcp)
</div>

<div class="kt-row" markdown>
<div class="kt-copy" markdown>
<span class="kt-tag">Voor iedere medewerker</span>

### Een portaal en softphones voor het hele team

Medewerkers zetten niet storen, doorschakelen en volg mij, luisteren voicemail af, zien collega's en verbinden door
met slepen. Ze bellen vanuit de browser, de Windows-softphone of de mobiele app.

[:octicons-arrow-right-24: Gebruikersportaal](portal.md)
</div>

![Collega's in het gebruikersportaal](shot:colleagues)
</div>

<p class="kt-kicker">Op maat</p>

## Licht of donker, Nederlands of Engels

Elk scherm bestaat in een licht en een donker thema, en in het Nederlands en Engels. Elke gebruiker kiest zelf; deze
handleiding volgt je browser en toont de screenshots in het thema waarin je leest.

<div class="kt-compare" markdown>
<figure markdown>
![Licht thema](assets/screenshots/nl/light/extensions.png){ loading=lazy }
<figcaption>Licht thema</figcaption>
</figure>
<figure markdown>
![Donker thema](assets/screenshots/nl/dark/extensions.png){ loading=lazy }
<figcaption>Donker thema</figcaption>
</figure>
</div>

<p class="kt-kicker">Alles op één plek</p>

## Alle onderdelen

<div class="grid cards" markdown>

-   :material-phone-classic: **Telefonie**

    ---

    Toestellen met voicemail, belgroepen en omroepen, wachtrijen, vergaderruimtes, tijdcondities met Nederlandse
    feestdagen, gespreksopname, fax-naar-mail en mail-naar-fax.

    [:octicons-arrow-right-24: Toestellen](extensions.md)

-   :material-sitemap: **Visuele keuzemenu-bouwer**

    ---

    Stappen op een canvas, lijnen ertussen, audio per stap en een testgesprek met één klik.

    [:octicons-arrow-right-24: Keuzemenu's (IVR)](ivr.md)

-   :material-deskphone: **Telefoons die zichzelf instellen**

    ---

    Negen merken, een visuele toetseneditor, modules, beltonen, Nederlandse taalpakketten, firmware en zero-touch
    provisioning.

    [:octicons-arrow-right-24: Telefoons](phones.md)

-   :material-account-hard-hat: **Storingsdienst**

    ---

    Rooster, escalatie, ruilen, externe nummers en doorschakelen naar het team van dienst.

    [:octicons-arrow-right-24: Storingsdienst](on-call.md)

-   :material-account-group: **Receptie en gebruikersportaal**

    ---

    Live schakelbord, wallboard, rapportages, een gebruikersportaal met doorverbinden door slepen, een
    Windows-softphone en een mobiele app.

    [:octicons-arrow-right-24: Gebruikersportaal](portal.md)

-   :material-microsoft-teams: **Providers en Teams**

    ---

    Sjablonen voor Voys, Cheapconnect, Speakup, KPN en Vodafone Ziggo, en Microsoft Teams Direct Routing.

    [:octicons-arrow-right-24: Trunks](trunks.md)

-   :material-office-building-marker: **Meerdere locaties en hoge beschikbaarheid**

    ---

    Vestigingen via Kiestoon Edge (geen port forwarding), gekoppelde systemen met één telefoonboek, en een
    actief/passief-paar dat het overneemt als één node uitvalt.

    [:octicons-arrow-right-24: Vestigingen](edge.md)

-   :material-shield-lock: **Standaard veilig**

    ---

    Verplichte MFA voor beheerders, passkeys, SSO (Entra ID, Google, Keycloak, SAML), een beheerde firewall met
    veilige modus, fail2ban, geo-blokkering, vertrouwde netwerken en fraudebescherming voor uitgaand bellen.

    [:octicons-arrow-right-24: Beveiliging](users.md)

-   :material-backup-restore: **Back-ups en updates**

    ---

    Versleutelde volledige en incrementele back-ups naar FTP, FTPS, SFTP, SCP, S3, WebDAV, SMB of OneDrive, herstellen
    vanaf de externe locatie, en ondertekende updates met één klik op een productie- of testkanaal.

    [:octicons-arrow-right-24: Back-ups](backups.md)

-   :material-api: **Koppelingen**

    ---

    Belpop-up voor HubSpot, Salesforce, Pipedrive en Exact Online, een REST API, ondertekende webhooks,
    Prometheus-metrics, een MCP-server en je eigen SMTP-server met OAuth2.

    [:octicons-arrow-right-24: API en webhooks](api.md)

-   :material-import: **Overstappen van een andere centrale**

    ---

    Neem toestellen, groepen, wachtrijen, keuzemenu's, openingstijden, trunks en nummers over uit UniFi Talk,
    Asterisk, FreePBX, FreeSWITCH/FusionPBX en 3CX.

    [:octicons-arrow-right-24: Importeren](import.md)

-   :material-magnify: **Alles snel vinden**

    ---

    Een menu ingedeeld per taak en een zoekvak (++ctrl+k++) dat pagina's, instellingen, toestellen en telefoons vindt.

    [:octicons-arrow-right-24: Hoe Kiestoon werkt](concepts.md#je-weg-vinden-menu-en-zoeken)

</div>

<div class="kt-cta" markdown>

## Klaar om te beginnen?

Een ISO voor een lege machine, een kant-en-klare Proxmox-container, of één commando op Debian 13. De eerste inrichting leidt je langs de beheerder,
het nummerplan, de trunk, de toestellen en de telefoons.

[Kiestoon installeren](install.md){ .md-button .md-button--primary }
[Eerste inrichting](first-setup.md){ .md-button }
[Hoe Kiestoon werkt](concepts.md){ .md-button }

</div>

!!! tip "Hulp vanuit het portaal"
    Elke pagina in het Kiestoon-portaal heeft bovenaan een knop **Help**. Die opent de bijbehorende pagina van deze
    handleiding, in de taal waarin je het portaal gebruikt.
