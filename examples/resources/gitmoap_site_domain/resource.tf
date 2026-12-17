data "gitmoap_repository_by_path" "api" {
  full_path = "acme/platform/api"
}

resource "gitmoap_repository_site" "docs" {
  repo_id = data.gitmoap_repository_by_path.api.repository_id
  name    = "docs"
}

# The site, at a subdomain of your own. It serves there once the two records below are found and
# its certificate is issued, which happens on its own: create them with your DNS provider's
# resource, from records.
resource "gitmoap_site_domain" "docs" {
  site_id = gitmoap_repository_site.docs.site_id
  domain  = "docs.acme.example"
}

output "docs_dns_records" {
  value = {
    for record in gitmoap_site_domain.docs.records : record.type => {
      name  = record.name
      value = record.value
    }
  }
}
