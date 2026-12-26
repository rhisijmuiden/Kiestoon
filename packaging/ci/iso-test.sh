#!/bin/bash
# Installs the appliance ISO in a virtual machine without internet access and checks that Kiestoon runs
# after the first boot. Uses KVM when it is there (about 10 minutes, a lot longer without).
#
#   packaging/ci/iso-test.sh dist/kiestoon-*-appliance-amd64.iso [bios|uefi] [work-dir]
#
# Needs qemu-system-x86, qemu-utils, ovmf, xorriso, curl, jq, python3 and socat.
set -euo pipefail
ISO="$(readlink -e "$1")"
FIRMWARE="${2:-bios}"
WORK="${3:-$(mktemp -d)}"
mkdir -p "$WORK"
WORK="$(readlink -f "$WORK")"
PORT="${PORT:-18080}"
ACCEL=(-accel "tcg,thread=multi" -cpu max)
SLOW=8
if [ -w /dev/kvm ]; then ACCEL=(-accel kvm -cpu host); SLOW=1; fi

DISK="$WORK/disk.qcow2"
qemu-img create -q -f qcow2 "$DISK" 10G
FW=()
if [ "$FIRMWARE" = uefi ]; then
  cp /usr/share/OVMF/OVMF_VARS_4M.fd "$WORK/vars.fd"
  FW=(-drive "if=pflash,format=raw,readonly=on,file=/usr/share/OVMF/OVMF_CODE_4M.fd" -drive "if=pflash,format=raw,file=$WORK/vars.fd")
fi
# Always run in the background: exec makes $! the machine itself, so it can be stopped.
# restrict=on: the machine gets an address, but cannot reach the internet or this host.
vm() {
  exec qemu-system-x86_64 -name kiestoon-iso-test -machine q35 "${ACCEL[@]}" -smp 2 -m 2048 "${FW[@]}" \
    -drive "file=$DISK,if=virtio,format=qcow2,cache=unsafe" -display none -vga std \
    -netdev "user,id=n0,restrict=on,hostfwd=tcp:127.0.0.1:$PORT-:8080" -device virtio-net-pci,netdev=n0 \
    -device virtio-serial -chardev "socket,path=$WORK/qga.sock,server=on,wait=off,id=qga0" \
    -device virtserialport,chardev=qga0,name=org.qemu.guest_agent.0 \
    -monitor "unix:$WORK/monitor.sock,server=on,wait=off" "$@"
}
PID=""
trap '[ -z "$PID" ] || kill "$PID" 2>/dev/null || true' EXIT
screenshot() { echo "screendump $WORK/$1.ppm" | socat - "unix-connect:$WORK/monitor.sock" >/dev/null 2>&1 || true; }
fail() {
  echo "FAIL: $*"
  screenshot failed
  sleep 2
  exit 1
}

echo "==> installing ($FIRMWARE)"
# The same start as the first entry of the boot menu, plus answers to the questions a person gets.
xorriso -osirrox on -indev "$ISO" -extract /install.amd/vmlinuz "$WORK/vmlinuz" \
  -extract /install.amd/gtk/initrd.gz "$WORK/initrd.gz" >/dev/null 2>&1
ENTRY="$(xorriso -osirrox on -indev "$ISO" -extract /boot/grub/grub.cfg "$WORK/grub.cfg" >/dev/null 2>&1; sed -n 's|^ *linux /install.amd/vmlinuz \(.*\) ---.*|\1|p' "$WORK/grub.cfg" | head -n1)"
[ -n "$ENTRY" ] || fail "no entry in the boot menu"
installer() {
  vm -cdrom "$ISO" -no-reboot -kernel "$WORK/vmlinuz" -initrd "$WORK/initrd.gz" -append "$ENTRY $ANSWERS --- quiet"
}
# QEMU gives no name server when the internet is blocked, so that needs an answer here as well.
ANSWERS="netcfg/get_nameservers=10.0.2.3 country=NL locale=en_US.UTF-8 keymap=us passwd/root-password=iso-test-only passwd/root-password-again=iso-test-only partman-lvm/confirm=true partman-lvm/confirm_nooverwrite=true finish-install/reboot_in_progress=note"
installer &
PID=$!
for i in $(seq 1 $((120 * SLOW))); do
  kill -0 "$PID" 2>/dev/null || break
  [ $((i % 6)) != 0 ] || screenshot "install-$(printf %04d $((i / 6)))"
  sleep 10
done
! kill -0 "$PID" 2>/dev/null || fail "the installation does not finish (is it asking something? see the screenshots in $WORK)"
PID=""

