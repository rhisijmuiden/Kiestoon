# Trunks (SIP-providers)

Een **trunk** verbindt Kiestoon met je telecomprovider, zodat je naar buiten kunt bellen en gesprekken op je
telefoonnummers ontvangt. Je kunt meerdere trunks hebben, bijvoorbeeld een hoofdprovider en een reserve.

![Trunks & routes](shot:trunks)

## Een trunk toevoegen

1. Open **Trunks & routes › Trunks** en klik **Trunk toevoegen**.
2. Kies de **provider**. Een sjabloon vult de server, poort, transport, codecs en de IP-reeksen van de provider in,
   en toont een stap-voor-stap-uitleg in het formulier als die er is.
3. Vul de accountgegevens van je provider in en sla op. Binnen een minuut wordt de status **Aangemeld**
   (registratie) of **Bereikbaar** (IP-authenticatie).

![De Voys-trunk bewerken, met de ingebouwde uitleg](shot:trunk-edit)

### Sjablonen

| Sjabloon | Authenticatie | Opmerkingen |
| --- | --- | --- |
| **Voys** | Registratie | `ha.voys.nl` met DNS SRV-failover. [Volledige uitleg](providers/voys.md) |
| **VoIPGRID platform** (Spitsgroep, partners) | Registratie | Maak een VoIP-trunk in hun portaal en gebruik de server die je krijgt |
| **KPN SIP trunk** | IP-adres | KPN-SBC `213.162.171.164` (+ `.180`), TCP. [Volledige uitleg](providers/kpn.md) |
| **Cheapconnect** | Registratie | `sip.cheapconnect.net`. [Volledige uitleg](providers/cheapconnect.md) |
| **Speakup** | Registratie | `sip.speakup.nl`. [Volledige uitleg](providers/speakup.md) |
| **Vodafone Ziggo Zakelijk** | Registratie | `trunk.sipnl.net`. [Volledige uitleg](providers/ziggo.md) |
| **Telnyx** | Registratie | Credential connection; TLS op poort 5061 aangeraden |
| **Twilio Elastic SIP** | IP-adres | Zet het publieke IP van deze server in de toegangslijst van de trunk |
| **Generic (registration)** | Registratie | Elke provider die een gebruikersnaam en wachtwoord geeft |
| **Generic (IP authentication)** | IP-adres | Vraag de provider vanaf welke IP-adressen ze gesprekken sturen |

## Velden

| Veld | Wat |
| --- | --- |
| **Authenticatie** | *Registratie*: Kiestoon meldt zich aan met gebruikersnaam en wachtwoord. *IP-adres*: de provider herkent je server aan het publieke IP |
| **Host / Poort** | De SIP-server van de provider. Poort `0` volgt de DNS SRV-records van de host (aangeraden voor Voys) |
| **Transport** | UDP, TCP of TLS |
| **Gebruikersnaam / Wachtwoord** | Van je provider. **Authenticatie-gebruikersnaam** alleen als de provider een aparte geeft |
| **From-domein / From-gebruiker** | Alleen als de provider erom vraagt |
| **IP-adressen van de provider** | Gesprekken vanaf deze adressen horen bij deze trunk, en de [firewall](firewall.md) laat ze door |
| **Gebeld nummer komt uit** | *Request-URI* of *To-header*: waar de provider je nummer zet bij inkomende gesprekken |
| **Codecs** | Op volgorde van voorkeur, bijvoorbeeld `alaw,g722` |
| **Maximaal aantal gelijktijdige gesprekken** | 0 is geen limiet |
| **Nummerweergave** | Standaardnummer dat de gebelde ziet. Moet een van je eigen nummers zijn |
| **Audio versleutelen (SRTP)** | Als de provider het ondersteunt, met TLS |
| **T.38-fax** | Faxen ontvangen en versturen met T.38 als de provider het biedt; anders gaat fax over G.711 |

## Status

