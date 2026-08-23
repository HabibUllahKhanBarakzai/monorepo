# Staging. Nothing is applied here yet: the directory exists so that adding an
# environment is an edit rather than an invention, and so the shape of one is
# visible next to the shape of production.
#
# To bring it up: run `bootstrap/` against the project below, then rename
# project-services/terragrunt.hcl.example to terragrunt.hcl. Only project_id
# has to be exactly right — it must name a project that already exists and has
# billing attached.

locals {
  environment = "staging"

  project_id = "preloved-staging"

  # Created by bootstrap/. Take it from that module's `state_bucket` output
  # rather than guessing — the convention is "<project_id>-tfstate".
  state_bucket = "preloved-staging-tfstate"

  labels = {
    managed-by  = "terraform"
    environment = "staging"
    application = "preloved"
  }
}
