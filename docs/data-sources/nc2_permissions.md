---
page_title: "cloudlabworks_nc2_permissions Data Source - CloudLab Works"
subcategory: ""
description: |-
  Reads one documented NC2 onboarding permission list and its provenance from the CloudLab Works API.
---

# cloudlabworks_nc2_permissions (Data Source)

Reads one documented Nutanix Cloud Clusters (NC2) onboarding permission list from the public CloudLab Works API, with the source page it came from and the date it was fetched.

The result is reference material from public Nutanix documentation. It is not a check of what any identity in your account can do.

## Example usage

Read all four supported roles:

```terraform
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
```

Use one list, for example the Azure custom role actions:

```terraform
data "cloudlabworks_nc2_permissions" "azure" {
  cloud = "azure"
  role  = "nc2-app"
}

locals {
  nc2_azure_actions      = data.cloudlabworks_nc2_permissions.azure.lists["actions"]
  nc2_azure_data_actions = data.cloudlabworks_nc2_permissions.azure.lists["dataActions"]
}
```

## Supported cloud and role pairs

| `cloud` | `role` | What the list describes | Keys in `lists` |
| --- | --- | --- | --- |
| `aws` | `onboarding-user` | The user that onboards an AWS account to NC2 | `managed_policies`, `roles_created`, `permissions` |
| `azure` | `nc2-app` | The NC2 app registration's custom role | `actions`, `notActions`, `dataActions`, `notDataActions` |
| `gcp` | `console-sa` | The NC2 console service account | `permissions`, `optional` |
| `gcp` | `nodes-sa` | The cluster nodes service account | `permissions`, `optional` |

Any other pair fails the plan before a request is made.

## Argument reference

### Required

- `cloud` (String) The cloud: `aws`, `azure` or `gcp`.
- `role` (String) The role for that cloud. See the table above.

## Attribute reference

- `actor` (String) The identity the list applies to, for example `onboarding-user` or `service-account:nc2-console`.
- `origin` (String) Who publishes the source documentation, for example `nutanix`.
- `source_url` (String) The public documentation page the list was taken from.
- `doc_last_updated` (String) The last-updated date shown on the source page, when the page states one.
- `fetched_at` (String) When CloudLab Works fetched the source page, as an RFC 3339 timestamp.
- `permission_count` (Number) The total number of entries the API reports for this role.
- `lists` (Map of List of String) The permission lists, keyed by list name. The keys depend on the cloud and role. A list can be empty.
- `notes_json` (String) Extra notes from the API as a JSON string. Decode it with `jsondecode()`. The content varies by role and can be an empty object.

## Errors

The read fails, and so does the plan, when:

- the cloud and role pair is not supported
- the API cannot be reached within 10 seconds, or returns a non-success status
- the response does not match the requested cloud and role, or is missing its source, fetch date, count or lists
