# Run once per GCP account, before Terragrunt can do anything.
#
# There is a chicken-and-egg problem in every Terraform setup that keeps state
# remotely: the bucket holding the state has to exist before Terraform can use
# it, and Terraform is the thing that creates buckets. This module is the answer.
# It runs with local state, creates the bucket, and then hands over — after
# which its own state can be moved into the bucket it just made
# (see backend.tf.example).
#
# Everything here is idempotent and importable, so losing this module's local
# state is an inconvenience, not an incident.

# The minimum set for Terraform itself to function. Application APIs — Compute,
# Secret Manager, DNS — are enabled by the `project-services` unit under
# Terragrunt, where they are versioned in remote state like everything else.
resource "google_project_service" "terraform_prerequisites" {
  for_each = toset([
    "cloudresourcemanager.googleapis.com",
    "serviceusage.googleapis.com",
    "iam.googleapis.com",
    "iamcredentials.googleapis.com",
    "storage.googleapis.com",
  ])

  project = var.project_id
  service = each.value

  # Turning an API off can break resources outside this module's knowledge, and
  # a `terraform destroy` of the bootstrap is not a statement about whether the
  # project should still be able to talk to Cloud Storage.
  disable_on_destroy = false
}

resource "google_storage_bucket" "state" {
  name     = var.state_bucket_name
  project  = var.project_id
  location = var.state_bucket_location

  # Uniform access means permissions come from IAM only. Per-object ACLs on a
  # bucket full of state files are a way to leak credentials by accident.
  uniform_bucket_level_access = true
  public_access_prevention    = "enforced"

  # State is the record of everything that exists. An accidental
  # `terraform destroy` should not be able to take it with them.
  force_destroy = false

  versioning {
    enabled = true
  }

  # Versioning without expiry grows without bound. Twenty versions is far more
  # history than anyone has ever needed to recover a state file from, and the
  # age rule catches the long tail.
  lifecycle_rule {
    condition {
      num_newer_versions = 20
    }
    action {
      type = "Delete"
    }
  }

  lifecycle_rule {
    condition {
      days_since_noncurrent_time = 90
    }
    action {
      type = "Delete"
    }
  }

  labels = var.labels

  lifecycle {
    prevent_destroy = true
  }

  depends_on = [google_project_service.terraform_prerequisites]
}

# A dedicated identity for CI to assume. Off by default: while you are the only
# person applying, your own credentials are fewer moving parts and one less
# highly-privileged principal sitting unused in the project.
#
# Turn this on when GitHub Actions starts deploying, and pair it with Workload
# Identity Federation rather than downloading a key.
resource "google_service_account" "terraform" {
  count = var.create_terraform_service_account ? 1 : 0

  project      = var.project_id
  account_id   = var.terraform_service_account_id
  display_name = "Terraform"
  description  = "Applies infrastructure for ${var.project_id}. Assumed by CI, never key-file authenticated."

  depends_on = [google_project_service.terraform_prerequisites]
}

resource "google_project_iam_member" "terraform" {
  for_each = var.create_terraform_service_account ? toset(var.terraform_service_account_roles) : []

  project = var.project_id
  role    = each.value
  member  = "serviceAccount:${google_service_account.terraform[0].email}"
}

resource "google_storage_bucket_iam_member" "terraform_state" {
  count = var.create_terraform_service_account ? 1 : 0

  bucket = google_storage_bucket.state.name
  role   = "roles/storage.objectAdmin"
  member = "serviceAccount:${google_service_account.terraform[0].email}"
}
