locals {
  # asia-south1 is Mumbai — the closest GCP region to Pakistan, and therefore
  # the lowest latency available. There is no Pakistan region. See README.md,
  # "Data residency", which is a question to settle before production traffic
  # rather than after.
  region = "asia-south1"

  # Single VM, so a single zone. Naming it here rather than in the VM unit keeps
  # "where things run" in one file.
  zone = "asia-south1-a"
}
