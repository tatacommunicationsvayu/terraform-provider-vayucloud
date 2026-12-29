---
page_title: "vayucloud_gitlab_versions Data Source - terraform-provider-vayucloud"
subcategory: ""
description: |-
  Lists supported Vayu GitLab Service versions supported on VayuCloud PaaS.
---

# vayucloud_gitlab_versions

## Overview

Lists the supported **GitLab** versions supported on VayuCloud PaaS for provisioning `vayucloud_gitlab` instances.

## Example Usage

```hcl
data "vayucloud_gitlab_versions" "available" {}

output "gitlab_versions" {
  value = [for v in data.vayucloud_gitlab_versions.available.versions : v.name]
}
```

## Schema / Argument Reference

This data source takes no arguments.

### Read-Only

- `versions` (Attributes List) Supported GitLab versions. See [Nested Schema for `versions`](#nestedatt--versions).

<a id="nestedatt--versions"></a>
### Nested Schema for `versions`

Read-Only:

- `name` (String) Supported GitLab version string (for example, `17.5.1`). Pass this value to `vayucloud_gitlab.gitlab_version`.
