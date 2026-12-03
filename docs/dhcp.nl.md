# DHCP voor provisioning

Met een DHCP-optie vindt een nieuw of gereset bureautoestel Kiestoon vanzelf zodra het wordt aangesloten: de router
vertelt de telefoon waar zijn configuratie staat. Op deze pagina lees je hoe je die optie instelt op de meest
gebruikte routers en DHCP-servers.

Het portaal doet hetzelfde, met het echte adres van je server al ingevuld: open **Telefoons & provisioning**, tabblad
**DHCP-instellingen**, vink aan welke telefoons in je netwerk zitten en kies je router. Elke waarde en elk commando kun
je daar kopiëren.

![DHCP-instellingen](shot:phone-dhcp)

## Welke opties

| Optie | Gebruikt door | Waarde (type tekst) |
| --- | --- | --- |
| **66** | Yealink, Grandstream, Fanvil, Htek, Akuvox, Cisco 8800 (3PCC) en Poly | `http://<gebruiker>:<wachtwoord>@<server>:8080/prov/` |
| **66** (Snom) | Snom D7xx en D8xx | `http://<gebruiker>:<wachtwoord>@<server>:8080/prov/snom{model}.htm` |
| **160** | Poly VVX en Edge E: bekeken vóór optie 66 | hetzelfde adres als optie 66 |
| **114** | Gigaset N670 / N870 IP PRO basisstation: gaat vóór optie 66 | `http://<gebruiker>:<wachtwoord>@<server>:8080/prov/gigaset/` |

Het exacte adres, met gebruikersnaam en wachtwoord, staat op het tabblad **Toestellen** onder **Automatische
provisioning**. Stel de waarde altijd in als **tekst** (string), nooit als IP-adres of hex.

Snom heeft een eigen adres in optie 66 nodig. Met Snom en andere merken in één netwerk: geef de Snom-telefoons een
eigen netwerk (VLAN), of vul het adres op de Snom-telefoon zelf in.

!!! warning "Het adres bevat een wachtwoord"
    DHCP geeft het provisioning-adres, met wachtwoord, aan elk apparaat in het netwerk. Het beste: zet de telefoons in
    een eigen netwerk (spraak-VLAN) en stel de optie alleen daar in.

## MikroTik

Voor RouterOS 7 (hEX, RB5009, CCR, CHR). Open **WinBox** of WebFig, klik op **New Terminal** en plak:

```
/ip dhcp-server option
add name=kiestoon-66 code=66 value="'http://<gebruiker>:<wachtwoord>@<server>:8080/prov/'"
add name=kiestoon-160 code=160 value="'http://<gebruiker>:<wachtwoord>@<server>:8080/prov/'"
/ip dhcp-server option sets
add name=kiestoon options=kiestoon-66,kiestoon-160
/ip dhcp-server network
set [find address="192.168.1.0/24"] dhcp-option-set=kiestoon
```

- Vervang `192.168.1.0/24` door je telefoonnetwerk (`/ip dhcp-server network print` toont ze).
- De enkele aanhalingstekens binnen de dubbele zijn belangrijk: daarmee verstuurt RouterOS de waarde als tekst.
- Controleer onder **IP › DHCP Server › Options**, en onder **Networks** dat bij je netwerk **DHCP Option Set** op
  **kiestoon** staat.

## Windows Server

Voor de DHCP-rol op Windows Server 2016 tot en met 2025. Optie 66 is ingebouwd.

