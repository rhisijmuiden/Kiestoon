# Rapportages

**Rapportages** (menu Receptie, alleen voor beheerders) zet de gesprekscijfers van een periode in een PDF in je eigen
huisstijl. Download hem meteen, of laat Kiestoon hem elke dag, week of maand mailen.

![Rapportages](shot:reports)

## Een rapport samenstellen

1. Klik **Nieuw rapport** en geef het een naam, bijvoorbeeld *Maandrapport directie*.
2. Kies de **Periode**: vandaag, gisteren, deze week, vorige week, deze maand, vorige maand of je eigen datums onder
   **Aangepast**. Met **Vergelijk met de periode ervoor** laat elk cijfer zien hoeveel het gestegen of gedaald is.
3. Onder **Welke gesprekken** beperk je het rapport tot bepaalde **nummers**, **wachtrijen** of **medewerkers**. Laat
   ze op *alle* staan voor het hele bedrijf.
4. Vink de **Onderdelen** aan die je wilt en sleep ze in de volgorde waarin ze in de PDF moeten staan.
5. Kies de **Taal van het rapport** (Nederlands of Engels) en klik **Opslaan**.

Het **Voorbeeld** rechts is de echte PDF en volgt elke wijziging. **PDF downloaden** slaat hem op, **CSV** geeft
dezelfde gesprekken als spreadsheet: één regel per gesprek met de richting, het resultaat, wacht- en beltijd, wie
opnam en of een gemiste beller is teruggebeld.

## Onderdelen

| Onderdeel | Wat je ziet |
| --- | --- |
| **Samenvatting** | Totaal gebeld, opgenomen, niet opgenomen, gemiddelde wachttijd en totale beltijd, met een korte tekst en een ring van opgenomen en niet opgenomen gesprekken |
| **Gesprekken per dag** | Een staafgrafiek van opgenomen en niet opgenomen gesprekken per dag (per uur bij één dag, per week of maand bij lange periodes) |
| **Drukste momenten** | Een heatmap per weekdag en uur |
| **Inkomend, uitgaand en intern** | De verdeling per richting met de beltijd |
| **Per inkomend nummer** | Hoe vaak elk van je nummers gebeld is, waar het naartoe gaat en hoeveel gesprekken zijn opgenomen |
| **Per medewerker** | Ontvangen, opgenomen, gemist, zelf gebeld, het gemiddelde gesprek en de totale beltijd |
| **Per wachtrij en servicelevel** | Aangeboden, opgenomen, servicelevel, gemiddelde wachttijd, opgehangen en teruggebeld, per wachtrij |
| **Gemiste gesprekken** | De laatste 40 gemiste gesprekken met de beller, het gebelde nummer en of de beller is teruggebeld (ze staan allemaal in de CSV) |
| **Gesprekskwaliteit** | Gemiddelde MOS en slechte gesprekken per trunk en de zwakste toestellen (zie [Gesprekskwaliteit](call-quality.md)) |
| **Storingsdienst** | Per storingsdienst: wie dienst of reserve had en hoeveel uur, en de gesprekken naar het storingsnummer |

Zo telt Kiestoon:

- Een gesprek is alles wat bij één gesprek hoort, ook als het meerdere toestellen liet overgaan of via een wachtrij liep.
- **Opgenomen** betekent dat een persoon opnam (ook een doorschakeling naar een mobiel nummer). Een gesprek dat in de
  voicemail eindigde telt als **niet opgenomen**; de samenvatting zegt hoeveel daarvan naar de voicemail gingen.
- Een gemiste beller telt als **teruggebeld** als iemand dat nummer daarna heeft gebeld, tot een dag na de periode.

## Opmaak

Onder **Opmaak** stel je de **Bedrijfsnaam** en het **Bedrijfslogo** (PNG of JPEG, maximaal 512 KB) in voor alle
rapporten. De eerste pagina toont ze in een donkere kop met het Kiestoon-logo; onderaan elke pagina staan de datum
waarop hij gemaakt is, het paginanummer en *Powered by RHIS*.

## Een rapport inplannen

Klik **Inplannen** om het open rapport via je eigen [mailserver](mail.md) te laten mailen.

![Een rapport inplannen](shot:report-schedule)

| Hoe vaak | Wordt verstuurd | Gaat over |
| --- | --- | --- |
| **Dagelijks** | elke dag (of alleen op werkdagen) op de tijd die je kiest | die dag tot het verzendmoment |
| **Wekelijks** | op de dag en tijd die je kiest | de vorige week, maandag tot en met zondag |
| **Maandelijks** | op de 1e op de tijd die je kiest | de vorige maand |

- **Ontvangers**: een of meer e-mailadressen.
- **Onderwerp**: `{period}` wordt vervangen door de periode, bijvoorbeeld *Maandrapport – november 2026*.
- **Bijlagen**: de PDF, en als je wilt de cijfers per gesprek als CSV.
- **Niet versturen als er niets gebeld is** slaat lege rapporten over, bijvoorbeeld op een sluitingsdag.
- **Nu naar mij sturen** mailt het rapport naar je eigen adres (in te stellen onder [Gebruikers](users.md)).
- Een rapport dat niet bezorgd kan worden, wordt niet elke minuut opnieuw geprobeerd: het wacht op zijn volgende
  verzendmoment. Het [maillogboek](mail.md) laat zien wat er misging.

De lijst links laat zien wanneer elk rapport verstuurd wordt. **Niet meer versturen** bewaart het rapport maar stopt
de mails.

Geplande rapportages die je in eerdere versies op de instellingenpagina van het wallboard maakte, zijn vanzelf hierheen
verhuisd, met de bijbehorende onderdelen.
