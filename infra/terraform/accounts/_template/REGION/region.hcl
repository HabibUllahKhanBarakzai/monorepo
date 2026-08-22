# Rename this directory to match the region, e.g. asia-south1/.

locals {
  # asia-south1 is Mumbai, the closest GCP region to Pakistan. Change it only
  # if you have a reason to be somewhere else.
  region = "asia-south1"
  zone   = "asia-south1-a"
}
