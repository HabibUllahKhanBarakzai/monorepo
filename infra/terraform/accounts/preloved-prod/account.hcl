# Everything specific to one GCP account lives here.
#
# To stand this stack up in a different account, copy `accounts/_template`,
# change the four values below, and run the bootstrap. Nothing else in the tree
# refers to a project by name.

locals {
  account_name = "preloved-prod"

  # The GCP project. Must already exist and have billing attached — creating
  # projects is deliberately outside Terraform's remit here, because it needs
  # organisation-level permissions that a project-scoped setup should not hold.
  project_id = "preloved-prod"

  # Created by `bootstrap/`. Take this from its `state_bucket` output.
  state_bucket = "preloved-prod-tfstate"

  # Labels land on every resource that supports them, which is what makes the
  # billing console answer "what is costing money" instead of "how much".
  labels = {
    managed-by  = "terraform"
    environment = "production"
    application = "preloved"
  }
}
