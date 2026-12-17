data "gitmoap_repository_by_path" "api" {
  full_path = "acme/platform/api"
}

# Merge requests are scanned too, and the code analyzer leaves the test fixtures out.
resource "gitmoap_repository_scanning" "api" {
  repo_id        = data.gitmoap_repository_by_path.api.repository_id
  enabled        = true
  merge_requests = true
  analyzer_settings = jsonencode({
    code = { exclude = ["testdata/**"] }
  })
}
