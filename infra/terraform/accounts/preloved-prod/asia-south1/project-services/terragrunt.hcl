include "root" {
  path = find_in_parent_folders("root.hcl")
}

include "envcommon" {
  path           = "${get_repo_root()}/infra/terraform/_envcommon/project-services.hcl"
  merge_strategy = "deep"
}

# Nothing overridden: production wants exactly the shared set. A unit that
# differs from _envcommon says so here, and the diff is the documentation.
