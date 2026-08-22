terraform {
  # 1.5 is the floor because that is what is installed locally. Nothing here
  # needs a newer language feature; raise it deliberately, not by accident.
  required_version = ">= 1.5"

  required_providers {
    google = {
      source  = "hashicorp/google"
      version = "~> 6.0"
    }
  }
}

provider "google" {
  project = var.project_id
  region  = var.region

  # Billing APIs refuse a request from user credentials unless it names a
  # project to bill the quota to. `gcloud auth application-default
  # set-quota-project` records one, but the provider only forwards it when
  # user_project_override is on — without this, creating the budget fails with
  # a 403 that reads like a permissions problem and is not one.
  billing_project       = var.project_id
  user_project_override = true
}
