data "gitmoap_group_by_path" "acme" {
  full_path = "acme"
}

# Every repository in the organization is scanned for credentials, and nobody beneath turns that
# off. Code and infrastructure scanning are on by default, for each team to turn off.
resource "gitmoap_group_scanning" "acme" {
  group_id         = data.gitmoap_group_by_path.acme.group_id
  enabled          = true
  enabled_enforced = true
  secrets          = true
  secrets_enforced = true
}
