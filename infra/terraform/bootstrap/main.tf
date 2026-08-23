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

  # A dual-region bucket writes every object to two regions synchronously, so
  # losing one of them costs nothing and needs no failover procedure. State is
  # the one thing you need in order to rebuild after losing a region, which is
  # exactly why it must not live in only that region.
  dynamic "custom_placement_config" {
    for_each = length(var.state_bucket_data_locations) > 0 ? [1] : []
    content {
      data_locations = var.state_bucket_data_locations
    }
  }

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

# --- cost control ---------------------------------------------------------------
#
# The budget alert is created before anything billable, and in Terraform rather
# than by hand, so a new account inherits it automatically instead of relying on
# somebody remembering. A cloud account is a credit card attached to a computer
# that will spend whatever you let it; this is the smoke detector.

data "google_project" "this" {
  project_id = var.project_id
}

resource "google_project_service" "billing_budgets" {
  project = var.project_id
  service = "billingbudgets.googleapis.com"

  disable_on_destroy = false
}

resource "google_billing_budget" "monthly" {
  count = var.monthly_budget_amount > 0 ? 1 : 0

  billing_account = var.billing_account_id
  display_name    = "${var.project_id} monthly"

  # Scoped to this project rather than the whole billing account, so a second
  # account sharing the same billing account gets its own separate alert.
  budget_filter {
    projects        = ["projects/${data.google_project.this.number}"]
    calendar_period = "MONTH"
  }

  amount {
    specified_amount {
      # Currency is deliberately unset: it then follows the billing account's
      # own currency. Naming one that disagrees is rejected by the API.
      currency_code = var.budget_currency_code
      units         = tostring(var.monthly_budget_amount)
    }
  }

  # Alerts on money already spent.
  dynamic "threshold_rules" {
    for_each = var.budget_threshold_percents
    content {
      threshold_percent = threshold_rules.value / 100
      spend_basis       = "CURRENT_SPEND"
    }
  }

  # And one on the projection. "You are on track to overspend" arrives while
  # there is still time to do something; "you have overspent" does not.
  threshold_rules {
    threshold_percent = 1.0
    spend_basis       = "FORECASTED_SPEND"
  }

  # With no all_updates_rule, Google emails the billing account's admins and
  # users. That is the right default here: it needs no Monitoring channel to
  # exist first, and it cannot silently point at a mailbox nobody reads.

  depends_on = [google_project_service.billing_budgets]
}
