# Shared definition of the `vm` unit — the box the application runs on.
#
# One instance running the API, the web app, Postgres and Redis. That is a
# deliberate choice for this stage, not an oversight: managed equivalents cost
# more than the whole monthly budget, and the failure modes of a single box are
# well understood and covered by the snapshot schedule below.

locals {
  region_vars = read_terragrunt_config(find_in_parent_folders("region.hcl"))
}

terraform {
  source = "${get_repo_root()}/infra/terraform//modules/vm"
}

inputs = {
  name = "preloved-app"

  # Memory is the binding constraint, not CPU: Postgres, Redis, the FastAPI
  # workers and Next.js SSR all sit resident on the same box, and none of them
  # is compute-bound — Gemini is an API call, not local inference.
  #
  # 8 GB is the comfortable size. `e2-medium` at 4 GB and roughly half the price
  # also holds this stack and is the right choice if the budget alert bites;
  # changing it is a stop, an edit and a start, with no data movement.
  machine_type = "e2-standard-2"

  # Snapshots land in the region's backup pair rather than beside the disks.
  snapshot_storage_location = local.region_vars.locals.backup_region
  snapshot_interval_hours   = 1
  snapshot_retention_days   = 14

  # Postgres and the Docker volumes live here, off the boot disk, so the
  # instance can be rebuilt without touching the database.
  #
  # 30 GB while testing. Persistent disks grow online with no downtime but can
  # never shrink, so starting small and raising it later is the cheap direction
  # to be wrong in. Worth knowing that pd-balanced IOPS scale with size, so a
  # deliberately small disk is also a deliberately slower one.
  data_disk_size_gb = 30
  disk_type         = "pd-balanced"
}
