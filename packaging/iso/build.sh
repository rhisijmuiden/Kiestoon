#!/bin/bash
# Builds the Kiestoon appliance ISO: the official Debian 13 installer with Kiestoon and every package
# it needs on the disc, so a machine installs without internet access. Run it in Debian 13:
#
#   docker run --rm -v "$PWD:/src" -w /src debian:trixie packaging/iso/build.sh <output-dir> \
#     dist/kiestoon_*_amd64.deb dist/kiestoon-asterisk_*_amd64.deb dist/kiestoon-sounds-nl_*_all.deb dist/kiestoon-speech_*_amd64.deb
#
# CACHE_DIR: where the Debian image is kept between builds (default: a temporary directory).
# Result: <output-dir>/kiestoon-<version>-appliance-amd64.iso (BIOS, UEFI and Secure Boot; CD or USB stick).
set -euo pipefail

usage="usage: build.sh <output-dir> <kiestoon.deb> <kiestoon-asterisk.deb> [more .deb files]"
OUT="${1:?$usage}"
shift
[ $# -ge 2 ] || { echo "$usage" >&2; exit 1; }
mkdir -p "$OUT"
OUT="$(readlink -f "$OUT")"
DEBS=()
for d in "$@"; do DEBS+=("$(readlink -e "$d")"); done
HERE="$(cd "$(dirname "$0")" && pwd)"
# shellcheck source=packaging/iso/VERSION
. "$HERE/VERSION"
[ "$(id -u)" = "0" ] || { echo "run as root (in a Debian 13 container)" >&2; exit 1; }
grep -q '^VERSION_CODENAME=trixie' /etc/os-release || { echo "run this in Debian 13 (trixie)" >&2; exit 1; }

export DEBIAN_FRONTEND=noninteractive
apt-get update -qq
apt-get install -y -qq --no-install-recommends apt-utils ca-certificates cpio curl xorriso >/dev/null

WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT
CACHE_DIR="${CACHE_DIR:-$WORK/cache}"
mkdir -p "$CACHE_DIR"

VERSION=""
for d in "${DEBS[@]}"; do
  [ "$(dpkg-deb -f "$d" Package)" = kiestoon ] && VERSION="$(dpkg-deb -f "$d" Version)"
done
[ -n "$VERSION" ] || { echo "no kiestoon package given" >&2; exit 1; }
VERSION="${VERSION//\~/-}" # 0.1.0~rc.1 -> 0.1.0-rc.1 in the file name

# ---- the Debian installer image -------------------------------------------------
BASE="$CACHE_DIR/debian-$DEBIAN_VERSION-amd64-netinst.iso"
sum_ok() { echo "$DEBIAN_SHA256  $BASE" | sha256sum -c --status - 2>/dev/null; }
if ! sum_ok; then
  echo "==> downloading the Debian $DEBIAN_VERSION installer"
  # Older point releases move from "release" to "archive".
  for dir in debian-cd cdimage/archive; do
    curl -fsSL --retry 3 -o "$BASE" "https://cdimage.debian.org/$dir/$DEBIAN_VERSION/amd64/iso-cd/${BASE##*/}" && break
  done
  sum_ok || { rm -f "$BASE"; echo "the Debian image does not match the checksum in packaging/iso/VERSION" >&2; exit 1; }
fi
CD="$WORK/cd"
mkdir -p "$CD"
xorriso -osirrox on -indev "$BASE" -extract / "$CD" >/dev/null 2>&1
chmod -R u+w "$CD"

# ---- the packages ---------------------------------------------------------------
echo "==> collecting packages"
NEW="$WORK/new" # the files that are added to or replaced on the disc
POOL="$NEW/kiestoon/pool"
mkdir -p "$POOL/partial"
printf '%s\n' \
  'deb http://deb.debian.org/debian trixie main non-free-firmware' \
  'deb http://deb.debian.org/debian trixie-updates main non-free-firmware' \
  'deb http://deb.debian.org/debian-security trixie-security main non-free-firmware' >"$WORK/sources.list"
mkdir -p "$WORK/state/lists/partial"
: >"$WORK/status"
# An apt that thinks nothing is installed: it resolves Kiestoon down to libc. All downloads are
# checked against Debian's signatures here, because the disc itself is not signed.
APT=(-o "Dir::State=$WORK/state" -o "Dir::State::status=$WORK/status" -o "Dir::Etc::sourcelist=$WORK/sources.list"
  -o Dir::Etc::sourceparts=- -o "Dir::Cache::archives=$POOL" -o "Dir::Cache::pkgcache=" -o "Dir::Cache::srcpkgcache="
  -o APT::Sandbox::User=root)
# --error-on=any: without the security repository there must be no disc (apt only warns by default).
apt-get "${APT[@]}" update -qq --error-on=any
mapfile -t EXTRA < <(sed 's/#.*//' "$HERE/packages" | xargs -n1)
apt-get "${APT[@]}" install -y -qq --download-only "${DEBS[@]}" "${EXTRA[@]}" >/dev/null

# Newer versions of what is on the Debian disc (security fixes since the point release).
find "$CD/pool" -name '*.deb' -exec dpkg-deb -f {} Package \; | sort -u >"$WORK/names"
(cd "$CD" && apt-ftparchive packages pool) | awk '/^Package:/{p=$2} /^Version:/{print p, $2}' | sort -u >"$WORK/on-disc"
xargs apt-cache "${APT[@]}" policy <"$WORK/names" | awk '/^[^ ].*:$/{p=$1; sub(":","",p)} /Candidate:/{print p, $2}' |
  while read -r name candidate; do
    have="$(awk -v p="$name" '$1==p{print $2}' "$WORK/on-disc" | sort -V | tail -n1)"
    if [ "$candidate" != "(none)" ] && dpkg --compare-versions "$candidate" gt "$have"; then echo "$name"; fi
  done >"$WORK/newer"
if [ -s "$WORK/newer" ]; then
  echo "    $(wc -l <"$WORK/newer") packages on the Debian disc have an update"
  (cd "$POOL" && xargs apt-get "${APT[@]}" download -qq <"$WORK/newer")
fi
rm -rf "$POOL/partial" "$POOL/lock"

# What is already on the Debian disc in the same version does not need to be there twice.
find "$CD/pool" -name '*.deb' -printf '%f\n' | while read -r f; do
  # apt writes the epoch into the file name (1%3a2.3), the pool does not.
  find "$POOL" -name "${f%%_*}_*${f#*_}" -print
done | while read -r f; do
  v="$(dpkg-deb -f "$f" Version)"
  if grep -qxF "$(dpkg-deb -f "$f" Package) $v" "$WORK/on-disc"; then rm -f "$f"; fi
done
cp "${DEBS[@]}" "$POOL/"
(cd "$NEW/kiestoon" && apt-ftparchive packages pool >Packages && gzip -9n Packages)
echo "    $(find "$POOL" -name '*.deb' | wc -l) packages, $(du -sh "$POOL" | cut -f1)"

# ---- the installer --------------------------------------------------------------
echo "==> preparing the installer"
cp "$HERE/target-install.sh" "$NEW/kiestoon/"
echo "$VERSION" >"$NEW/kiestoon/version"

# The kernel unpacks several archives in a row, later files win. So the Debian initrd stays as it is
# and ours (answers, install step, house style) comes after it.
mkdir "$WORK/orig" "$WORK/initrd"
(cd "$WORK/orig" && zcat "$CD/install.amd/gtk/initrd.gz" | cpio -idm --quiet --no-absolute-filenames \
  usr/share/themes/Clearlooks/gtk-2.0/gtkrc)
cp -r "$HERE/initrd/." "$WORK/initrd/"
THEME=usr/share/themes/Clearlooks/gtk-2.0/gtkrc
mkdir -p "$WORK/initrd/${THEME%/*}"
# Cool greys and cyan instead of Debian's beige and blue.
sed 's/#275e7e/#0e7490/g; s/#26475b/#155e75/g; s/#ede9e3/#eef2f7/g; s/#efebe5/#eef2f7/g; s/#f9f7f3/#f8fafc/g; s/#dcd4c9/#d5dde8/g; s/#f6f4f1/#f4f7fb/g; s/#f2efeb/#eef2f7/g; s/#e8e5de/#e2e8f0/g' "$WORK/orig/$THEME" >"$WORK/initrd/$THEME"
chmod -R u=rwX,go=rX "$WORK/initrd"
chmod 0755 "$WORK/initrd/kiestoon/early.sh" "$WORK"/initrd/usr/lib/*/*kiestoon*
mkdir -p "$NEW/install.amd/gtk"
cp "$CD/install.amd/gtk/initrd.gz" "$NEW/install.amd/gtk/initrd.gz"
# The archives must start on a 4-byte boundary.
truncate -s %4 "$NEW/install.amd/gtk/initrd.gz"
(cd "$WORK/initrd" && find . -mindepth 1 | LC_ALL=C sort | cpio -o -H newc -R 0:0 --quiet | gzip -9n) >>"$NEW/install.amd/gtk/initrd.gz"

mkdir -p "$NEW/boot/grub/theme" "$NEW/isolinux"
cp "$HERE/boot/isolinux.cfg" "$HERE/boot/splash.png" "$NEW/isolinux/"
cp "$HERE/boot/grub.cfg" "$HERE/boot/grub-background.png" "$NEW/boot/grub/"
cp "$HERE/boot/theme.txt" "$HERE"/boot/kt_*.png "$NEW/boot/grub/theme/"
sed -i "s/@VERSION@/$VERSION/g" "$NEW/isolinux/isolinux.cfg" "$NEW/boot/grub/grub.cfg" "$NEW/boot/grub/theme/theme.txt"

# md5sum.txt is what the installer's integrity check reads.
(cd "$NEW" && find . -type f -print0 | LC_ALL=C sort -z | xargs -0 md5sum) >"$WORK/md5.new"
awk 'NR==FNR{seen[$2]=1; next} !($2 in seen)' "$WORK/md5.new" "$CD/md5sum.txt" | cat - "$WORK/md5.new" >"$NEW/md5sum.txt"

# ---- the disc -------------------------------------------------------------------
TARGET="$OUT/kiestoon-$VERSION-appliance-amd64.iso"
echo "==> writing $TARGET"
rm -f "$TARGET"
# "replay" keeps Debian's boot setup: BIOS, UEFI with the signed boot loader, and USB sticks.
xorriso -indev "$BASE" -outdev "$TARGET" -boot_image any replay -volid KIESTOON -joliet on \
  -map "$NEW" / -chown_r 0 / -- -chgrp_r 0 / -- -commit >"$WORK/xorriso.log" 2>&1 || { cat "$WORK/xorriso.log" >&2; exit 1; }
ls -lh "$TARGET"