De trunklijst en het dashboard tonen de status van elke trunk: *Aangemeld*, *Bereikbaar*, *Niet aangemeld*,
*Geweigerd* (verkeerde gebruikersnaam of wachtwoord, of geen antwoord), *Onbereikbaar* of *Herstellen* (zie
[Meldingen en herstel](#meldingen-en-herstel)). Een trunk die offline is geeft een
waarschuwing bovenaan het dashboard.

Is een trunk niet aangemeld of niet bereikbaar, dan staat de reden uit het logboek van de telefooncentrale onder de
status, bijvoorbeeld *Aanmelden geweigerd (401): de gebruikersnaam of het wachtwoord klopt niet* of *De provider
antwoordt niet*. **Logregels tonen** opent wat je kunt controleren en de logregels over de trunk. Zie
[Logboeken](logs.md).

![Waarom een trunk niet werkt](shot:trunk-why)

### Registratie vernieuwen

Een trunk die zich aanmeldt met een gebruikersnaam en wachtwoord heeft in de trunklijst een knop **Registratie
vernieuwen** (de ronde pijlen). Daarmee meldt Kiestoon zich meteen opnieuw aan bij de provider, in plaats van te wachten
op de volgende poging. Gebruik hem nadat je iets bij de provider hebt aangepast, na een storing, of als de status op
*Geweigerd* of *Niet aangemeld* blijft staan. Kiestoon wacht een paar seconden op het antwoord van de provider en toont
dat onder de status:

| Melding | Betekenis |
| --- | --- |
| *Zojuist opnieuw aangemeld* | De provider heeft de registratie geaccepteerd |
| *De provider weigert de registratie* | Controleer de gebruikersnaam en het wachtwoord bij je provider |
| *Verstuurd, de provider heeft nog niet geantwoord* | De status in de lijst werkt zichzelf bij zodra het antwoord komt |

![Registratie vernieuwen](shot:trunk-refresh)

De knop staat er niet bij een trunk met IP-authenticatie (daar valt niets aan te melden) of een trunk die uit staat.

## Meldingen en herstel

Onder **Trunks & routes › Trunks**, onder de lijst, stel je in wat Kiestoon doet als een trunk niet meer werkt. Het
controleert elke trunk die aan staat om de 30 seconden.

![Meldingen en herstel](shot:trunk-watch)

| Instelling | Wat | Standaard |
| --- | --- | --- |
| **E-mail sturen als een trunk niet werkt** | Eén mail als een trunk niet werkt, en één als hij weer werkt, met hoe lang het duurde | Aan |
| **E-mail voor meldingen** | Wie de mail krijgt. Leeg: het adres onder **Meldingen sturen naar** in [Mailserver](mail.md) | Leeg |
| **Minuten offline voor de mail** | Kortere onderbrekingen geven geen mail (1 tot 1440) | 5 |
| **Vastgelopen verbinding automatisch herstellen** | Zie hieronder | Aan |

Ligt het internet er ook uit, dan wacht de mail en gaat hij weg zodra de mailserver bereikbaar is. Uitval, herstel en
elke automatische reset staan in het [auditlog](users.md#auditlog).

### Een vastgelopen verbinding in de router

Na een korte internetonderbreking kan een router een dode UDP-verbinding met de provider vasthouden. Kiestoon blijft
proberen zich aan te melden, steeds vanaf dezelfde poort, en juist die pogingen houden de dode verbinding in de router in
leven. De trunk blijft dan offline tot iemand de router opnieuw start.

Kiestoon herstelt dit zelf bij trunks met transport **UDP**. Heeft de provider 5 minuten helemaal niet geantwoord, dan
stuurt Kiestoon bijna 6 minuten niets naar die provider. De router vergeet de verbinding, en Kiestoon meldt zich opnieuw
aan over een verse. De status is dan *Herstellen*, met de tijd waarop de trunk terugkomt.

- Kiestoon doet dit niet als de provider de trunk *weigert*, tijdens een gesprek via de trunk, of als een andere UDP-trunk
  naar dezelfde host nog werkt.
- Een trunk met IP-authenticatie telt alleen als uitgevallen als de provider eerder wel antwoordde op de controles van
  Kiestoon (SIP OPTIONS). Sommige providers doen dat nooit, terwijl bellen gewoon werkt.
- Helpt het niet, dan probeert Kiestoon het na 30 minuten opnieuw en daarna elk uur.
- Tijdens een pauze gaan gesprekken naar de volgende trunk van de [uitgaande route](routes.md). Noodoproepen (112) gaan
  eerst via de andere trunks en worden daarna nog wel via de gepauzeerde trunk geprobeerd. Komt het internet tijdens een pauze terug, dan werkt de trunk weer als de
  pauze voorbij is.
- **Registratie vernieuwen**, of de trunk aanpassen of uitzetten, beëindigt de pauze.

Trunks met transport TCP of TLS hebben dit niet nodig: het systeem sluit een dode verbinding zelf. Ondersteunt je provider
TCP en heeft je router hier vaak last van, kies dan **TCP** als transport, bijvoorbeeld bij [Voys](providers/voys.md).

## Telefoonnummers

Onder **Telefoonnummers** in het trunkformulier leg je vast welke nummers de provider op deze trunk aflevert. Je kunt
toevoegen:

- **Een nummerblok**: vul het eerste en het laatste nummer in (`050 700 1200` t/m `050 700 1259`) of het eerste nummer
  en een aantal (`050 700 1200` en `60`). Het formulier laat zien hoeveel nummers dat zijn voordat je ze toevoegt.
- **Eén of meer nummers**: plak een lijst, één per regel of gescheiden door komma's.

Nummers houden hun voorloopnul of `+`. Een nummer hoort bij één trunk, en een trunk heeft hooguit 10.000 nummers.
Verwijder één nummer met het kruisje, of alles met **Alles verwijderen**.

![Telefoonnummers van een trunk](shot:trunk-numbers)

De nummers kun je daarna overal kiezen waar je een nummer invult:

- onder **Inkomende routes**, waar nummers zonder route bovenaan staan en je ze in één keer naar een toestel,
  keuzemenu, wachtrij, belgroep of andere [bestemming](concepts.md#bestemmingen) stuurt ([inkomende routes](routes.md#inkomende-routes));
- als suggestie voor de **nummerweergave** van een trunk, een uitgaande route en een toestel.

## Achter NAT

Heeft Kiestoon een privé-IP-adres, vul dan het **publieke adres** en de **lokale netwerken** in onder
[Instellingen › Netwerk en NAT](settings.md), en stuur de SIP-poort en de RTP-reeks (10000-20000/udp) door naar de
server. Zonder dat komen gesprekken wel tot stand, maar hoor je niets of maar één kant.

## Verder

Gesprekken op je nummers hebben een [inkomende route](routes.md) nodig; naar buiten bellen een
[uitgaande route](routes.md).
