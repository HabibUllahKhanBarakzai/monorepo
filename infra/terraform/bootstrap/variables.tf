variable "project_id" {
  description = "The GCP project to bootstrap. Must already exist."
  type        = string

  validation {
    condition     = can(regex("^[a-z][a-z0-9-]{4,28}[a-z0-9]$", var.project_id))
    error_message = "A GCP project ID is 6-30 characters of lowercase letters, digits and hyphens, starting with a letter."
  }
}

variable "region" {
  description = "Default region for regional resources. europe-west9 is Paris — see ../README.md, \"Region choice\"."
  type        = string
  default     = "europe-west9"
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
  description = <<-TEXT
    Location for the state bucket. For a single-region bucket this is the
    region. For a dual-region bucket it must be the multi-region containing
    both entries in `state_bucket_data_locations` — "EU" for European pairs.
  TEXT
  type        = string
  default     = "EU"
}

variable "state_bucket_data_locations" {
  description = <<-TEXT
    The two regions of a configurable dual-region state bucket, for example
    ["EUROPE-WEST9", "EUROPE-WEST4"]. Leave empty for a single-region bucket.

    Not every region can be paired: Google only permits pairs within the same
    multi-region, so a Gulf or cross-continent pairing is rejected outright.
  TEXT
  type        = list(string)
  default     = ["EUROPE-WEST9", "EUROPE-WEST4"]

  validation {
    condition     = contains([0, 2], length(var.state_bucket_data_locations))
    error_message = "A dual-region bucket takes exactly two regions, or none for single-region."
  }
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

variable "billing_account_id" {
  description = "Billing account the project is attached to, e.g. 014A79-0947C3-7F31B6. Needed to create the budget alert."
  type        = string

  validation {
    condition     = can(regex("^[A-F0-9]{6}-[A-F0-9]{6}-[A-F0-9]{6}$", var.billing_account_id))
    error_message = "A billing account ID looks like 014A79-0947C3-7F31B6 (uppercase hex, three groups of six)."
  }
}

variable "monthly_budget_amount" {
  description = <<-TEXT
    Monthly budget in whole currency units. Set to 0 to skip creating a budget,
    though the only good reason to do that is that one already exists.

    This is an alert threshold, not a spending cap — GCP will not stop serving
    traffic when it is crossed. Nothing here can prevent a large bill; it can
    only make sure you hear about one early.
  TEXT
  type        = number
  default     = 50

  validation {
    condition     = var.monthly_budget_amount >= 0
    error_message = "A budget cannot be negative."
  }
}

variable "budget_currency_code" {
  description = <<-TEXT
    ISO 4217 currency for the budget. Leave null to inherit the billing
    account's own currency, which is what you want — specifying one that
    disagrees with the account is rejected.
  TEXT
  type        = string
  default     = null
}

variable "budget_threshold_percents" {
  description = "Percentages of the budget at which to alert on actual spend."
  type        = list(number)
  default     = [50, 90, 100]

  validation {
    condition     = alltrue([for percent in var.budget_threshold_percents : percent > 0 && percent <= 100])
    error_message = "Thresholds are percentages between 1 and 100."
  }
}
