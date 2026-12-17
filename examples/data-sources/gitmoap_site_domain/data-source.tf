data "gitmoap_repository_by_path" "api" {
  full_path = "acme/platform/api"
}

resource "gitmoap_repository_site" "docs" {
  repo_id = data.gitmoap_repository_by_path.api.repository_id
  name    = "docs"
}

resource "gitmoap_site_domain" "docs" {
  site_id = gitmoap_repository_site.docs.site_id
  domain  = "docs.acme.example"
}

data "gitmoap_site_domain" "example" {
  domain_id = gitmoap_site_domain.docs.domain_id
  site_id   = gitmoap_repository_site.docs.site_id
}
