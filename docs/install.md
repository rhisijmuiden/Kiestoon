# Install

Kiestoon runs on **Debian 13 "Trixie"** (amd64 or arm64). Pick one of three ways: the ready-made Proxmox LXC
template, the appliance ISO for an empty server or virtual machine, or the installer on an existing Debian 13. All end with the same result: a running
portal, and the address, user name and password to sign in with. Everything else you set up in the portal.

## What you need

| | Minimum | Comfortable for 50+ users |
| --- | --- | --- |
| CPU | 1 core | 2 cores |
| Memory | 1 GB | 2 GB (4 GB with local speech-to-text) |
| Disk | 8 GB | 20 GB or more for recordings and voicemail |
| Network | A fixed IP address in the office network | Plus a public host name for remote phones and the softphone |

## Option 1: Proxmox LXC template

### Download from URL in Proxmox

Proxmox's own template list (*CT Templates › Templates*) only shows the official Proxmox and TurnKey appliances, and you
cannot add other sources to it. Proxmox can download any template from a URL, though:

1. In Proxmox, open *your storage (for example `local`) › CT Templates › **Download from URL***.
2. Paste this URL, click **Query URL** and then **Download**:

    ```text
    https://github.com/rhisijmuiden/Kiestoon/releases/latest/download/kiestoon-debian-13-amd64.tar.zst
    ```

    !!! note "Until the first stable release"
        `latest` only points to stable releases. Until there is one, use the URL of the newest release candidate,
        for example `https://github.com/rhisijmuiden/Kiestoon/releases/download/v0.7.0-rc.28/kiestoon-debian-13-amd64.tar.zst` (on the [releases](https://github.com/rhisijmuiden/Kiestoon/releases) page, copy the link
        of `kiestoon-debian-13-amd64.tar.zst`). Kiestoon Edge: `kiestoon-edge-debian-13-amd64.tar.zst`.

3. Click **Create CT**. Pick the template, keep *Unprivileged container* and *Nesting* on, and start with 1 CPU,
   1 GB RAM and 8 GB disk. Give it a fixed IP address (or a DHCP reservation).
4. Start the container and open its **Console**. Above the login prompt it shows only what you need:

    ```text
      Kiestoon portal: http://192.168.1.20:8080
      Username:        admin
      Password:        k7Rm-Xq4T-9fwP-Lh2c
    ```

5. Open the URL, sign in, and [continue in the portal](first-setup.md).

### In one command on the Proxmox host

Open a shell on the Proxmox host (*node › Shell*) and run:

```sh
bash -c "$(curl -fsSL https://raw.githubusercontent.com/rhisijmuiden/Kiestoon/testing/proxmox/kiestoon-lxc.sh)"
```

The script finds the newest release, downloads the LXC template to the template storage (`local` by default) and
checks its SHA-256 checksum. It then shows a summary, creates an unprivileged container (1 CPU, 1 GB RAM, 8 GB disk,
DHCP on `vmbr0`), starts it and prints the URL, user name and password.

Useful options:

| Option | What it does |
|---|---|
| `--download-only` | Only put the template in *CT Templates*; create the container yourself |
| `--edge` | Use the [Kiestoon Edge](edge.md) template instead |
| `--ip 192.168.1.20/24 --gateway 192.168.1.1` | Fixed IP address instead of DHCP |
| `--id 120 --hostname pbx` | Container ID and host name |
| `--storage local-zfs --disk 16` | Storage and size of the root disk |
| `--cores 2 --memory 2048` | CPU and memory |
| `--bridge vmbr1 --vlan 20` | Network bridge and VLAN tag |
| `--channel testing` / `--version v0.7.0-rc.26` | Release channel or a fixed version |
| `--ssh-key ~/.ssh/id_ed25519.pub` | Put an SSH key on the container |
| `--yes` | Do not ask for confirmation |

Pass options after `--`, for example:

```sh
bash -c "$(curl -fsSL https://raw.githubusercontent.com/rhisijmuiden/Kiestoon/testing/proxmox/kiestoon-lxc.sh)" -- --ip 192.168.1.20/24 --gateway 192.168.1.1
```

### By hand

1. Download `kiestoon-<version>-debian-13-amd64.tar.zst` from the
   [releases](https://github.com/rhisijmuiden/Kiestoon/releases) on GitHub.
2. In Proxmox, open *your storage › CT Templates › Upload* and upload the file.
3. Create a container from the template. Unprivileged is fine. Start with 1 CPU, 1 GB RAM and 8 GB disk, and give
   it a fixed IP address (or a DHCP reservation).
4. Start the container. The console shows the URL, user name and password.

!!! note "Testing channel"
    Release candidates (`vX.Y.Z-rc.N`) come with a template too. A container made from an rc template follows the
    **testing** channel; a stable template follows **production**. You can switch later, see [Updates](updates.md).

## Option 2: appliance ISO

The ISO is the official Debian 13 installer with Kiestoon and everything it needs already on it. Use it for a server,
a mini PC or a virtual machine (Proxmox VM, VMware, Hyper-V, VirtualBox) that has no Debian yet. The installation needs
**no internet access** and works with BIOS and UEFI, with Secure Boot on. It is for amd64 (64-bit Intel and AMD).

1. Download `kiestoon-<version>-appliance-amd64.iso` (about 1.2 GB) from the
   [releases](https://github.com/rhisijmuiden/Kiestoon/releases) and connect it to the virtual machine as CD, or write
   it to a USB stick with [balenaEtcher](https://etcher.balena.io/) or Rufus (choose *DD image* mode).
2. Start the machine from it and choose **Install Kiestoon**. For a phone system a fixed IP address is best: choose
   **Install Kiestoon, fixed IP address** to type it in, or make a DHCP reservation in your router.
3. Answer the questions: your location and keyboard, a password for `root` (the administrator of the machine itself,
   not of the portal), and the disk when there is more than one.

    !!! danger "The chosen disk is erased"
        The installer uses the whole disk. It shows which one and asks for confirmation before it writes anything.
        If the disk already has a system with LVM or RAID on it, it asks first whether that may be removed.

4. Everything else goes by itself. Remove the disc or USB stick when the installer says so, and let the machine restart.
5. The screen shows the address, user name and password of the portal above the login prompt. Open the address,
   sign in, and [continue in the portal](first-setup.md).

*More options* in the boot menu has an installation with your own partitions, for RAID or disk encryption, and a rescue
mode.

Good to know:

- To check the download, compare its SHA-256 checksum with the one in `SHA256SUMS` on the same release page.
- Debian's security updates install themselves every day; the machine does not restart by itself. Kiestoon is updated from the portal, see [Updates](updates.md).
- SSH is on, but `root` cannot sign in over SSH with a password. Sign in on the screen of the machine and put your key in
  `/root/.ssh/authorized_keys`.
- An ISO of a release candidate follows the **testing** channel.

## Option 3: Debian 13 server or VM

Run the installer as root on a clean Debian 13 machine:

```sh
curl -fsSL https://raw.githubusercontent.com/rhisijmuiden/Kiestoon/testing/install.sh | sudo bash
```

To follow the testing channel (release candidates):

```sh
curl -fsSL https://raw.githubusercontent.com/rhisijmuiden/Kiestoon/testing/install.sh | sudo bash -s -- --channel testing
```

!!! note ""
    Until the first stable release, only the testing channel has releases, so use `--channel testing` for now.

Installer options:

| Option | What it does |
| --- | --- |
| `--channel production|testing` | Update channel to follow (default `production`) |
| `--version vX.Y.Z` | Install exactly this release instead of the newest |
| `--deb`, `--asterisk-deb`, `--sounds-deb`, `--speech-deb` | Install local packages (for development) |
| `--dry-run` | Only show which release would be installed, change nothing |

The installer adds the packages `kiestoon` (portal and API), `kiestoon-asterisk` (Asterisk 22 LTS, built for
Kiestoon), `kiestoon-sounds-nl` (Dutch voice prompts) and the services `kiestoon-helper` (a small root helper for
the firewall, backups and tunnels) and `kiestoon-updater`. It works the same on hardware, in a virtual machine or in
a container. At the end it prints only what you need:

```text
Kiestoon v0.7.0 is installed.
  URL:      http://192.168.1.20:8080
  Username: admin
  Password: k7Rm-Xq4T-9fwP-Lh2c
```

## Open the portal

| Address | When |
| --- | --- |
| `http://<server>:8080` | Always, in your own network |
| `https://<server>:8443` | Same portal over HTTPS with a self-signed certificate. Needed for the browser softphone (microphone) |
| `https://<your domain>` | After you switch on [internet access](internet.md) (Let's Encrypt on port 443) |

The password is generated for each installation. Lost it before the first sign-in? Show it again on the server:

```sh
sudo kiestoon initial-admin
```

At the first sign-in you choose your own password; the generated one then stops working and is no longer shown.

## Ports

Open these in a firewall in front of Kiestoon. The [firewall page](firewall.md) in the portal opens exactly these on
the server itself.

| Port | What |
| --- | --- |
| 8080/tcp, 8443/tcp | Portal (HTTP, HTTPS) and phone provisioning (`/prov/`) |
| 80/tcp, 443/tcp | Only with internet access switched on (Caddy, Let's Encrypt) |
| 5060/udp+tcp, 5061/tcp | SIP, SIP over TLS |
| 10000-20000/udp | Audio (RTP) |
| 51820/udp | WireGuard for branch offices and linked systems (only when switched on) |
| 51821/udp | WireGuard between the two nodes of a high-availability pair (only when switched on) |
| 389/tcp, 636/tcp | LDAP phone book, own network only (only when switched on) |

## Where things live

| Path | What |
| --- | --- |
| `/etc/kiestoon/kiestoon.env` | Settings: listen port, data directory, default channel |
| `/var/lib/kiestoon/` | All state: database, generated Asterisk config, voicemail, recordings, faxes, mail queue |
| `/etc/asterisk/` | Static Asterisk config that includes the generated files. Do not edit by hand |
| `/var/lib/kiestoon-backups/` | Automatic backups made before every update (the newest 5 are kept) |

!!! info "One rule behind everything"
    All state lives in `/var/lib/kiestoon`, and every generated configuration (Asterisk, firewall, provisioning) can
    be rebuilt from the database. That keeps backups, restores and high availability simple.

Next: [first setup](first-setup.md).