1. Open **DHCP** (Serverbeheer › Hulpprogramma's › DHCP) en klap je server › **IPv4** uit.
2. Alleen voor optie 160 of 114: klik met rechts op **IPv4 › Vooraf gedefinieerde opties instellen… › Toevoegen…**
   (*Set Predefined Options… › Add…*). Naam `Provisioning URL`, gegevenstype **Tekenreeks** (*String*), code `160`
   (of `114`).
3. Open het bereik (*scope*) van je telefoonnetwerk › **Bereikopties**, klik met rechts › **Opties configureren…**.
4. Vink **066 Boot Server Host Name** aan en plak het adres onder **Tekenreekswaarde**. Doe hetzelfde voor 160 of 114.

Of in PowerShell als administrator (`-ScopeId` is het netwerkadres van het bereik):

```powershell
Add-DhcpServerv4OptionDefinition -OptionId 160 -Name "Provisioning URL" -Type String
Set-DhcpServerv4OptionValue -ScopeId 192.168.1.0 -OptionId 66 -Value "http://<gebruiker>:<wachtwoord>@<server>:8080/prov/"
Set-DhcpServerv4OptionValue -ScopeId 192.168.1.0 -OptionId 160 -Value "http://<gebruiker>:<wachtwoord>@<server>:8080/prov/"
```

**Serveropties** in plaats van **Bereikopties** geeft de optie aan elk bereik. Met DHCP-failover maak je opties 160
en 114 op beide servers aan.

## UniFi

Voor UniFi-gateways (Cloud Gateway, Dream Machine, UXG, USG) in de UniFi Network-applicatie.

1. Open **Settings › Networks** en klik op het netwerk van je telefoons (bijvoorbeeld **Default** of je spraak-VLAN).
2. Open in het deel **DHCP** het onderdeel **DHCP Service Management** of **Show options** (oudere versies: zet eerst
   **Advanced** op **Manual**).
3. Vul **TFTP Server** (optie 66) in met het adres.
4. Voor optie 160 of 114 voeg je een eigen DHCP-optie toe met die code, type **Text**.
5. Klik op **Apply Changes**.

Weigert het veld TFTP Server het volledige adres? Voeg optie 66 dan toe als eigen DHCP-optie met type **Text**.

## pfSense

1. **Services › DHCP Server**, kies de interface van je telefoons.
2. Klik onder **Other DHCP Options** op **Display Advanced** naast **TFTP Server** en vul het adres in.
3. Voor optie 160 of 114: **Additional BOOTP/DHCP Options › Display Advanced › Add Option**, type **Text** (niet
   String: bij String moet je zelf aanhalingstekens toevoegen).
4. Klik op **Save**.

Met de Kea-DHCP-backend bieden sommige versies geen extra opties. Het veld TFTP Server werkt dan wel, en Poly-telefoons
lezen ook optie 66.

## OPNsense

Gebruik de DHCP-dienst die in jouw netwerk adressen uitdeelt:

- **Dnsmasq** (Services › Dnsmasq DNS & DHCP › **DHCP options**): **+**, type **Set**, optie
  **tftp-server-name [66]**, de interface van je telefoons en het adres.
- **ISC DHCPv4** (Services › ISC DHCPv4 › je interface): **TFTP server**, plus **Additional Options** voor 160 of 114
  met type **Text**.
- **Kea DHCPv4** (Services › Kea DHCP › Kea DHCPv4 › **Subnets**): bewerk je subnet en vul **TFTP server** in.

Klik op **Save** en **Apply**.

## FortiGate

In de GUI: **Network › Interfaces**, bewerk de interface van je telefoons, **DHCP Server › Advanced › Additional DHCP
Options › Create New**: code `66`, type **String**, het adres. Of in de CLI:

```
config system dhcp server
    edit <id>
        config options
            edit 0
                set code 66
                set type string
                set value "http://<gebruiker>:<wachtwoord>@<server>:8080/prov/"
            next
        end
    next
end
```

`show system dhcp server` toont de id's. Het veld **TFTP server** neemt alleen een hostnaam, geen volledig adres.

## DrayTek

**LAN › General Setup › Details Page** van het LAN van je telefoons. Onder **DHCP Server Option**: vink **Enable**
aan, optienummer `66`, datatype **ASCII Character**, plak het adres, klik op **Add** en **OK**.

## FRITZ!Box

Een FRITZ!Box kan geen eigen DHCP-opties versturen. Kies een van deze manieren:

- Zet de DHCP-server ervan uit (**Thuisnetwerk › Netwerk › Netwerkinstellingen › IPv4-instellingen**) en laat een
  ander apparaat adressen uitdelen, zoals een Pi-hole of een Windows-server.
- Zet de telefoons in een eigen netwerk achter een router die wel opties kan versturen.
- Vul het adres op elke telefoon in (*Auto provisioning* / *Setting server*), of gebruik
  [zero-touch provisioning](phones.md#zero-touch-provisioning).

## Linux: dnsmasq, Pi-hole, OpenWrt, ISC dhcpd, Kea

**dnsmasq / Pi-hole** (`/etc/dnsmasq.d/kiestoon.conf`):

```
dhcp-option=66,"http://<gebruiker>:<wachtwoord>@<server>:8080/prov/"
dhcp-option=160,"http://<gebruiker>:<wachtwoord>@<server>:8080/prov/"
```

Pi-hole v6 leest `/etc/dnsmasq.d` alleen met **misc.etc_dnsmasq_d** aan; of gebruik **misc.dnsmasq_lines**.

**OpenWrt**:

```
uci add_list dhcp.lan.dhcp_option='66,http://<gebruiker>:<wachtwoord>@<server>:8080/prov/'
uci commit dhcp
service dnsmasq restart
```

**ISC dhcpd** (`/etc/dhcp/dhcpd.conf`):

```
option kiestoon-160 code 160 = text;
subnet 192.168.1.0 netmask 255.255.255.0 {
  option tftp-server-name "http://<gebruiker>:<wachtwoord>@<server>:8080/prov/";
  option kiestoon-160 "http://<gebruiker>:<wachtwoord>@<server>:8080/prov/";
}
```

**Kea** (`kea-dhcp4.conf`, in `Dhcp4` of een subnet):

```json
"option-def": [{ "name": "kiestoon-160", "code": 160, "type": "string" }],
"option-data": [
  { "name": "tftp-server-name", "data": "http://<gebruiker>:<wachtwoord>@<server>:8080/prov/" },
  { "name": "kiestoon-160", "data": "http://<gebruiker>:<wachtwoord>@<server>:8080/prov/" }
]
```

## Controleer of het werkt

1. Start een telefoon opnieuw die nog nooit is ingesteld, of zet hem terug naar fabrieksinstellingen. Een telefoon die
   al eerder is ingesteld, houdt zijn oude provisioning-adres.
2. Binnen een minuut staat hij op het tabblad **Toestellen** onder **Wachten op een extensie**. Kies een extensie en
   klik op **Koppelen**. Zie [Telefoons en provisioning](phones.md#3-een-telefoon-aan-een-toestel-koppelen).
3. Verschijnt er niets? Kijk op de telefoon of hij optie 66 heeft gekregen, en kijk in [Logboeken](logs.md) of hij
   Kiestoon om een bestand heeft gevraagd. Een telefoon in een ander netwerk heeft een route naar de server op poort
   8080 nodig.
4. DHCP-opties komen pas mee met een nieuwe lease: start de telefoon opnieuw nadat je de router hebt aangepast.
