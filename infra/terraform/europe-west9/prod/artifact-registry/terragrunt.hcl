include "root" {
  path = find_in_parent_folders("root.hcl")
}

include "envcommon" {
  path           = "${get_repo_root()}/infra/terraform/_envcommon/artifact-registry.hcl"
  merge_strategy = "deep"
}

locals {
  env = read_terragrunt_config(find_in_parent_folders("env.hcl")).locals
}

inputs = {
  # Derived from the environment project so an account migration changes one
  # value in env.hcl rather than leaving an old CI principal behind.
  writer_members = [
    "serviceAccount:github-deploy@${local.env.project_id}.iam.gserviceaccount.com",
  ]
}
