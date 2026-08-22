output "state_bucket" {
  description = "Name of the state bucket. Copy this into accounts/<name>/account.hcl as `state_bucket`."
  value       = google_storage_bucket.state.name
}

output "state_bucket_url" {
  description = "Console URL for the state bucket."
  value       = "https://console.cloud.google.com/storage/browser/${google_storage_bucket.state.name}?project=${var.project_id}"
}

output "terraform_service_account_email" {
  description = "CI service account, when one was created."
  value       = var.create_terraform_service_account ? google_service_account.terraform[0].email : null
}

output "next_step" {
  description = "What to do once this has applied."
  value       = <<-TEXT
    Bootstrap complete for ${var.project_id}.

      1. Set `state_bucket = "${google_storage_bucket.state.name}"` in
         accounts/<name>/account.hcl
      2. cd ../accounts/<name>/${var.region}/project-services && terragrunt apply
      3. Optionally move this module's own state into the bucket it created:
         cp backend.tf.example backend.tf && terraform init -migrate-state
  TEXT
}

output "budget" {
  description = "The monthly budget alert, if one was created."
  value = var.monthly_budget_amount > 0 ? {
    name       = google_billing_budget.monthly[0].display_name
    amount     = var.monthly_budget_amount
    thresholds = var.budget_threshold_percents
  } : null
}
