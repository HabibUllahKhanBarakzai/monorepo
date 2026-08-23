# Shared definition of the `project-services` unit.
#
# This is where a component's shape lives once, so that prod and staging and any
# future environment differ only where they genuinely differ. A unit under
# <region>/<env>/ includes this and overrides nothing unless it has a reason to.

terraform {
  source = "${get_repo_root()}/infra/terraform//modules/project-services"
}

inputs = {
  # Every API the application stack needs. Keep this list honest: an API enabled
  # "just in case" is an attack surface and a line on the bill.
  services = [
    "compute.googleapis.com",          # the VM, its disk, the static IP, firewall
    "oslogin.googleapis.com",          # SSH via IAM rather than metadata keys
    "iap.googleapis.com",              # SSH through Identity-Aware Proxy, port 22 stays shut
    "secretmanager.googleapis.com",    # OTP pepper, database password, Gemini key
    "storage.googleapis.com",          # listing photos, database dumps
    "artifactregistry.googleapis.com", # container images
    "logging.googleapis.com",
    "monitoring.googleapis.com",
  ]
}
