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
}
