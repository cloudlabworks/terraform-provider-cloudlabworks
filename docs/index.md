---
page_title: "CloudLab Works Provider"
description: |-
  Read-only provider for the public CloudLab Works API. Returns documented Nutanix Cloud Clusters (NC2) onboarding permission lists with their source and fetch date.
---

# CloudLab Works Provider

A read-only provider for the public [CloudLab Works API](https://api.cloudlabworks.dev/). It returns the onboarding permission lists that Nutanix documents for Nutanix Cloud Clusters (NC2) on AWS, Azure and Google Cloud, together with the source page and the date the list was fetched.

The provider has one data source, [`cloudlabworks_nc2_permissions`](data-sources/nc2_permissions.md), and no resources.

## What it does not do

- It does not contact your cloud account, and it needs no credentials.
- It does not create, change or grant anything. A plan that uses only this provider has no managed resource changes.
- It does not check the effective permissions of any identity. The lists are reference material taken from public documentation.

## Example usage

```terraform
terraform {
  required_providers {
    cloudlabworks = {
      source  = "cloudlabworks/cloudlabworks"
      version = "~> 0.1"
    }
  }
}

data "cloudlabworks_nc2_permissions" "aws" {
  cloud = "aws"
  role  = "onboarding-user"
}

output "aws_onboarding" {
  value = {
    count      = data.cloudlabworks_nc2_permissions.aws.permission_count
    lists      = data.cloudlabworks_nc2_permissions.aws.lists
    source_url = data.cloudlabworks_nc2_permissions.aws.source_url
    fetched_at = data.cloudlabworks_nc2_permissions.aws.fetched_at
  }
}
```

## Configuration

The provider takes no arguments. A `provider "cloudlabworks" {}` block is optional.

## Network access

Each data source read makes one unauthenticated HTTPS GET request to `api.cloudlabworks.dev`, with a 10 second timeout. Redirects are not followed. If the request fails, or the response does not match the requested cloud and role, the plan fails. The provider never returns cached or stale data.

## Platforms

Signed builds are published for macOS, Linux and Windows on amd64 and arm64. The provider uses Terraform plugin protocol version 6 and installs from both the Terraform Registry and the OpenTofu Registry.
