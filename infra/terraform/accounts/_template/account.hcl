# Copy this directory to accounts/<your-account-name>/ and edit the values
# below. That, plus one bootstrap run, is the whole cost of a new GCP account.
#
# The values here describe the most likely next account — staging. Only
# project_id has to be exactly right: it must name a project that already
# exists and has billing attached.

locals {
  account_name = "preloved-staging"
  project_id   = "preloved-staging"

  # Created by bootstrap/. Take it from that module's `state_bucket` output
  # rather than guessing — the convention is "<project_id>-tfstate".
  state_bucket = "preloved-staging-tfstate"

  labels = {
    managed-by  = "terraform"
    environment = "staging"
    application = "preloved"
  }
}
