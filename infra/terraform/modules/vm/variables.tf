variable "project_id" {
  description = "Project the instance and its disks live in."
  type        = string
}

variable "region" {
  description = "Region for the static address and the snapshot schedule policy."
  type        = string
}

variable "zone" {
  description = <<-TEXT
    Zone for the instance and its disks. A single VM lives in a single zone, so
    this is also the blast radius of a zonal outage — the answer to that is the
    snapshots in `snapshot_storage_location`, not a second zone.
  TEXT
  type        = string
}

variable "name" {
  description = "Name prefix for every resource this module creates."
  type        = string
}

variable "machine_type" {
  description = <<-TEXT
    Machine type. Resizing is a stop, an edit and a start — no rebuild and no
    data movement — so this is a cheap decision to revisit once there is load
    data. `e2` is the cheapest family per GB of memory and memory, not CPU, is
    the binding constraint for an application, a database and a cache sharing
    one box.
  TEXT
  type        = string
}

variable "boot_image" {
  description = "Image for the boot disk. Debian rather than Container-Optimized OS because the stack wants a package manager, not just a container runtime."
  type        = string
  default     = "debian-cloud/debian-12"
}

variable "boot_disk_size_gb" {
  description = "Boot disk size. Holds the OS and container images, not application data."
  type        = number
  default     = 30
}

variable "data_disk_size_gb" {
  description = <<-TEXT
    Size of the separate data disk that holds Postgres and the Docker volumes.

    Kept off the boot disk deliberately: the VM can then be rebuilt, resized or
    reimaged without going anywhere near the database. Persistent disk IOPS also
    scale with size, so an undersized disk throttles the database twice over.
  TEXT
  type        = number
  default     = 50
}

variable "disk_type" {
  description = <<-TEXT
    Disk type for both disks. `pd-balanced` is SSD-backed; `pd-standard` is
    spinning disk and will make Postgres miserable for the sake of a few dollars.
  TEXT
  type        = string
  default     = "pd-balanced"
}

variable "snapshot_interval_hours" {
  description = "Hours between automatic snapshots. One hour is the floor Google allows and sets the recovery point for anything not covered by WAL archiving."
  type        = number
  default     = 1
}

variable "snapshot_start_time" {
  description = "UTC time the snapshot cycle starts from, \"HH:MM\" on the hour."
  type        = string
  default     = "00:00"
}

variable "snapshot_retention_days" {
  description = "How long automatic snapshots are kept."
  type        = number
  default     = 14
}

variable "snapshot_storage_location" {
  description = <<-TEXT
    Where snapshot bytes are stored. Deliberately a different region from the
    disks: a backup inside the failure domain it is insuring against is not a
    backup. The policy itself must still live in the disks' region, which is why
    this is separate from `region`.
  TEXT
  type        = string
}

variable "network" {
  description = "Network to attach to. A dedicated VPC module should replace the default network before this carries real traffic."
  type        = string
  default     = "default"
}

variable "subnetwork" {
  description = "Subnetwork to attach to. Null uses the network's automatic subnet for `region`."
  type        = string
  default     = null
}

variable "network_tags" {
  description = "Tags the firewall rules target. Rules apply to tagged instances only, so an untagged VM in the same network is not exposed by them."
  type        = list(string)
  default     = ["preloved-app"]
}

variable "web_source_ranges" {
  description = <<-TEXT
    Ranges allowed to reach ports 80 and 443. Open to the internet by default
    because a public marketplace is the point; narrow it while the site is not
    yet launched.
  TEXT
  type        = list(string)
  default     = ["0.0.0.0/0"]
}

variable "service_account_roles" {
  description = <<-TEXT
    Project roles granted to the instance's own service account.

    The instance gets a dedicated identity rather than the Compute Engine
    default service account, which is Editor on the whole project and attached
    to everything by default.
  TEXT
  type        = list(string)
  default = [
    "roles/logging.logWriter",
    "roles/monitoring.metricWriter",
    "roles/artifactregistry.reader",
    "roles/secretmanager.secretAccessor",
  ]
}

variable "data_disk_device_name" {
  description = "Device name the data disk is attached under. The guest sees it at /dev/disk/by-id/google-<this>."
  type        = string
  default     = "data"
}

variable "data_disk_mount_point" {
  description = "Where the data disk is mounted. Postgres and the Docker volumes belong under here, not on the boot disk."
  type        = string
  default     = "/mnt/data"
}

variable "startup_script" {
  description = <<-TEXT
    Extra provisioning, appended after the disk-mount script this module always
    runs. Left null by default so that installing software is a deliberate
    choice rather than something hidden in metadata.
  TEXT
  type        = string
  default     = null
}

variable "metadata" {
  description = "Extra instance metadata, merged over the OS Login setting this module sets."
  type        = map(string)
  default     = {}
}

variable "deletion_protection" {
  description = "Whether the API refuses to delete the instance. On for anything holding a live database."
  type        = bool
  default     = true
}

variable "labels" {
  description = "Labels applied to every resource that supports them."
  type        = map(string)
  default     = {}
}
