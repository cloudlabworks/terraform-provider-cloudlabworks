terraform {
  required_providers {
    cloudlabworks = {
      source  = "cloudlabworks/cloudlabworks"
      version = "0.1.0"
    }
  }
}

data "cloudlabworks_nc2_permissions" "roles" {
  for_each = {
    aws_onboarding = ["aws", "onboarding-user"]
    azure_app      = ["azure", "nc2-app"]
    gcp_console    = ["gcp", "console-sa"]
    gcp_nodes      = ["gcp", "nodes-sa"]
  }
  cloud = each.value[0]
  role  = each.value[1]
}

output "permissions" {
  value = {
    for key, entry in data.cloudlabworks_nc2_permissions.roles : key => {
      count      = entry.permission_count
      lists      = entry.lists
      source_url = entry.source_url
      fetched_at = entry.fetched_at
    }
  }
}
