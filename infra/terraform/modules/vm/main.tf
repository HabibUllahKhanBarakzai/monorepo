# ---------------------------------------------------------------------------------
# Provisioning
#
# The module attaches a data disk, so the module is responsible for making it
# usable — an attached-but-unformatted disk is a half-finished abstraction that
# quietly puts the database on the boot disk instead.
#
# The script is idempotent and runs on every boot: it formats only when there is
# no filesystem, and mounts by UUID.
# ---------------------------------------------------------------------------------

locals {
  mount_script = templatefile("${path.module}/scripts/mount-data-disk.sh", {
    device      = "/dev/disk/by-id/google-${var.data_disk_device_name}"
    mount_point = var.data_disk_mount_point
  })

  startup_script = var.startup_script == null ? local.mount_script : join("\n", [
    local.mount_script,
    var.startup_script,
  ])
}

# ---------------------------------------------------------------------------------
# Identity
#
# A dedicated service account, because the Compute Engine default one is Editor
# on the entire project and is attached to every instance that does not say
# otherwise. Scopes are left at cloud-platform and the actual limit is the role
# list: scopes are a legacy second axis that only ever subtracts from IAM, and
# having two mechanisms disagree is how permissions become unexplainable.
# ---------------------------------------------------------------------------------

resource "google_service_account" "vm" {
  project      = var.project_id
  account_id   = var.name
  display_name = "Compute instance ${var.name}"
  description  = "Identity for the ${var.name} instance. Not used by anything else."
}

resource "google_project_iam_member" "vm" {
  for_each = toset(var.service_account_roles)

  project = var.project_id
  role    = each.value
  member  = "serviceAccount:${google_service_account.vm.email}"
}

# ---------------------------------------------------------------------------------
# Backups
#
# The policy is a standalone regional object that gets attached to disks, rather
# than a property of a disk or of the instance. One policy can drive many disks,
# and the disks can be replaced without disturbing it.
#
# Its region must match the disks' region. Where the snapshot bytes land is a
# separate field, which is the whole reason a Paris instance can back up to
# Amsterdam.
# ---------------------------------------------------------------------------------

resource "google_compute_resource_policy" "snapshots" {
  name    = "${var.name}-snapshots"
  project = var.project_id
  region  = var.region

  snapshot_schedule_policy {
    schedule {
      hourly_schedule {
        hours_in_cycle = var.snapshot_interval_hours
        start_time     = var.snapshot_start_time
      }
    }

    retention_policy {
      max_retention_days = var.snapshot_retention_days

      # Snapshots outlive the disk they came from. The disaster being insured
      # against includes "the disk was deleted", and a retention policy that
      # tidies up after that event is a retention policy that deletes the
      # evidence. The cost is orphaned snapshots after a deliberate teardown.
      on_source_disk_delete = "KEEP_AUTO_SNAPSHOTS"
    }

    snapshot_properties {
      storage_locations = [var.snapshot_storage_location]
      labels            = var.labels
    }
  }
}

# ---------------------------------------------------------------------------------
# Disks
#
# Two of them on purpose. The boot disk is disposable — reimaging it costs
# nothing but time. The data disk holds Postgres and the Docker volumes and is
# the only thing here that cannot be rebuilt from the repository.
# ---------------------------------------------------------------------------------

resource "google_compute_disk" "boot" {
  name    = "${var.name}-boot"
  project = var.project_id
  zone    = var.zone
  type    = var.disk_type
  size    = var.boot_disk_size_gb
  image   = var.boot_image
  labels  = var.labels
}

resource "google_compute_disk" "data" {
  name    = "${var.name}-data"
  project = var.project_id
  zone    = var.zone
  type    = var.disk_type
  size    = var.data_disk_size_gb
  labels  = var.labels

  # Not covered by prevent_destroy, which cannot read a variable and so cannot
  # be switched off for staging. The protection that matters is the snapshot
  # schedule above, plus deletion_protection on the instance holding it open.
}

