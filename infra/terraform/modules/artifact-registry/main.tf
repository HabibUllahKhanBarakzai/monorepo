resource "google_artifact_registry_repository" "this" {
  project       = var.project_id
  location      = var.region
  repository_id = var.repository_id
  description   = var.description
  format        = "DOCKER"
  labels        = var.labels

  # Declared only when it changes something.
  #
  # The API omits docker_config from its response when immutable_tags is false,
  # so a statically-declared block reads as "absent" on every refresh and
  # Terraform proposes adding it forever. A perpetual diff is worse than a
  # missing feature: it trains you to skim plan output.
  dynamic "docker_config" {
    for_each = var.immutable_tags ? [1] : []
    content {
      immutable_tags = true
    }
  }

  # Cleanup policies run server-side on a schedule; nothing here needs a cron.
  #
  # Order does not matter, because a KEEP policy always wins over a DELETE
  # policy. That is what makes the delete rule below safe: the most recent
  # versions are protected even when another rule matches them.
  cleanup_policy_dry_run = var.cleanup_dry_run

  cleanup_policies {
    id     = "keep-recent-versions"
    action = "KEEP"

    most_recent_versions {
      keep_count = var.keep_tagged_versions
    }
  }

  cleanup_policies {
    id     = "delete-old-untagged"
    action = "DELETE"

    condition {
      # Scoped to UNTAGGED explicitly. Without that, `older_than` alone would
      # also match tagged releases, and the policy would quietly delete the
      # image a rollback needs.
      tag_state  = "UNTAGGED"
      older_than = var.untagged_retention
    }
  }
}

# Pull access. Empty by default — see the variable's description.
resource "google_artifact_registry_repository_iam_member" "readers" {
  for_each = toset(var.reader_members)

  project    = var.project_id
  location   = google_artifact_registry_repository.this.location
  repository = google_artifact_registry_repository.this.name
  role       = "roles/artifactregistry.reader"
  member     = each.value
}

# Push access. CI only, never the instance.
resource "google_artifact_registry_repository_iam_member" "writers" {
  for_each = toset(var.writer_members)

  project    = var.project_id
  location   = google_artifact_registry_repository.this.location
  repository = google_artifact_registry_repository.this.name
  role       = "roles/artifactregistry.writer"
  member     = each.value
}
