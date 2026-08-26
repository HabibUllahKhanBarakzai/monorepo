# Shared definition of the `artifact-registry` unit — where container images live.
#
# One repository for the whole stack. `api` and `web` are image names inside it,
# not separate repositories, because quotas, cleanup policies and IAM all apply
# per repository and duplicating them buys nothing.
#
# The region comes from the region.hcl above this unit, so the registry always
# lands beside the instances that pull from it. A cross-region pull bills egress
# on every deploy for no benefit.

terraform {
  source = "${get_repo_root()}/infra/terraform//modules/artifact-registry"
}

inputs = {
  repository_id = "preloved"

  # Untagged versions are the ones that pile up: each CI build moves the tag and
  # orphans the layers underneath. A week is long enough to roll back to and
  # short enough that storage does not creep.
  untagged_retention   = "604800s" # 7 days
  keep_tagged_versions = 10

  # Mutable tags for now, so `latest` works while testing. Turn this on before
  # launch — a mutable tag means a rollback is not guaranteed to pull the image
  # that was originally deployed under that tag.
  immutable_tags = false
}
