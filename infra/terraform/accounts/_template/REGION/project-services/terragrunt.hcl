include "root" {
  path = find_in_parent_folders("root.hcl")
}

include "envcommon" {
  path           = "${get_repo_root()}/infra/terraform/_envcommon/project-services.hcl"
  merge_strategy = "deep"
}

# A cheaper account might trim the API list, for example:
#
# inputs = {
#   services = ["compute.googleapis.com", "storage.googleapis.com"]
# }
