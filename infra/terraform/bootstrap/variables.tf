variable "project_id" {
  description = "The GCP project to bootstrap. Must already exist."
  type        = string

  validation {
    condition     = can(regex("^[a-z][a-z0-9-]{4,28}[a-z0-9]$", var.project_id))
    error_message = "A GCP project ID is 6-30 characters of lowercase letters, digits and hyphens, starting with a letter."
  }
}

variable "region" {
  description = "Default region for regional resources. asia-south1 (Mumbai) is the closest GCP region to Pakistan."
  type        = string
  default     = "asia-south1"
}

variable "state_bucket_name" {
  description = <<-TEXT
    Globally unique name for the Terraform state bucket. Convention is
    "<project_id>-tfstate", which keeps it unique without a random suffix and
    makes it obvious which project it belongs to.
  TEXT
  type        = string
}

variable "state_bucket_location" {
  description = "Location for the state bucket. A region is cheaper than multi-region and state does not need geo-redundancy."
  type        = string
  default     = "asia-south1"
}

variable "labels" {
  description = "Labels applied to bootstrap resources, for cost attribution."
  type        = map(string)
  default = {
    managed-by = "terraform"
    component  = "bootstrap"
  }
}

variable "create_terraform_service_account" {
  description = <<-TEXT
    Create a dedicated service account for CI to apply infrastructure with.
    Leave false while a human is the only one applying — an unused principal
    holding project-level roles is a liability, not a convenience.
  TEXT
  type        = bool
  default     = false
}

variable "terraform_service_account_id" {
  description = "Account ID (the part before the @) for the CI service account."
  type        = string
  default     = "terraform"
}

variable "terraform_service_account_roles" {
  description = <<-TEXT
    Roles granted to the CI service account. Deliberately not roles/owner:
    editor plus the specific admin roles Terraform needs is narrower, and the
    gap between them is exactly the set of permissions worth thinking about.
  TEXT
  type        = list(string)
  default = [
    "roles/compute.admin",
    "roles/dns.admin",
    "roles/iam.serviceAccountAdmin",
    "roles/iam.serviceAccountUser",
    "roles/resourcemanager.projectIamAdmin",
    "roles/secretmanager.admin",
    "roles/serviceusage.serviceUsageAdmin",
    "roles/storage.admin",
  ]
}
