# Terragrunt root configuration. Every unit below `accounts/` includes this.
#
# It does three jobs and no more: point state at the right bucket, generate the
# provider block, and pass account and region facts down as inputs.
#
# Nothing here names a project, a bucket, or a region. Those live in
# `accounts/<name>/account.hcl` and `accounts/<name>/<region>/region.hcl`, which
# is what makes standing this up in a different GCP account a copy of one
# directory and an edit of one file — see README.md, "Adding an account".

locals {
  account = read_terragrunt_config(find_in_parent_folders("account.hcl")).locals
  region  = read_terragrunt_config(find_in_parent_folders("region.hcl")).locals
}

# Explicit, so it does not matter what a future Terragrunt release decides to
# default to. Change this one line to run the whole tree on OpenTofu.
terraform_binary = "terraform"

# State lives in the bucket `bootstrap/` created for this account, keyed by the
# unit's path. `accounts/preloved-prod/asia-south1/project-services` writes to
# that same prefix inside the bucket, so the layout on disk and the layout in
# the bucket are the same thing — you can read one from the other.
remote_state {
  backend = "gcs"

  generate = {
    path      = "backend.tf"
    if_exists = "overwrite_terragrunt"
  }

  config = {
    project  = local.account.project_id
    location = local.region.region
    bucket   = local.account.state_bucket
    prefix   = path_relative_to_include()

    # Terragrunt will happily create a missing bucket, but with its defaults
    # rather than the versioning, access and retention settings in `bootstrap/`.
    # A state bucket without versioning is one bad apply away from losing the
    # only record of what exists, so we insist it was created deliberately.
    skip_bucket_creation = true
  }
}

# Generated rather than written into every module, so a module stays a plain
# Terraform module that can be run on its own or reused elsewhere.
generate "provider" {
  path      = "provider.tf"
  if_exists = "overwrite_terragrunt"
  contents  = <<-HCL
    provider "google" {
      project = "${local.account.project_id}"
      region  = "${local.region.region}"

      # Some Google APIs — billing budgets among them — refuse a request from
      # user credentials unless it names a project to bill the quota to. The
      # provider only forwards the one recorded by `gcloud auth
      # application-default set-quota-project` when this is on. Without it the
      # failure is a 403 that reads like a permissions problem and is not one.
      billing_project       = "${local.account.project_id}"
      user_project_override = true
    }

    provider "google-beta" {
      project = "${local.account.project_id}"
      region  = "${local.region.region}"

      billing_project       = "${local.account.project_id}"
      user_project_override = true
    }
  HCL
}

# Facts every unit can rely on. A module takes what it needs and ignores the
# rest; Terragrunt only passes inputs a module actually declares.
inputs = merge(
  local.account,
  local.region,
)