echo "==> first boot"
vm &
PID=$!
for _ in $(seq 1 $((60 * SLOW))); do curl -fsS -m 5 "http://127.0.0.1:$PORT/api/health" >/dev/null 2>&1 && break; sleep 5; done
curl -fsS -m 10 "http://127.0.0.1:$PORT/api/health" || fail "portal does not answer"
echo

# Runs a command as root in the machine through the QEMU guest agent, prints its output.
# (Not with socat: QEMU drops the answer when the sending side closes first.)
qga() {
  timeout 20 python3 -c 'import socket, sys
s = socket.socket(socket.AF_UNIX)
s.connect(sys.argv[1])
s.sendall(sys.argv[2].encode() + b"\n")
print(s.makefile().readline(), end="")' "$WORK/qga.sock" "$1" || true
}
ct() {
  local pid r=""
  pid="$(qga "$(jq -nc --arg c "$1" '{execute:"guest-exec",arguments:{path:"/bin/bash",arg:["-c",$c],"capture-output":true}}')" | jq -r '.return.pid // empty')"
  [ -n "$pid" ] || return 1
  for _ in $(seq 1 60); do
    r="$(qga "{\"execute\":\"guest-exec-status\",\"arguments\":{\"pid\":$pid}}")"
    [ "$(jq -r '.return.exited' <<<"$r")" = true ] && break
    sleep 1
  done
  jq -r '.return["out-data"] // "", .return["err-data"] // "" | @base64d' <<<"$r"
  [ "$(jq -r '.return.exitcode' <<<"$r")" = 0 ]
}
wait_for() { # <seconds> <what> <command>
  for _ in $(seq 1 $(($1 * SLOW / 5))); do ct "$3" >/dev/null 2>&1 && return 0; sleep 5; done
  ct "$3; systemctl --no-pager --failed; journalctl --no-pager -n 60 -p warning" || true
  fail "$2"
}
wait_for 60 "QEMU guest agent" true
for unit in kiestoon kiestoon-helper asterisk fail2ban ssh; do wait_for 60 "$unit is not active" "systemctl is-active $unit"; done
wait_for 60 "console shows the password" 'grep "Password:" /etc/issue.d/kiestoon.issue'
wait_for 60 "the login screen does not show the password" 'grep -a "Password:" /dev/vcs1'
wait_for 60 "Asterisk is not connected to the portal" 'asterisk -rx "manager show connected" | grep kiestoon'
wait_for 5 "system is not completely up" 'systemctl is-system-running | grep running'
ct 'test -s /var/lib/asterisk/sounds/nl/vm-intro.wav' || fail "Dutch prompts"
ct 'grep "^KIESTOON_CHANNEL=" /etc/kiestoon/kiestoon.env; kiestoon version; cat /etc/debian_version; uname -r; df -h /; free -m'
ct '! grep -rnE "^[^#]*(cdrom|kiestoon-iso)" /etc/apt/sources.list /etc/apt/sources.list.d/ && grep trixie-security /etc/apt/sources.list && test ! -e /media/kiestoon-iso' || fail "package sources"
ct 'systemctl is-enabled unattended-upgrades apt-daily-upgrade.timer' || fail "automatic security updates"
ct 'dpkg --audit; test -z "$(dpkg --audit)" && apt-get check' || fail "packages are not complete"
ct 'test "$(passwd -S root | cut -d" " -f2)" = P && ! grep -r "iso-test-only" /etc' || fail "root password"
[ "$FIRMWARE" != uefi ] || ct 'test -d /sys/firmware/efi && ls /boot/efi/EFI/debian/shimx64.efi' || fail "UEFI boot"
sleep 5
screenshot console

if [ "$FIRMWARE" = bios ]; then
  echo "==> starting the installer again must not touch the installed system before somebody says so"
  ct 'sync; systemctl poweroff' >/dev/null 2>&1 || true
  for _ in $(seq 1 $((12 * SLOW))); do kill -0 "$PID" 2>/dev/null || break; sleep 5; done
  kill "$PID" 2>/dev/null || true
  wait "$PID" 2>/dev/null || true
  # No answer to the question about the existing LVM volumes: the installer has to wait there.
  installer &
  PID=$!
  sleep $((150 * (SLOW > 1 ? 4 : 1)))
  kill -0 "$PID" 2>/dev/null || fail "the installer did not wait for an answer"
  screenshot existing-system
  sleep 2
  kill "$PID"
  wait "$PID" 2>/dev/null || true
  vm &
  PID=$!
  for _ in $(seq 1 $((60 * SLOW))); do curl -fsS -m 5 "http://127.0.0.1:$PORT/api/health" >/dev/null 2>&1 && break; sleep 5; done
  curl -fsS -m 10 "http://127.0.0.1:$PORT/api/health" || fail "the installer damaged the existing system without asking"
  echo
fi
echo "iso test passed ($FIRMWARE)"
