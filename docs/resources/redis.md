---
page_title: "vayucloud_redis Resource - terraform-provider-vayucloud"
subcategory: ""
description: |-
  Manages a managed Redis instance on VayuCloud PaaS, including deployment mode, compute flavor, replicas, persistent storage, platform backups, and engagement tags.
---

# vayucloud_redis

## Overview

Manages a managed Redis in-memory data store on VayuCloud PaaS within the authenticated engagement scope (`business_unit_id` and `environment_id`).

Provisioning, updates, and deletion are asynchronous; the provider polls VayuCloud PaaS audit logs until each operation completes.

In-place updates are supported for:

- `configuration_and_storage_capacity.redis_flavor` (flavor resize)
- `configuration_and_storage_capacity.redis_replica` (replica scaling)
- `configuration_and_storage_capacity.storage_capacity` (persistent disk resize)
- `redis_backup` (platform-managed backup toggle)
- `tags` (engagement tag association updates)

Changing `business_unit_id`, `environment_id`, `instance_name`, `redis_type`, or `redis_version` forces resource replacement.

## Example Usage

### Standalone Redis Instance

```hcl
data "vayucloud_redis_versions" "available" {}
data "vayucloud_redis_flavors" "available" {}

resource "vayucloud_redis" "example" {
  business_unit_id = var.business_unit_id
  environment_id   = var.environment_id
  instance_name    = var.instance_name
  redis_type       = "standalone"
  redis_version    = data.vayucloud_redis_versions.available.versions[0].name # e.g., "7.0.5"

  configuration_and_storage_capacity = {
    redis_flavor     = data.vayucloud_redis_flavors.available.flavors[0].name # e.g., "DP.Redis.B4(4-8)"
    password         = var.redis_password # 8-50 chars: uppercase, lowercase, digit, special char
    redis_replica    = 1
    storage_capacity = 20
  }

  redis_backup = "false"

  tags = var.tags
}
```

## Schema / Argument Reference

### Required

- `business_unit_id` (Number) Business unit identifier within the authenticated engagement. Use `vayucloud_business_unit_per_engagement` to list valid IDs. Changing forces replacement.
- `configuration_and_storage_capacity` (Attributes) Compute flavor, replica count, persistent storage capacity, and administrator password for the Redis instance. See [Nested Schema for `configuration_and_storage_capacity`](#nestedatt--configuration_and_storage_capacity).
- `environment_id` (Number) Environment identifier within the business unit. Use `vayucloud_environments_per_engagement` to list valid IDs. Changing forces replacement.
- `instance_name` (String) Unique deployment name for the Redis instance within the PaaS namespace. Changing forces replacement.
- `redis_type` (String) Redis deployment mode (for example, `standalone` or `cluster`). Changing forces replacement.
- `redis_version` (String) Redis software version to deploy (for example, `7.0.5`). Use `vayucloud_redis_versions` to list supported versions. Changing forces replacement.

### Optional

- `redis_backup` (String) Whether platform-managed backup is enabled (`"true"` or `"false"`). Optional and computed; defaults to `"false"` at create when omitted. Can be toggled in place on update.
- `tags` (Attributes List) Engagement tags to associate with the Redis instance. Tags must already exist on the engagement (discover with `vayucloud_tags`). Can be updated in place. See [Nested Schema for `tags`](#nestedatt--tags).

### Read-Only

- `access_url` (String) Redis access URL or ingress endpoint exposed for external connections.
- `audit_id` (String) Platform audit identifier from the create operation. Preserved in state and not updated on subsequent reads or updates.
- `id` (String) Unique platform identifier of the Redis instance (`ciMasterId`).
- `ports` (List of String) Service port numbers exposed by the Redis instance.

<a id="nestedatt--configuration_and_storage_capacity"></a>
### Nested Schema for `configuration_and_storage_capacity`

Required:

- `password` (String, Sensitive) Administrator password for the Redis instance (8–50 characters; must include uppercase, lowercase, digit, and special character). Write-only; sent at create and preserved in state across refreshes.
- `redis_flavor` (String) Compute flavor SKU code for the Redis instance (for example, `DP.Redis.B4(4-8)`). Use `vayucloud_redis_flavors` to list supported values. Can be updated in place.

Optional:

- `redis_replica` (Number) Number of Redis replicas. Optional and computed; defaults to `1` at create when omitted or `<= 0`. Can be updated in place.
- `storage_capacity` (Number) Persistent volume size in GB. Optional and computed; defaults to `1` at create when omitted or `<= 0`. Can be updated in place.

<a id="nestedatt--tags"></a>
### Nested Schema for `tags`

Required:

- `description` (String) Tag description or value.
- `id` (Number) Platform tag identifier from the engagement tag catalog.
- `name` (String) Tag name matching the specified `id` in the engagement tag catalog.

## Attribute Details

- **Defaults at create**: If `configuration_and_storage_capacity.redis_replica` or `configuration_and_storage_capacity.storage_capacity` are omitted (or set to `<= 0`), the provider sends `1` (1 replica / 1 GB) in the create request and records the resolved value in state. If `redis_backup` is omitted, it defaults to `"false"`.
- **Platform backup cleanup on delete**: When deleting a Redis instance, associated platform-managed backup resources are automatically cleaned up alongside the service.
- **Flavor normalization**: Catalog flavors such as `DP.Redis.B4(4-8)` and API-shortened SKUs are compared equivalently so state does not drift.
- **Write-only credentials**: `configuration_and_storage_capacity.password` is sent only on create and never returned by the read API. Always supply it via a sensitive variable and retain it in configuration after import.

## Import

Existing Redis instances can be imported using their platform `ci_master_id` (the same value as `id`):

```shell
terraform import vayucloud_redis.example 500456
```

Import sets `id` and refreshes readable attributes from the platform API. Because `configuration_and_storage_capacity.password` is write-only, you must provide `password` in your Terraform configuration after importing.

## Additional Notes

- Tags must already exist in the engagement catalog before associating them with a Redis instance.
- Only the numeric `ci_master_id` string is accepted for import (no commas or slashes).
