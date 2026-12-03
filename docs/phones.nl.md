# Telefoons en provisioning

Kiestoon stelt bureautelefoons voor je in: accounts, toetsen, taal, tijdserver, telefoonboek en firmware. Een
telefoon hoeft alleen te weten waar Kiestoon is. Daarna koppel je hem in het portaal aan een toestel.

![Toestellen & provisioning](shot:phones)

## Ondersteunde merken

| Merk | Modellen | Status |
| --- | --- | --- |
| **Yealink** | T3x, T41/T42, T46S/T48S, T4xU, T5xW, met EXP40-, EXP43- en EXP50-modules | Getest |
| **Snom** | D7xx, D8xx, met D7-module | Getest |
| **Grandstream** | GRP26xx, GXP2170, met GBX20-module | Gebouwd volgens de documentatie van de fabrikant |
| **Fanvil** | X3U, X4U, X5U en meer | Gebouwd volgens de documentatie van de fabrikant |
| **Gigaset** | N670 / N870 IP PRO DECT, met meerdere handsets | Gebouwd volgens de documentatie van de fabrikant |
| **Poly** | VVX, Edge E | Gebouwd volgens de documentatie van de fabrikant |
| **Htek**, **Akuvox**, **Cisco 8800** (3PCC-firmware) | | Gebouwd volgens de documentatie van de fabrikant |

Merken die "volgens de documentatie" gebouwd zijn, zijn nog niet op een echt toestel getest. Laat het weten als iets
niet werkt.

## 1. Provisioning aanzetten

Open **Toestellen & provisioning** en klik **Provisioning-instellingen**:

