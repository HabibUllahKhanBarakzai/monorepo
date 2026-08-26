variable "project_id" {
  description = "Project the repository lives in."
  type        = string
}

variable "region" {
  description = <<-TEXT
    Region for the repository. Should match the region the instances pulling
    from it run in: a cross-region pull is slower and bills egress on every
    deploy, for no benefit.
  TEXT
  type        = string
}

variable "repository_id" {
  description = <<-TEXT
    Name of the repository. One repository holds every image for the stack —
    `api`, `web` and anything later — as separate image names inside it.

    Splitting one repository per service is a common reflex and buys nothing
    here: quotas, cleanup policies and IAM all apply per repository, so more
    repositories means more of each to keep in step.
  TEXT
  type        = string
  default     = "preloved"
}

variable "description" {
  description = "Human-readable description shown in the console."
  type        = string
  default     = "Container images for the Preloved application stack."
}

variable "immutable_tags" {
  description = <<-TEXT
    Whether an existing tag can be repointed at a different image.

    False here, which permits `latest` and is the pragmatic choice while
    testing. Turn it on before launch: a mutable tag means the image a rollback
    pulls is not necessarily the image that was originally deployed under it.
  TEXT
  type        = bool
  default     = false
}

variable "untagged_retention" {
  description = <<-TEXT
    How long an untagged image version is kept before deletion.

    Untagged versions are what accumulate: every CI build supersedes the
    previous one's tag, orphaning the layers underneath. Nothing references them
    and they bill storage indefinitely.
  TEXT
  type        = string
  default     = "604800s" # 7 days
}

variable "keep_tagged_versions" {
  description = <<-TEXT
    How many recent versions to keep regardless of any deletion rule.

    This is the safety net that makes the deletion policy above safe to enable:
    a KEEP policy wins over a DELETE policy, so the most recent images survive
    even if another rule would match them.
  TEXT
  type        = number
  default     = 10
}

variable "cleanup_dry_run" {
  description = <<-TEXT
    When true, cleanup policies are evaluated and reported but delete nothing.

    Worth switching on temporarily if the policies are ever changed on a
    repository that already holds images you care about.
  TEXT
  type        = bool
  default     = false
}

variable "reader_members" {
  description = <<-TEXT
    IAM members granted pull access on this repository specifically.

    Empty by default because the VM's service account already holds
    roles/artifactregistry.reader at project level. Populate this and drop the
    project-level grant when tightening permissions is worth the churn.
  TEXT
  type        = list(string)
  default     = []
}

variable "writer_members" {
  description = <<-TEXT
    IAM members granted push access — CI, and nothing else.

    Deliberately separate from readers: the instance should never be able to
    push. An instance that can overwrite the image it runs turns a compromise of
    the box into a compromise of every future deploy.
  TEXT
  type        = list(string)
  default     = []
}

variable "labels" {
  description = "Labels applied to the repository."
  type        = map(string)
  default     = {}
}
