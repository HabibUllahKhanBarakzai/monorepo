output "enabled_services" {
  description = "The APIs now enabled on the project."
  value       = sort([for service in google_project_service.this : service.service])
}
