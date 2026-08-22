variable "project_id" {
  description = "Project the APIs are enabled on."
  type        = string
}

variable "services" {
  description = <<-TEXT
    APIs to enable. GCP ships every service switched off, so this list is the
    difference between "the resource does not exist" and a confusing permission
    error on first apply.
  TEXT
  type        = list(string)
}

variable "disable_on_destroy" {
  description = <<-TEXT
    Whether removing a service from the list switches the API off.

    False by default and that default is the safe one: disabling an API breaks
    every resource using it, including ones this module never created and
    cannot see.
  TEXT
  type        = bool
  default     = false
}
