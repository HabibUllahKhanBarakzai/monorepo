locals {
  # Paris. Chosen on measured latency from Pakistan, not on distance.
  #
  # gcping from Karachi put the European regions ahead of everything else,
  # which is not the surprise it first looks like: AAE-1 runs Karachi → Gulf →
  # Suez → Marseille, so Pakistan has heavy, well-peered capacity into southern
  # Europe. Mumbai, the nearest region on a map, measured worst of all.
  #
  # Paris over Turin (europe-west12), the other fast European option: Turin has
  # no compute-optimised machine types at all, cannot pair with Paris for a
  # dual-region bucket, and costs more per hour. See README.md, "Region choice".
  region = "europe-west9"

  # Single VM, so a single zone. Naming it here rather than in the VM unit keeps
  # "where things run" in one file.
  zone = "europe-west9-a"
}
