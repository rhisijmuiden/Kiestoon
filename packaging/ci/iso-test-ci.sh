#!/bin/bash
# Runs iso-test.sh on a GitHub runner for BIOS and UEFI at the same time. Screenshots end up in iso-test/.
#   packaging/ci/iso-test-ci.sh <iso>
set -euo pipefail
ISO="$1"
HERE="$(dirname "$0")"
sudo apt-get update -qq
sudo apt-get install -y -qq qemu-system-x86 qemu-utils ovmf xorriso socat jq netpbm >/dev/null
sudo chmod 0666 /dev/kvm || echo "no KVM on this runner: this takes a lot longer"
rc=0
pids=()
port=18080
for fw in bios uefi; do
  mkdir -p "iso-test/$fw"
  PORT=$port "$HERE/iso-test.sh" "$ISO" "$fw" "iso-test/$fw" >"iso-test/$fw.log" 2>&1 &
  pids+=($!)
  port=$((port + 1))
done
for p in "${pids[@]}"; do wait "$p" || rc=1; done
cat iso-test/*.log
for f in iso-test/*/*.ppm; do [ ! -e "$f" ] || pnmtopng "$f" >"${f%.ppm}.png" 2>/dev/null; done
rm -f iso-test/*/disk.qcow2
exit "$rc"
