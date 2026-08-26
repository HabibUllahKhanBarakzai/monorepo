include "root" {
  path = find_in_parent_folders("root.hcl")
}

include "envcommon" {
  path           = "${get_repo_root()}/infra/terraform/_envcommon/vm.hcl"
  merge_strategy = "deep"
}

# Nothing overridden yet. Production wants the shared shape; when staging exists
# it will differ here — a smaller machine type, a shorter snapshot retention —
# and the diff will be the documentation.
