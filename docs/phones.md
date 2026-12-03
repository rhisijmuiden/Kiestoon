# Phones and provisioning

Kiestoon configures desk phones for you: accounts, keys, language, time server, phone book and firmware. A phone
only needs to know where Kiestoon is. You then link it to an extension in the portal.

![Phones & provisioning](shot:phones)

## Supported brands

| Brand | Models | Status |
| --- | --- | --- |
| **Yealink** | T3x, T41/T42, T46S/T48S, T4xU, T5xW, with EXP40, EXP43 and EXP50 modules | Tested |
| **Snom** | D7xx, D8xx, with D7 module | Tested |
| **Grandstream** | GRP26xx, GXP2170, with GBX20 module | Built after the vendor documentation |
| **Fanvil** | X3U, X4U, X5U and more | Built after the vendor documentation |
| **Gigaset** | N670 / N870 IP PRO DECT, with several handsets | Built after the vendor documentation |
| **Poly** | VVX, Edge E | Built after the vendor documentation |
| **Htek**, **Akuvox**, **Cisco 8800** (3PCC firmware) | | Built after the vendor documentation |

Brands marked "built after the vendor documentation" have not been tested on a real device yet. Let us know when
something does not work.

## 1. Switch provisioning on

Open **Phones & provisioning** and click **Provisioning settings**:

