data "gitmoap_group_by_path" "platform" {
  full_path = "acme/platform"
}

# The platform team's handbook: the group's wiki, published as a site on every change. A site starts
# private, and is opened to more people from the web app.
resource "gitmoap_group_site" "handbook" {
  group_id = data.gitmoap_group_by_path.platform.group_id
  name     = "handbook"
}

resource "gitmoap_group_wiki" "platform" {
  group_id = data.gitmoap_group_by_path.platform.group_id
  enabled  = true
  site_id  = gitmoap_group_site.handbook.site_id
}
