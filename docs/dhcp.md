# DHCP for phone provisioning

With a DHCP option, a new or reset desk phone finds Kiestoon by itself as soon as it is plugged in: the router tells
the phone where its configuration is. This page shows how to set that option on the most used routers and DHCP
servers.

The portal does the same with the real address of your server already filled in: open **Phones & provisioning**,
tab **DHCP setup**, tick which phones are in your network and pick your router. You can copy every value and command
from there.

![DHCP setup](shot:phone-dhcp)

## Which options

| Option | Used by | Value (type text) |
| --- | --- | --- |
| **66** | Yealink, Grandstream, Fanvil, Htek, Akuvox, Cisco 8800 (3PCC) and Poly | `http://<user>:<password>@<server>:8080/prov/` |
| **66** (Snom) | Snom D7xx and D8xx | `http://<user>:<password>@<server>:8080/prov/snom{model}.htm` |
| **160** | Poly VVX and Edge E: checked before option 66 | the same address as option 66 |
| **114** | Gigaset N670 / N870 IP PRO base station: preferred over option 66 | `http://<user>:<password>@<server>:8080/prov/gigaset/` |

You find the exact address, with user name and password, on the **Phones** tab under **Automatic provisioning**.
Always set the value as **text** (string), never as an IP address or hex.

Snom needs its own address in option 66. With Snom and other brands in one network, give the Snom phones their own
network (VLAN), or enter the address on the Snom phone itself.

!!! warning "The address contains a password"
    DHCP gives the provisioning address, including its password, to every device in the network. Best practice: put
    the phones in their own network (voice VLAN) and set the option only there.

## MikroTik

For RouterOS 7 (hEX, RB5009, CCR, CHR). Open **WinBox** or WebFig, click **New Terminal** and paste:

```
/ip dhcp-server option
add name=kiestoon-66 code=66 value="'http://<user>:<password>@<server>:8080/prov/'"
add name=kiestoon-160 code=160 value="'http://<user>:<password>@<server>:8080/prov/'"
/ip dhcp-server option sets
add name=kiestoon options=kiestoon-66,kiestoon-160
/ip dhcp-server network
set [find address="192.168.1.0/24"] dhcp-option-set=kiestoon
```

- Replace `192.168.1.0/24` with your phone network (`/ip dhcp-server network print` lists them).
- The single quotes inside the double quotes matter: they make RouterOS send the value as text.
- Check under **IP › DHCP Server › Options**, and under **Networks** that your network has **DHCP Option Set**
  **kiestoon**.

## Windows Server

For the DHCP role on Windows Server 2016 to 2025. Option 66 is built in.

1. Open **DHCP** (Server Manager › Tools › DHCP) and expand your server › **IPv4**.
2. Only for option 160 or 114: right-click **IPv4 › Set Predefined Options… › Add…**. Name `Provisioning URL`,
   data type **String**, code `160` (or `114`).
3. Open the scope of your phone network › **Scope Options**, right-click › **Configure Options…**.
4. Tick **066 Boot Server Host Name** and paste the address under **String value**. Do the same for 160 or 114.

Or in PowerShell as administrator (`-ScopeId` is the network address of the scope):

```powershell
Add-DhcpServerv4OptionDefinition -OptionId 160 -Name "Provisioning URL" -Type String
Set-DhcpServerv4OptionValue -ScopeId 192.168.1.0 -OptionId 66 -Value "http://<user>:<password>@<server>:8080/prov/"
Set-DhcpServerv4OptionValue -ScopeId 192.168.1.0 -OptionId 160 -Value "http://<user>:<password>@<server>:8080/prov/"
```

**Server Options** instead of **Scope Options** gives the option to every scope. With DHCP failover, define options
160 and 114 on both servers.

## UniFi

For UniFi gateways (Cloud Gateway, Dream Machine, UXG, USG) in the UniFi Network application.

1. Open **Settings › Networks** and click the network of your phones (for example **Default** or your voice VLAN).
2. In the **DHCP** part, open **DHCP Service Management** or **Show options** (older versions: set **Advanced** to
   **Manual** first).
3. Fill in **TFTP Server** (option 66) with the address.
4. For option 160 or 114, add a custom DHCP option with that code, type **Text**.
5. Click **Apply Changes**.

Does the TFTP Server field refuse the full address? Add option 66 as a custom DHCP option with type **Text** instead.

## pfSense

