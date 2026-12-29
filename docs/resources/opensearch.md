---
page_title: "vayucloud_opensearch Resource - terraform-provider-vayucloud"
subcategory: ""
description: |-
  Manages a managed OpenSearch search and analytics cluster on VayuCloud PaaS, including compute flavor, replica count, persistent storage, and engagement tags.
---

# vayucloud_opensearch

## Overview

Manages a managed OpenSearch service on VayuCloud PaaS within the authenticated engagement scope (`business_unit_id` and `environment_id`).

Provisioning, updates, and deletion are asynchronous; the provider polls VayuCloud PaaS audit logs until each operation completes.

In-place updates are supported for:

- `instance_flavor` (flavor resize)
- `replicas` (replica count scaling)
- `storage_capacity` (persistent disk resize)
- `tags` (engagement tag association updates)

Changing `business_unit_id`, `environment_id`, `instance_name`, or `opensearch_version` forces resource replacement.

## Example Usage

### Managed OpenSearch Cluster

```hcl
data "vayucloud_opensearch_versions" "available" {}
data "vayucloud_opensearch_flavors" "available" {}

resource "vayucloud_opensearch" "example" {
  business_unit_id = var.business_unit_id
  environment_id   = var.environment_id
  instance_name    = var.instance_name
  opensearch_version = data.vayucloud_opensearch_versions.available.versions[0].name # e.g., "3.2.0"
  instance_flavor    = data.vayucloud_opensearch_flavors.available.flavors[0].name   # e.g., "VJS.A8"
  storage_capacity   = 50
  replicas           = 3
  password           = var.opensearch_password # 8-50 chars: uppercase, lowercase, digit, special char

  tags = var.tags
}
```

## Schema / Argument Reference

### Required

- `business_unit_id` (Number) Business unit identifier within the authenticated engagement. Use `vayucloud_business_unit_per_engagement` to list valid IDs. Changing forces replacement.
- `environment_id` (Number) Environment identifier within the business unit. Use `vayucloud_environments_per_engagement` to list valid IDs. Changing forces replacement.
- `instance_flavor` (String) Compute flavor SKU code for the OpenSearch nodes (for example, `VJS.A8`). Use `vayucloud_opensearch_flavors` to list supported values. Can be updated in place.
- `instance_name` (String) Unique deployment name for the OpenSearch instance within the PaaS namespace. Changing forces replacement.
- `opensearch_version` (String) OpenSearch software version to deploy (for example, `3.2.0`). Use `vayucloud_opensearch_versions` to list supported versions. Changing forces replacement.
- `password` (String, Sensitive) Administrator password for the OpenSearch instance (8–50 characters; must include uppercase, lowercase, digit, and special character). Write-only; sent at create and preserved in state across refreshes.
- `storage_capacity` (Number) Persistent volume size in GB. Can be updated in place to resize storage.

### Optional

- `replicas` (Number) Number of OpenSearch replicas. Optional and computed; defaults to `1` at create when omitted or `<= 0`. Can be updated in place.
- `tags` (Attributes List) Engagement tags to associate with the OpenSearch instance. Tags must already exist on the engagement (discover with `vayucloud_tags`). Can be updated in place. See [Nested Schema for `tags`](#nestedatt--tags).

### Read-Only

- `audit_id` (String) Platform audit identifier from the create operation. Preserved in state and not updated on subsequent reads or updates.
- `id` (String) Unique platform identifier of the OpenSearch instance (`ciMasterId`).
- `ingress_url` (String) Ingress IP address or URL exposed for connecting to the OpenSearch cluster.
- `ports` (List of String) Service port numbers exposed by the OpenSearch instance.

<a id="nestedatt--tags"></a>
### Nested Schema for `tags`

Required:

- `description` (String) Tag description or value.
- `id` (Number) Platform tag identifier from the engagement tag catalog.
- `name` (String) Tag name matching the specified `id` in the engagement tag catalog.

## Attribute Details

- **Default replicas**: If `replicas` is omitted (or set to `<= 0`), the provider defaults it to `1` at create time and persists `1` to state.
- **Platform backup**: Platform-managed backup is not configurable on `vayucloud_opensearch` and is disabled by default during creation.
- **Flavor normalization**: Catalog flavor strings with a parenthetical vCPU-RAM suffix and API-shortened SKUs compare equal to prevent state drift.
- **Write-only credentials**: `password` is never returned by the read API. Supply it via a sensitive variable and retain it in configuration after `terraform import`.

## Import

Existing OpenSearch instances can be imported using their platform `ci_master_id` (the same value as `id`):

```shell
terraform import vayucloud_opensearch.example 500456
```

Import sets `id` and refreshes readable attributes from the platform API. Because `password` is write-only, you must provide `password` in your Terraform configuration after importing.

## Additional Notes

- Tags must already exist in the engagement tag catalog before associating them with an OpenSearch instance.
- Only the numeric `ci_master_id` string is accepted for import (no commas or slashes).
