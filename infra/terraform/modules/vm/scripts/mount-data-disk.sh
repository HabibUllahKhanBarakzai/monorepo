#!/bin/bash
#
# Prepares the attached data disk and mounts it. Runs on every boot, so every
# step here has to be safe to repeat.
#
# Rendered by modules/vm with ${device} and ${mount_point} substituted.

set -euo pipefail

DEVICE="${device}"
MOUNT_POINT="${mount_point}"

# Wait for the device: the disk is attached by the control plane and the guest
# may reach this script before udev has created the symlink.
for _ in $(seq 1 30); do
  [ -b "$DEVICE" ] && break
  sleep 1
done

if [ ! -b "$DEVICE" ]; then
  echo "mount-data-disk: $DEVICE never appeared; giving up" >&2
  exit 1
fi

# The load-bearing line in this script.
#
# `mkfs` only when the disk has no filesystem at all. Without this guard a
# reboot would reformat the database on every boot, and the failure would look
# like data loss rather than like a provisioning bug.
if ! blkid "$DEVICE" >/dev/null 2>&1; then
  echo "mount-data-disk: no filesystem on $DEVICE, creating ext4"
  # -m 0 gives back the 5% root reserve, which exists for system disks and is
  # pointless on a data volume.
  mkfs.ext4 -m 0 -F -E lazy_itable_init=0,lazy_journal_init=0,discard "$DEVICE"
else
  echo "mount-data-disk: filesystem already present on $DEVICE, leaving it alone"
fi

UUID="$(blkid -s UUID -o value "$DEVICE")"

# Rewrite the fstab entry unconditionally rather than guarding on whether the
# correct line is already there.
#
# A conditional guard is subtly wrong: after a disk is replaced, the correct
# line and the previous disk's dead UUID can both be present, the guard sees a
# match and skips the cleanup, and the duplicate survives forever. Two entries
# for one mount point make `mount <dir>` ambiguous and boot-time `mount -a`
# fail on the dead one. Deleting and re-adding is cheap and has one outcome.
#
# `nofail` so that a missing or renamed disk degrades to "service is broken"
# rather than "the machine will not finish booting and you cannot SSH in".
sed -i "\\|[[:space:]]$MOUNT_POINT[[:space:]]|d" /etc/fstab
echo "UUID=$UUID $MOUNT_POINT ext4 discard,defaults,nofail 0 2" >> /etc/fstab
echo "mount-data-disk: /etc/fstab now points $MOUNT_POINT at $UUID"

# systemd generates mount units from fstab at boot; without this it keeps
# serving the pre-edit generation for the rest of the boot.
systemctl daemon-reload 2>/dev/null || true

mkdir -p "$MOUNT_POINT"

# Clear a stale mount left by a previous disk before claiming the mount point.
if findmnt -n "$MOUNT_POINT" >/dev/null 2>&1 &&
  [ "$(findmnt -n -o UUID "$MOUNT_POINT" 2>/dev/null)" != "$UUID" ]; then
  echo "mount-data-disk: unmounting stale filesystem at $MOUNT_POINT"
  umount "$MOUNT_POINT"
fi

# Mount by UUID explicitly rather than by mount point. Device letters are not
# stable across reboots — this instance has already had its boot disk move
# between sda and sdb — and naming the filesystem leaves nothing to resolve.
findmnt -n "$MOUNT_POINT" >/dev/null 2>&1 || mount -U "$UUID" "$MOUNT_POINT"

echo "mount-data-disk: $MOUNT_POINT ready"
df -h "$MOUNT_POINT"
