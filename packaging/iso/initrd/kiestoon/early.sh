#!/bin/sh
# Runs before the first question. The boot menu passes kiestoon=manual for own partitions.
case " $(cat /proc/cmdline) " in
  *" kiestoon=manual "*) ;;
  *) debconf-set-selections /kiestoon/guided.cfg ;;
esac
exit 0