| Veld | Wat |
| --- | --- |
| **Provisioning aan** | Telefoons mogen hun configuratie ophalen |
| **Serveradres voor toestellen** | Hostnaam of IP-adres waarmee telefoons Kiestoon bereiken |
| **Gebruikersnaam / Wachtwoord** | Beveiligen het provisioning-adres. Worden gemaakt; houd ze geheim |
| **Beheerwachtwoord toestellen** | Vervangt het fabriekswachtwoord van de webinterface van het toestel: **Uniek per toestel** (standaard) of **Hetzelfde voor alle toestellen**. Zie hieronder |
| **Tijdserver** | NTP-server voor de telefoons, bijvoorbeeld `nl.pool.ntp.org` |
| **Taal** | Taal op het display van de telefoon. **Zoals het systeem** volgt de [taal voor bellers](settings.md#taal-voor-bellers) |

De kaart toont daarna de **provisioning-URL's** om te kopiëren:

- `http://gebruiker:wachtwoord@<server>:8080/prov/` voor Yealink, Grandstream, Fanvil, Poly, Htek, Akuvox en Cisco,
- hetzelfde adres met `snom{model}.htm` voor Snom,
- hetzelfde adres met `gigaset/` voor het Gigaset-basisstation.

## 2. Telefoons naar Kiestoon laten wijzen

Kies wat bij je netwerk past:

- **DHCP-optie 66** op je router of DHCP-server, met de URL hierboven. Nieuwe telefoons vinden Kiestoon dan zelf.
  Stap-voor-stap-uitleg voor MikroTik, Windows Server, UniFi, pfSense, OPNsense, FortiGate, DrayTek, FRITZ!Box en
  Linux staat in [DHCP voor provisioning](dhcp.md), en op het tabblad **DHCP-instellingen** in het portaal.
- **Met de hand** in de webinterface van de telefoon (*Auto provisioning* / *Setting server*).
- **Zero-touch** via de redirectiedienst van de fabrikant, ook voor telefoons buiten kantoor. Zie hieronder.

## 3. Een telefoon aan een toestel koppelen

Een telefoon die zijn configuratie opvraagt, maar waarvan het MAC-adres onbekend is, verschijnt onder **Wachten op
een extensie**, met merk en model herkend uit wat hij meestuurde. Kies een toestel en klik **Koppelen**.

Kiestoon schrijft de configuratie en stuurt de SIP NOTIFY van de fabrikant (check-sync; resync voor Cisco), zodat
een geregistreerde telefoon binnen enkele seconden zijn nieuwe configuratie ophaalt. Een telefoon die nog niet
geregistreerd is, haalt hem op bij de volgende provisioningcontrole of direct na een herstart.

Je kunt een telefoon ook vooraf toevoegen met **Toestel toevoegen** (MAC-adres van het label achterop, model,
toestel en label), een telefoon naar een ander toestel verplaatsen of ontkoppelen. **Configuratie nu ophalen** laat
een telefoon opnieuw laden. **Configuratie bekijken** toont precies het bestand dat de telefoon krijgt.

## DECT met meerdere handsets (Gigaset)

Een Gigaset N670- of N870-basisstation heeft meerdere handsets. Handset 1 gebruikt het toestel van de telefoon; geef
elke volgende handset een eigen toestel onder **Handsets**.

## Beheerwachtwoord toestel

Provisioning vervangt het fabriekswachtwoord van de webinterface van elk toestel (zoals `admin` / `admin`). Met
**Uniek per toestel** (de standaard) maakt Kiestoon voor elk toestel een sterk wachtwoord; met **Hetzelfde voor alle
toestellen** krijgt elk toestel het wachtwoord dat je bij **Provisioning-instellingen** invult.

Klik in de lijst op het sleutelicoon van een toestel om de gebruikersnaam (`admin`) en het wachtwoord te zien, te
kopiëren en de webinterface van het toestel te openen. Een label laat zien of het toestel het wachtwoord al heeft:
het krijgt het bij zijn volgende controle (na een herstart, een **Resync** of 's nachts). **Nieuw wachtwoord** maakt
een nieuw wachtwoord voor dat toestel. Elke keer dat iemand een wachtwoord bekijkt of vernieuwt, komt in het auditlog.

## Webinterface openen met één klik

Het **inlog-icoon** (pijl naar een deur) in de telefoonlijst opent de eigen webinterface van de telefoon in een nieuw
tabblad, al ingelogd met het beheerwachtwoord. Je hoeft het wachtwoord niet op te zoeken of in te typen.

- Kiestoon serveert de telefoon via een eigen gateway op poort **8444**, dus het werkt ook als je computer de
  telefoon niet direct kan bereiken (ander netwerk, VPN, thuiswerken). Het gebruikt het adres en schema van het
  portaal: op `https://pbx.example.com` opent het `https://pbx.example.com:8444`.
- Telefoons met HTTP-inloggen (Snom, Fanvil, Cisco en andere) logt Kiestoon zelf in. Bij telefoons met een
  inlogpagina (Yealink, Grandstream, Gigaset, Poly) vult Kiestoon gebruikersnaam en wachtwoord in en klikt op
  **Login**. Rechtsonder staat **Ingelogd via Kiestoon**, met **Sluiten** om de sessie te beëindigen.
- Het icoon is grijs zolang Kiestoon de telefoon nog niet heeft gezien (het adres komt van de laatste keer dat de
  telefoon zijn configuratie ophaalde).
- Alleen beheerders kunnen het gebruiken. Elke link werkt één keer, één minuut lang; een sessie stopt na 20 minuten
  zonder gebruik. Elke keer openen komt in het auditlog. Eén telefoon tegelijk per browser.
- Lukt inloggen niet, dan heeft de telefoon het wachtwoord uit Kiestoon waarschijnlijk nog niet: herstart hem of
  gebruik **Resync**.
- De firewall opent poort 8444 voor dezelfde netwerken als het portaal. Zet de gateway uit met
  `KIESTOON_PHONEWEB_LISTEN=off` in `/etc/kiestoon/kiestoon.env`, of zet hem op een andere poort.

## Firmware

Upload op het tabblad **Firmware** de firmware één keer (of download hem via een link naar de site van de
fabrikant) en kies voor welke modellen hij is. Een `.zip` wordt uitgepakt. Klik **Uitrollen naar toestellen**:
telefoons van die modellen installeren hem bij hun volgende controle, meestal 's nachts of na een herstart. Ze halen
hem bij Kiestoon op (`/prov/fw/<willekeurige code>/`), dus ze hebben geen internet nodig.

!!! warning
    Kies alleen modellen waarvoor een bestand bedoeld is. Een verkeerd bestand kan een telefoon onbruikbaar maken.

### Nieuwste firmware van de fabrikant

Boven de firmwarelijst toont **Nieuwste firmware** elk gebruikt telefoonmodel, de versies die de toestellen draaien
(uit de user agent van de telefoon) en de nieuwste versie van de fabrikant. Kiestoon zoekt die op:

- **Grandstream**: op de openbare firmwarepagina van Grandstream.
- **Andere merken**: in de Kiestoon-firmwarecatalogus
  ([`packaging/firmware/catalog.json`](https://github.com/rhisijmuiden/Kiestoon/blob/testing/packaging/firmware/catalog.json)),
  met officiële downloadlinks van de fabrikanten. Yealink, Snom en Poly hebben geen openbare lijst die Kiestoon kan
  lezen, dus deze catalogus wordt met de hand bijgehouden. Een model zonder vermelding toont **Geen bron**.

Klik **Uitrollen** om de nieuwste versie bij de fabrikant op te halen en uit te rollen naar alle modellen waarvoor
hij bedoeld is. Een controlegetal (sha256) in de catalogus moet kloppen met de download. Kies bij **Automatisch
bijwerken**:

| Instelling | Wat er elke nacht om 04:00 gebeurt |
| --- | --- |
| **Uit** | Niets |
| **Controleren en melden** (standaard) | Kiestoon controleert en mailt het meldingsadres één keer per nieuwe versie |
| **Automatisch uitrollen** | Kiestoon haalt nieuwe firmware op, rolt hem zelf uit en mailt wat hij deed |

Met **Adres van de catalogus** kun je Kiestoon naar een eigen catalogus (zelfde opmaak) laten kijken.

## Nederlands op toestellen zonder Nederlands aan boord

Toestellen tonen de taal die je instelt onder **Provisioning-instellingen**. Sommige Yealink-modellen hebben geen
Nederlands in hun firmware: de T41P, T41S, T42G, T42S, T46S en T48S. Yealink laat deze toestellen in plaats daarvan
een eigen taalpakket laden.

1. Zorg voor een Nederlands taalpakket voor het model: een schermpakket met een naam als `014.GUI.Dutch.lang` (een
   `.txt` die begint met `[ lang ]` werkt ook), eventueel met een pakket voor de webinterface (`.js`). Een zip met die
   bestanden kan ook; opstartlogo's en voorbeeldconfiguraties daarin worden overgeslagen.
2. Klik op het tabblad **Firmware**, onder **Taalpakketten voor toestellen**, op **Taalpakket uploaden**. Het pakket
   wordt meteen gekoppeld aan de modellen zonder Nederlands; met het potlood pas je de modellen aan.
3. Bij hun volgende provisioning halen de toestellen het pakket op bij Kiestoon (`gui_lang.url`) en schakelen ze erop
   over (`lang.gui`). Toestellen van andere modellen merken er niets van, en toestellen op Engels laden geen pakket.

Het nieuwste pakket dat aan een model gekoppeld is telt. Kiestoon levert zelf geen Nederlands pakket mee: de pakketten
die online gedeeld worden hebben geen licentie om ze door te geven.

## Zero-touch provisioning

Op het tabblad **Zero-touch** toont Kiestoon het adres om bij de redirectiedienst van de fabrikant te registreren.
Een nieuwe telefoon vraagt die dienst dan waar zijn instellingen staan en stelt zichzelf in, ook thuis.

- **Yealink RPS** gaat automatisch: vul een AccessKey ID en secret in uit het Yealink Device Management-portaal
  (*API*). Telefoons worden aangemeld en afgemeld als je ze toevoegt of verwijdert.
- **Snom SRAPS, Grandstream GDMS, Fanvil FDPS, Htek, Poly, Gigaset en Cisco** hebben geen openbare API. Log in op
  hun portaal, vul het getoonde serveradres in en importeer de MAC-adressen met de export **MAC-lijst (CSV)**.

Telefoons buiten je netwerk hebben HTTPS nodig: zet [internettoegang](internet.md) aan of stel een publiek adres in.

## Beltonen

Op het tabblad **Beltonen** kies je hoe de bureautoestellen overgaan, voor de hele centrale:

- **Interne gesprekken**: als een collega belt (ook via een belgroep, wachtrij of storingsdienst).
- **Externe gesprekken**: de standaard voor bellers van buiten.
- **Beltoon per inkomend nummer**: alle nummers van je trunks, met de route waar ze heen gaan. Een nummer met een
  eigen beltoon gaat met die toon over, waar het gesprek ook heen gaat (een toestel, een belgroep, een wachtrij).
  Nummers die op elkaar volgen vormen een nummerblok: stel het blok in één keer in en klap het open om losse nummers
  een andere beltoon te geven.

Kies een van de ingebouwde beltonen (Beltoon 1 t/m 8), **Standaard van het toestel** (de beltoon die op het toestel
zelf staat) of een eigen beltoon. Onder **Eigen beltonen** upload je een geluidsbestand (wav, mp3, …) van maximaal
30 seconden; de browser zet het om naar 8 kHz WAV.

![Beltonen](shot:phone-ringtones)

Zo werkt het: Kiestoon geeft elk gesprek een `Alert-Info`-header mee (`info=kt-ring<n>`). Bij provisioning horen de
toestellen welke beltoon bij welke markering hoort, dus op het toestel hoef je niets in te stellen. Er kunnen
maximaal 10 verschillende beltonen tegelijk in gebruik zijn. Een toestel downloadt een eigen beltoon bij Kiestoon
(`/prov/rt/<willekeurige code>/`) met zijn configuratie, één bestand per keer; **Toestellen nu bijwerken** laat de
toestellen hun configuratie één keer per eigen beltoon ophalen.

!!! note
    Voorlopig spelen alleen Yealink-toestellen deze beltonen af. Andere merken gaan over met hun eigen beltoon.

## Toetsen en uitbreidingsmodules

Elke telefoon heeft een visuele toetseneditor met extra lijnen, BLF, snelkeuzes, parkeren, intercom en
uitbreidingsmodules. Dat heeft een eigen hoofdstuk: [Toetsen en uitbreidingsmodules](phone-keys.md).
