data "gitmoap_repository_by_path" "api" {
  full_path = "acme/platform/api"
}

# The API's documentation, a single-page application: a path that matches no file serves the index.
# A pipeline, or `gitmoap pages deploy`, publishes what it serves. A site starts private, and is
# opened to more people from the web app.
resource "gitmoap_repository_site" "docs" {
  repo_id      = data.gitmoap_repository_by_path.api.repository_id
  name         = "docs"
  spa_fallback = true
}

output "docs_url" {
  value = gitmoap_repository_site.docs.url
}
