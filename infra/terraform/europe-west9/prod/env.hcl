# Everything specific to one environment lives here.
#
# An environment is a GCP project. Production and staging share no resources,
# no state and no credentials — they differ by this file and nothing else, so
# standing up a new one is a copy of this directory and an edit of four values.

locals {
  environment = "prod"

  # The GCP project. Must already exist and have billing attached — creating
  # projects is deliberately outside Terraform's remit here, because it needs
  # organisation-level permissions that a project-scoped setup should not hold.
  #
  # This is the account's original auto-named project rather than a tidier
  # "preloved-prod". Project IDs are permanent and globally unique, and that one
  # is already taken by somebody else; renaming later means a new project and a
  # migration, so the ugly name stays.
  project_id = "project-45b8f307-1e5e-458b-86b"

  # Created by `bootstrap/`. Take this from its `state_bucket` output.
  state_bucket = "project-45b8f307-1e5e-458b-86b-tfstate"

  # Labels land on every resource that supports them, which is what makes the
  # billing console answer "what is costing money" instead of "how much".
  labels = {
    managed-by  = "terraform"
    environment = "production"
    application = "preloved"
  }
}
