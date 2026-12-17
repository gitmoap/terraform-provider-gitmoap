variable "deployment_id" {
  type = string
}

data "gitmoap_repository_by_path" "api" {
  full_path = "acme/platform/api"
}

resource "gitmoap_repository_site" "docs" {
  repo_id = data.gitmoap_repository_by_path.api.repository_id
  name    = "docs"
}

data "gitmoap_site_deployment" "example" {
  deployment_id = var.deployment_id
  site_id       = gitmoap_repository_site.docs.site_id
}