1. **Services › DHCP Server**, pick the interface of your phones.
2. Under **Other DHCP Options**, click **Display Advanced** next to **TFTP Server** and fill in the address.
3. For option 160 or 114: **Additional BOOTP/DHCP Options › Display Advanced › Add Option**, type **Text** (not
   String: with String you must add the quotes yourself).
4. Click **Save**.

With the Kea DHCP backend some versions do not offer additional options. The TFTP Server field still works, and Poly
phones also read option 66.

## OPNsense

Use the DHCP service that hands out addresses in your network:

- **Dnsmasq** (Services › Dnsmasq DNS & DHCP › **DHCP options**): **+**, type **Set**, option
  **tftp-server-name [66]**, the interface of your phones and the address.
- **ISC DHCPv4** (Services › ISC DHCPv4 › your interface): **TFTP server**, plus **Additional Options** for 160 or
  114 with type **Text**.
- **Kea DHCPv4** (Services › Kea DHCP › Kea DHCPv4 › **Subnets**): edit your subnet and fill in **TFTP server**.

Click **Save** and **Apply**.

## FortiGate

In the GUI: **Network › Interfaces**, edit the interface of your phones, **DHCP Server › Advanced › Additional DHCP
Options › Create New**: code `66`, type **String**, the address. Or in the CLI:

```
config system dhcp server
    edit <id>
        config options
            edit 0
                set code 66
                set type string
                set value "http://<user>:<password>@<server>:8080/prov/"
            next
        end
    next
end
```

`show system dhcp server` lists the ids. The **TFTP server** field takes a host name only, not a full address.

## DrayTek

**LAN › General Setup › Details Page** of the LAN of your phones. Under **DHCP Server Option**: tick **Enable**,
option number `66`, data type **ASCII Character**, paste the address, click **Add** and **OK**.

## FRITZ!Box

A FRITZ!Box cannot send its own DHCP options. Choose one of these ways:

- Switch off its DHCP server (**Home Network › Network › Network Settings › IPv4 Settings**) and let another device
  hand out addresses, such as a Pi-hole or a Windows server.
- Put the phones in their own network behind a router that can send options.
- Enter the address on each phone (*Auto provisioning* / *Setting server*), or use
  [zero-touch provisioning](phones.md#zero-touch-provisioning).

## Linux: dnsmasq, Pi-hole, OpenWrt, ISC dhcpd, Kea

**dnsmasq / Pi-hole** (`/etc/dnsmasq.d/kiestoon.conf`):

```
dhcp-option=66,"http://<user>:<password>@<server>:8080/prov/"
dhcp-option=160,"http://<user>:<password>@<server>:8080/prov/"
```

Pi-hole v6 reads `/etc/dnsmasq.d` only with **misc.etc_dnsmasq_d** on; or use **misc.dnsmasq_lines**.

**OpenWrt**:

```
uci add_list dhcp.lan.dhcp_option='66,http://<user>:<password>@<server>:8080/prov/'
uci commit dhcp
service dnsmasq restart
```

**ISC dhcpd** (`/etc/dhcp/dhcpd.conf`):

```
option kiestoon-160 code 160 = text;
subnet 192.168.1.0 netmask 255.255.255.0 {
  option tftp-server-name "http://<user>:<password>@<server>:8080/prov/";
  option kiestoon-160 "http://<user>:<password>@<server>:8080/prov/";
}
```

**Kea** (`kea-dhcp4.conf`, in `Dhcp4` or a subnet):

```json
"option-def": [{ "name": "kiestoon-160", "code": 160, "type": "string" }],
"option-data": [
  { "name": "tftp-server-name", "data": "http://<user>:<password>@<server>:8080/prov/" },
  { "name": "kiestoon-160", "data": "http://<user>:<password>@<server>:8080/prov/" }
]
```

## Check that it works

1. Restart a phone that has never been set up, or reset it to factory settings. A phone that was set up before keeps
   its old provisioning address.
2. Within a minute it appears on the **Phones** tab under **Waiting for an extension**. Choose an extension and click
   **Link**. See [Phones and provisioning](phones.md#3-link-a-phone-to-an-extension).
3. Nothing shows up? Check on the phone that it received option 66, and look in [Logs](logs.md) whether it asked
   Kiestoon for a file. A phone in another network needs a route to the server on port 8080.
4. DHCP options only arrive with a new lease: restart the phone after changing the router.