| Field | What |
| --- | --- |
| **Provisioning on** | Phones may fetch their configuration |
| **Server address for phones** | Host name or IP address phones use to reach Kiestoon |
| **Username / Password** | Protect the provisioning address. Generated; keep them private |
| **Phone admin password** | Replaces the factory password of the phone's own web interface: **Unique per phone** (default) or **Same for all phones**. See below |
| **Time server** | NTP server for the phones, for example `nl.pool.ntp.org` |
| **Language** | Language on the phone display. **Like the system** follows the [caller language](settings.md#caller-language) |

The card then shows the **provisioning URLs** to copy:

- `http://user:password@<server>:8080/prov/` for Yealink, Grandstream, Fanvil, Poly, Htek, Akuvox and Cisco,
- the same address with `snom{model}.htm` for Snom,
- the same address with `gigaset/` for the Gigaset base station.

## 2. Point the phones at Kiestoon

Pick what suits your network:

- **DHCP option 66** on your router or DHCP server, with the URL above. New phones find Kiestoon by themselves.
  Step-by-step guides for MikroTik, Windows Server, UniFi, pfSense, OPNsense, FortiGate, DrayTek, FRITZ!Box and
  Linux are in [DHCP for phone provisioning](dhcp.md), and on the **DHCP setup** tab in the portal.
- **By hand** in the phone's web interface (*Auto provisioning* / *Setting server*).
- **Zero-touch** through the vendor's redirection service, also for phones outside the office. See below.

## 3. Link a phone to an extension

A phone that asks for its configuration, but whose MAC address is unknown, appears under **Waiting for an
extension**, with its brand and model recognised from what it sent. Choose an extension and click **Link**.

Kiestoon writes the configuration and sends the vendor's SIP NOTIFY (check-sync; resync for Cisco), so a registered
phone fetches its new configuration within seconds. A phone that is not registered yet picks it up at its next
provisioning check or right away after a reboot.

You can also add a phone in advance with **Add phone** (MAC address from the label at the back, model, extension
and label), move a phone to another extension, or unlink it. **Fetch configuration now** asks a phone to reload.
**Preview config** shows the exact file the phone gets.

## Multi-handset DECT (Gigaset)

A Gigaset N670 or N870 base station carries several handsets. Handset 1 uses the extension of the phone; give each
further handset its own extension under **Handsets**.

## Phone admin password

Provisioning replaces the factory password of every phone's own web interface (such as `admin` / `admin`). With
**Unique per phone** (the default) Kiestoon makes a strong password for each phone; with **Same for all phones**
every phone gets the password you enter under **Provisioning settings**.

Click the key icon of a phone in the list to see the user name (`admin`) and password, copy them and open the
phone's web interface. A badge shows whether the phone already has the password: it gets it on its next check
(after a reboot, a **Resync** or at night). **New password** makes a new one for that phone. Every look at a
password and every new password is written to the audit log.

## Open the web interface with one click

The **sign-in icon** (arrow into a door) in the phone list opens the phone's own web interface in a new tab, already
signed in with its admin password. You do not need to look the password up or type it.

- Kiestoon serves the phone through its own gateway on port **8444**, so it also works when your computer cannot
  reach the phone directly (another network, VPN, working from home). It uses the portal's address and scheme: on
  `https://pbx.example.com` it opens `https://pbx.example.com:8444`.
- Phones with HTTP sign-in (Snom, Fanvil, Cisco and others) are signed in by Kiestoon itself. On phones with a
  sign-in page (Yealink, Grandstream, Gigaset, Poly) Kiestoon fills in the user name and password and clicks
  **Login** for you. A badge at the bottom right shows **Signed in via Kiestoon**, with **Close** to end the session.
- The icon is grey until Kiestoon has seen the phone (its address comes from its last configuration fetch).
- Only administrators can use it. Each link works once, for one minute; a session ends after 20 minutes without use.
  Every opening is written to the audit log. One phone at a time per browser.
- If sign-in fails, the phone probably does not have the provisioned password yet: restart it or use **Resync**.
- The firewall opens port 8444 for the same networks as the portal. Switch the gateway off with
  `KIESTOON_PHONEWEB_LISTEN=off` in `/etc/kiestoon/kiestoon.env`, or move it to another port.

## Firmware

On the **Firmware** tab, upload the firmware once (or download it from a link to the vendor's site) and choose the
models it is for. A `.zip` is unpacked. Click **Roll out to phones**: phones of those models install it on their
next check, usually at night or after a reboot. Phones fetch it from Kiestoon (`/prov/fw/<random token>/`), so they
need no internet access.

!!! warning
    Only choose models a file is meant for. A wrong file can make a phone unusable.

### Newest firmware from the vendor

Above the firmware list, **Newest firmware** shows every phone model in use, the versions its phones run (read from
the phone's user agent) and the newest version the vendor offers. Kiestoon looks this up:

- **Grandstream**: on Grandstream's public firmware page.
- **Other brands**: in the Kiestoon firmware catalog
  ([`packaging/firmware/catalog.json`](https://github.com/rhisijmuiden/Kiestoon/blob/testing/packaging/firmware/catalog.json)),
  with official download links of the vendors. Yealink, Snom and Poly have no public list Kiestoon can read, so this
  catalog is kept by hand. A model without an entry shows **No source**.

Click **Roll out** to download the newest version from the vendor and roll it out to all models it is meant for.
A checksum in the catalog must match the download. Under **Automatic updates** choose:

| Setting | What happens every night at 04:00 |
| --- | --- |
| **Off** | Nothing |
| **Check and notify** (default) | Kiestoon checks and mails the notification address once per new version |
| **Roll out automatically** | Kiestoon downloads new firmware and rolls it out by itself, and mails what it did |

You can point Kiestoon to your own catalog (same format) with **Catalog address**.

## Dutch on phones without Dutch on board

Phones show the language you set under **Provisioning settings**. Some Yealink models have no Dutch in their firmware:
the T41P, T41S, T42G, T42S, T46S and T48S. Yealink lets these phones load a custom language pack instead.

1. Get a Dutch language pack for the model: a screen pack named like `014.GUI.Dutch.lang` (a `.txt` that starts with
   `[ lang ]` works too), optionally a web interface pack (`.js`). A zip holding them is fine; boot logos and sample
   configurations in it are skipped.
2. On the **Firmware** tab, under **Phone language packs**, click **Upload language pack**. The pack is assigned to the
   models without Dutch at once; click the pencil to change the models.
3. On their next provisioning, the phones download the pack from Kiestoon (`gui_lang.url`) and switch to it
   (`lang.gui`). Phones of other models are not affected, and phones set to English load no pack.

The newest pack assigned to a model counts. Kiestoon does not ship a Dutch pack itself: the packs that are shared
online come without a license to pass them on.

## Zero-touch provisioning

On the **Zero-touch** tab, Kiestoon shows the address to register with the vendor's redirection service. A new
phone then asks that service where its settings are and configures itself out of the box, also at home.

- **Yealink RPS** works automatically: enter an AccessKey ID and secret from the Yealink Device Management portal
  (*API*). Phones are registered and removed when you add or delete them.
- **Snom SRAPS, Grandstream GDMS, Fanvil FDPS, Htek, Poly, Gigaset and Cisco** have no public API. Sign in to their
  portal, enter the server address shown, and import the MAC addresses with the **MAC list (CSV)** export.

Phones outside your network need HTTPS: switch on [internet access](internet.md) or set a public address.

## Ringtones

On the **Ringtones** tab you choose how desk phones ring, for the whole phone system:

- **Internal calls**: when a colleague calls (also through a ring group, queue or on-call team).
- **External calls**: the default for callers from outside.
- **Ringtone per incoming number**: every number of your trunks, with the route it goes to. A number with its own
  ringtone rings with that tone, wherever the call goes (an extension, a ring group, a queue). Numbers in a row form
  a number block: set the block in one go and open it to give single numbers another ringtone.

Choose one of the built-in ringtones (Ringtone 1 to 8), **Phone default** (the ringtone set on the phone itself) or
one of your own. Under **Own ringtones** upload an audio file (wav, mp3, …) of at most 30 seconds; the browser
converts it to 8 kHz WAV.

![Ringtones](shot:phone-ringtones)

How it works: Kiestoon tags each call with an `Alert-Info` header (`info=kt-ring<n>`). Provisioning tells the phones
which ringtone belongs to each tag, so nothing has to be set on the phone. At most 10 different ringtones can be in
use at once. A phone downloads an own ringtone from Kiestoon (`/prov/rt/<random token>/`) with its configuration,
one file per configuration fetch; **Update phones now** asks the phones to fetch it once per own ringtone.

!!! note
    Only Yealink phones play these ringtones for now. Other brands ring with their own ringtone.

## Keys and expansion modules

Every phone has a visual key editor with extra lines, BLF, speed dials, parking, intercom and expansion modules. That
has its own chapter: [Phone keys and modules](phone-keys.md).
