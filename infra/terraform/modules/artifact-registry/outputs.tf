output "repository_name" {
  description = "Short name of the repository."
  value       = google_artifact_registry_repository.this.name
}

output "registry_host" {
  description = "Regional Docker endpoint. This is what `docker login` and the credential helper are scoped to."
  value       = "${var.region}-docker.pkg.dev"
}

output "repository_url" {
  description = "Prefix for image names. An image is this, a slash, and the service name."
  value       = "${var.region}-docker.pkg.dev/${var.project_id}/${google_artifact_registry_repository.this.repository_id}"
}

output "image_urls" {
  description = "Where the application images will live, for CI and the compose file to reference."
  value = {
    for service in ["api", "web", "operations"] :
    service => "${var.region}-docker.pkg.dev/${var.project_id}/${google_artifact_registry_repository.this.repository_id}/${service}"
  }
}

output "push_command_example" {
  description = "The build-and-push shape CI needs, so the contract is visible from the module."
  value = join(" && ", [
    "gcloud auth configure-docker ${var.region}-docker.pkg.dev --quiet",
    "docker build -t ${var.region}-docker.pkg.dev/${var.project_id}/${google_artifact_registry_repository.this.repository_id}/api:$GIT_SHA apps/api",
    "docker push ${var.region}-docker.pkg.dev/${var.project_id}/${google_artifact_registry_repository.this.repository_id}/api:$GIT_SHA",
  ])
}