# These attachments reference a disk by *name*, and the name survives a disk
# replacement. Without the explicit trigger below, replacing a disk — resizing
# it downwards, changing its image — destroys the attachment as a side effect
# while Terraform still believes it exists. The replacement disk then has no
# snapshot schedule, `plan` reports no drift, and nobody finds out until a
# restore is needed. Tie the attachment to the disk's identity, not its name.
resource "google_compute_disk_resource_policy_attachment" "boot" {
  name    = google_compute_resource_policy.snapshots.name
  disk    = google_compute_disk.boot.name
  project = var.project_id
  zone    = var.zone

  lifecycle {
    replace_triggered_by = [google_compute_disk.boot.id]
  }
}

resource "google_compute_disk_resource_policy_attachment" "data" {
  name    = google_compute_resource_policy.snapshots.name
  disk    = google_compute_disk.data.name
  project = var.project_id
  zone    = var.zone

  lifecycle {
    replace_triggered_by = [google_compute_disk.data.id]
  }
}

# ---------------------------------------------------------------------------------
# Networking
# ---------------------------------------------------------------------------------

# Static, so that DNS does not have to be re-pointed every time the instance is
# stopped. Reserved separately from the instance so it survives a rebuild.
resource "google_compute_address" "external" {
  name    = "${var.name}-ip"
  project = var.project_id
  region  = var.region
  labels  = var.labels
}

# SSH arrives through Identity-Aware Proxy only. 35.235.240.0/20 is IAP's fixed
# forwarding range; port 22 is closed to the rest of the internet, so there is
# no bastion to maintain and no key material on anybody's laptop.
resource "google_compute_firewall" "iap_ssh" {
  name    = "${var.name}-allow-iap-ssh"
  project = var.project_id
  network = var.network

  direction     = "INGRESS"
  source_ranges = ["35.235.240.0/20"]
  target_tags   = var.network_tags

  allow {
    protocol = "tcp"
    ports    = ["22"]
  }
}

resource "google_compute_firewall" "web" {
  count = length(var.web_source_ranges) > 0 ? 1 : 0

  name    = "${var.name}-allow-web"
  project = var.project_id
  network = var.network

  direction     = "INGRESS"
  source_ranges = var.web_source_ranges
  target_tags   = var.network_tags

  allow {
    protocol = "tcp"
    ports    = ["80", "443"]
  }
}

# ---------------------------------------------------------------------------------
# Instance
# ---------------------------------------------------------------------------------

resource "google_compute_instance" "this" {
  name         = var.name
  project      = var.project_id
  zone         = var.zone
  machine_type = var.machine_type

  labels = var.labels
  tags   = var.network_tags

  boot_disk {
    source = google_compute_disk.boot.id

    # The disk is a resource in its own right with a snapshot schedule attached.
    # Letting the instance delete it on teardown would take the schedule with it.
    auto_delete = false
  }

  attached_disk {
    source      = google_compute_disk.data.id
    device_name = var.data_disk_device_name
    mode        = "READ_WRITE"
  }

  network_interface {
    network    = var.network
    subnetwork = var.subnetwork

    access_config {
      nat_ip = google_compute_address.external.address
    }
  }

  service_account {
    email  = google_service_account.vm.email
    scopes = ["cloud-platform"]
  }

  # Verified boot chain and a virtual TPM. Cheap, and the alternative is
  # explaining later why they were left off.
  shielded_instance_config {
    enable_secure_boot          = true
    enable_vtpm                 = true
    enable_integrity_monitoring = true
  }

  # OS Login ties SSH to IAM identities instead of metadata keys, so revoking
  # somebody's access is removing a role rather than editing a file on a box.
  # The startup script goes in the metadata map rather than in the provider's
  # `metadata_startup_script` field. They reach the guest identically, but the
  # dedicated field is ForceNew — editing provisioning would destroy and rebuild
  # the instance, which is an absurd price for changing a shell script. The map
  # updates in place; the new script takes effect on the next boot.
  metadata = merge(
    {
      enable-oslogin = "TRUE"
      startup-script = local.startup_script
    },
    var.metadata,
  )

  # Machine type changes need a stop. Without this Terraform refuses the plan
  # rather than doing the stop-edit-start itself.
  allow_stopping_for_update = true

  deletion_protection = var.deletion_protection

  depends_on = [google_project_iam_member.vm]
}
