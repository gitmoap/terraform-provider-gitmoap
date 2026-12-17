data "gitmoap_repository_by_path" "service_template" {
  full_path = "acme/platform/service-template"
}

# What starting a repository from the template would copy and create, and anything that would
# refuse it, read at its default branch.
data "gitmoap_repository_template" "service" {
  repo_id = data.gitmoap_repository_by_path.service_template.repository_id
}
