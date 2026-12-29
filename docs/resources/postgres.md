---
page_title: "vayucloud_postgres Resource - terraform-provider-vayucloud"
subcategory: ""
description: |-
  Manages a managed PostgreSQL database instance on VayuCloud PaaS, including compute flavor, persistent storage, S3-compatible external backups, and engagement tags.
---

# vayucloud_postgres

## Overview

Manages a managed PostgreSQL database service on VayuCloud PaaS within the authenticated engagement scope (`business_unit_id` and `environment_id`).

Provisioning, updates, and deletion are asynchronous; the provider polls VayuCloud PaaS audit logs until each operation completes.

In-place updates are supported for:

- `instance_flavor` (flavor resize)
- `storage_capacity` (persistent disk resize)
- `enable_postgres_backup` and `disable_s3_backup` (S3-compatible backup configuration and disable toggle)
- `tags` (engagement tag association updates)

Changing `business_unit_id`, `environment_id`, `instance_name`, or `version` forces resource replacement.

Read-only external S3-compatible backup status is exposed as `s3_backup_status` (`Enabled` or `Disabled`).

## Example Usage

### Basic PostgreSQL Instance

```hcl
data "vayucloud_postgres_versions" "available" {}
data "vayucloud_postgres_flavors" "available" {}

resource "vayucloud_postgres" "example" {
  business_unit_id = var.business_unit_id
  environment_id   = var.environment_id
  instance_name    = var.instance_name
  instance_flavor  = data.vayucloud_postgres_flavors.available.flavors[0].name   # e.g., "PostgreSQL.B2(2-4)"
  version          = data.vayucloud_postgres_versions.available.versions[0].name # e.g., "17"
  username         = "postgres_admin"
  password         = var.postgres_password # 8-50 chars: uppercase, lowercase, digit, special char
  replicas         = "1"
  storage_capacity = 20
}
```

### PostgreSQL Instance with External S3 Backup and Tags

```hcl
data "vayucloud_tags" "all" {}

resource "vayucloud_postgres" "with_backup" {
  business_unit_id = var.business_unit_id
  environment_id   = var.environment_id
  instance_name    = var.instance_name
  instance_flavor  = "PostgreSQL.B2(2-4)"
  version          = "17"
  username         = "postgres_admin"
  password         = var.postgres_password
  replicas         = "2"
  storage_capacity = 50

  enable_postgres_backup = {
    backup_access_id         = var.s3_backup_access_key
    backup_access_secret_key = var.s3_backup_secret_key
    backup_url               = "https://pgdemobkp.ipstorage.tatacommunications.com"
    bucket_name              = "pgdemobkp"
    retention_days           = "7"
  }

  # Set to true on update to disable external S3 backup without replacing the instance
  disable_s3_backup = false

  # Tags must already exist on the engagement (query with vayucloud_tags)
  tags = var.tags
}
```

## Schema / Argument Reference

### Required

- `business_unit_id` (Number) Business unit identifier within the authenticated engagement. Use `vayucloud_business_unit_per_engagement` to list valid IDs. Changing forces replacement.
- `environment_id` (Number) Environment identifier within the business unit. Use `vayucloud_environments_per_engagement` to list valid IDs. Changing forces replacement.
- `instance_flavor` (String) Compute flavor SKU code for the PostgreSQL instance (for example, `PostgreSQL.B2(2-4)`). Use `vayucloud_postgres_flavors` to list supported values. Can be updated in place.
- `instance_name` (String) Unique deployment name for the PostgreSQL instance within the PaaS namespace. Changing forces replacement.
- `password` (String, Sensitive) Administrator password for the managed PostgreSQL database (8–50 characters; must include uppercase, lowercase, digit, and special character). Write-only; sent at create and not returned by the API on read.
- `replicas` (String) Number of PostgreSQL replicas as a string (for example, `"1"` or `"2"`).
- `storage_capacity` (Number) Persistent volume size in GB. Can be updated in place to resize storage.
- `username` (String) Administrator username for the managed PostgreSQL database.
- `version` (String) PostgreSQL software version to deploy (for example, `"17"`). Use `vayucloud_postgres_versions` to list supported versions. Changing forces replacement.

### Optional

