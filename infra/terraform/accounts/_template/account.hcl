# Copy this directory to accounts/<your-account-name>/ and edit the four values
# below. That, plus one bootstrap run, is the whole cost of a new GCP account.

locals {
  account_name = "CHANGE-ME" # e.g. preloved-staging
  project_id   = "CHANGE-ME" # the GCP project, must already exist with billing
  state_bucket = "CHANGE-ME" # the `state_bucket` output from bootstrap/

  labels = {
    managed-by  = "terraform"
    environment = "CHANGE-ME" # production | staging | sandbox
    application = "preloved"
  }
}
