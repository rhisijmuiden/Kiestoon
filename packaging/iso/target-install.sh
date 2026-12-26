#!/bin/sh
# Runs inside the new system at the end of the installation (called by 12kiestoon in the installer).
# Installs Kiestoon from the disc, without using the network.
#   target-install.sh <mounted disc>
set -eu
DISC="$1"
export DEBIAN_FRONTEND=noninteractive
LIST=/tmp/kiestoon-iso.list
trap 'rm -f "$LIST"' EXIT

# trusted=yes: the packages were checked against Debian's signatures when the disc was made, and the
# disc has a signed checksum itself.
cat >"$LIST" <<SRC
deb [trusted=yes] file:$DISC trixie main non-free-firmware
deb [trusted=yes] file:$DISC/kiestoon ./
SRC
disc_apt() {
  apt-get -o "Dir::Etc::sourcelist=$LIST" -o Dir::Etc::sourceparts=- -o APT::Sandbox::User=root \
    -o Dpkg::Options::=--force-confold -y "$@"
}
disc_apt update
disc_apt dist-upgrade

GUEST=""
case "$(systemd-detect-virt --vm 2>/dev/null || true)" in
  kvm | qemu) GUEST=qemu-guest-agent ;;
  vmware) GUEST=open-vm-tools ;;
  microsoft) GUEST=hyperv-daemons ;;
esac
# shellcheck disable=SC2086
disc_apt install kiestoon kiestoon-asterisk openssh-server unattended-upgrades less nano jq zstd logrotate $GUEST
# Optional parts: on the disc when the release has them.
for p in kiestoon-sounds-nl kiestoon-speech; do
  if apt-cache -o "Dir::Etc::sourcelist=$LIST" -o Dir::Etc::sourceparts=- show "$p" >/dev/null 2>&1; then disc_apt install "$p"; fi
done

# A release candidate follows the testing channel, like install.sh --channel testing.
case "$(cat "$DISC/kiestoon/version")" in
  *-rc*) sed -i 's/^KIESTOON_CHANNEL=.*/KIESTOON_CHANNEL=testing/' /etc/kiestoon/kiestoon.env ;;
esac

# From now on Debian itself is updated over the internet; Debian's security updates install themselves
# (unattended-upgrades). Kiestoon is updated from the portal.
cat >/etc/apt/sources.list <<'SRC'
deb http://deb.debian.org/debian trixie main non-free-firmware
deb http://deb.debian.org/debian trixie-updates main non-free-firmware
deb http://security.debian.org/debian-security trixie-security main non-free-firmware
SRC
cat >/etc/apt/apt.conf.d/20auto-upgrades <<'CONF'
APT::Periodic::Update-Package-Lists "1";
APT::Periodic::Unattended-Upgrade "1";
CONF
# systemd's SSH generator writes an error over the login screen in virtual machines without vsock.
mkdir -p /etc/systemd/system-generators
ln -sf /dev/null /etc/systemd/system-generators/systemd-ssh-generator
apt-get clean
rm -rf /var/lib/apt/lists/*