- `disable_s3_backup` (Boolean) Computed from the platform object-store backup flag on read (`true` when S3 backup is disabled, `false` when enabled). Set to `true` on update to disable external S3 backup (on a `false` -> `true` transition). While `true`, changes to `enable_postgres_backup` do not re-enable S3 backup until `disable_s3_backup` is set back to `false`.
- `enable_postgres_backup` (Attributes) External S3-compatible object-store backup configuration for PostgreSQL. When configured, enables automated backups to the specified bucket. See [Nested Schema for `enable_postgres_backup`](#nestedatt--enable_postgres_backup).
- `tags` (Attributes List) Engagement tags to associate with the PostgreSQL instance. Tags must already exist on the engagement (discover with `vayucloud_tags`). Can be updated in place. See [Nested Schema for `tags`](#nestedatt--tags).

### Read-Only

- `audit_id` (String) Platform audit identifier from the create operation. Preserved in state and not updated on subsequent reads or updates.
- `id` (String) Unique platform identifier of the PostgreSQL instance (`ciMasterId`).
- `ingress_url` (String) Ingress IP address or URL exposed for connecting to the PostgreSQL instance.
- `read_port` (String) Service port for read-only PostgreSQL connections.
- `read_write_port` (String) Service port for read-write PostgreSQL connections.
- `s3_backup_status` (String) Read-only status of external object-store (S3-compatible) backup on the instance: `Enabled` or `Disabled`. Cannot be set in configuration.

<a id="nestedatt--enable_postgres_backup"></a>
### Nested Schema for `enable_postgres_backup`

Required:

- `backup_access_id` (String) Access key ID for the S3-compatible backup object store.
- `backup_access_secret_key` (String, Sensitive) Secret access key for the S3-compatible backup object store. If omitted by the API on read, Terraform retains the prior state value.
- `backup_url` (String) Base endpoint URL of the S3-compatible backup object store.
- `bucket_name` (String) Name of the existing object-store bucket used to store PostgreSQL backups.
- `retention_days` (String) Number of days to retain backup objects as a string (for example, `"7"`).

<a id="nestedatt--tags"></a>
### Nested Schema for `tags`

Required:

- `description` (String) Tag description or value.
- `id` (Number) Platform tag identifier from the engagement tag catalog.
- `name` (String) Tag name matching the specified `id` in the engagement tag catalog.

## Attribute Details

- **Engagement scope**: The engagement ID is derived automatically from the authenticated provider credentials. `business_unit_id` and `environment_id` combine with the engagement ID to form the PaaS tenant namespace (`{engagement_id}-{business_unit_id}-{environment_id}`).
- **Flavor normalization**: Catalog flavors often include a parenthetical vCPU-RAM suffix such as `PostgreSQL.B2(2-4)` while the API may return the shortened SKU (`PostgreSQL.B2`). The provider normalizes equivalent SKU strings so state does not drift.
- **`s3_backup_status`**: Populated from the platform after the instance exists. Values are `Enabled` when external object-store backup is active, otherwise `Disabled`.
- **External S3 backup management**: External S3-compatible backups are managed through `enable_postgres_backup` and `disable_s3_backup`. Removing `enable_postgres_backup` on update or transitioning `disable_s3_backup` from `false` to `true` disables the configured S3 backup.
- **Write-only credentials**: `password` is never returned by the read API. Store it in a Terraform variable or secret manager rather than hardcoding it in `.tf` files, and keep it set in configuration after `terraform import`.
- **Tag validation**: Before create or update, the provider validates every entry in `tags` against the engagement tag catalog to confirm that each `id` exists and its `name` matches.

## Import

Existing PostgreSQL instances can be imported using their platform `ci_master_id` (the same value as `id`):

```shell
terraform import vayucloud_postgres.example 500456
```

Import sets `id` and refreshes all readable attributes from the platform API. Because `password` is write-only and not returned by the API, you must supply `password` in your Terraform configuration after importing.

## Additional Notes

- Ensure the target object-store bucket already exists and is reachable from the hosting cluster before configuring `enable_postgres_backup`.
- Do not include commas (`,`) or slashes (`/`) in the import ID; only the numeric `ci_master_id` string is accepted.
