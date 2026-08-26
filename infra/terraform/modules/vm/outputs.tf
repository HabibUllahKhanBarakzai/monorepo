output "instance_name" {
  description = "Name of the instance."
  value       = google_compute_instance.this.name
}

output "instance_self_link" {
  description = "Self link of the instance."
  value       = google_compute_instance.this.self_link
}

output "external_ip" {
  description = "Reserved static address. Point DNS here; it survives a rebuild of the instance."
  value       = google_compute_address.external.address
}

output "service_account_email" {
  description = "The instance's own identity. Grant bucket and secret access to this, not to the default service account."
  value       = google_service_account.vm.email
}

output "data_disk_name" {
  description = "Disk holding Postgres and the Docker volumes."
  value       = google_compute_disk.data.name
}

output "snapshot_policy" {
  description = "Snapshot schedule attached to both disks, and where its output is stored."
  value = {
    name             = google_compute_resource_policy.snapshots.name
    interval_hours   = var.snapshot_interval_hours
    retention_days   = var.snapshot_retention_days
    storage_location = var.snapshot_storage_location
  }
}

output "ssh_command" {
  description = "How to get a shell. Goes through IAP, so port 22 stays shut to the internet."
  value       = "gcloud compute ssh ${google_compute_instance.this.name} --zone ${var.zone} --project ${var.project_id} --tunnel-through-iap"
}
