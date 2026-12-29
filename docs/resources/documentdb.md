---
page_title: "vayucloud_documentdb Resource - terraform-provider-vayucloud"
subcategory: ""
description: |-
  Manages a managed DocumentDB database instance on VayuCloud PaaS, including compute flavor, persistent storage, S3-compatible external backups, and engagement tags.
---

# vayucloud_documentdb

## Overview

Manages a managed DocumentDB service on VayuCloud PaaS within the authenticated engagement scope (`business_unit_id` and `environment_id`).

Provisioning, updates, and deletion are asynchronous; the provider polls VayuCloud PaaS audit logs until each operation completes.

In-place updates are supported for:

- `instance_flavor` (flavor resize)
- `storage_capacity` (persistent disk resize)
- `enable_documentdb_backup` and `disable_s3_backup` (S3-compatible backup configuration and disable toggle)
- `tags` (engagement tag association updates)

Changing `business_unit_id`, `environment_id`, `instance_name`, or `version` forces resource replacement.

Read-only external S3-compatible backup status is exposed as `s3_backup_status` (`Enabled` or `Disabled`).

## Example Usage

### Basic DocumentDB Instance

```hcl
data "vayucloud_documentdb_versions" "available" {}
data "vayucloud_documentdb_flavors" "available" {}

resource "vayucloud_documentdb" "example" {
  business_unit_id = var.business_unit_id
  environment_id   = var.environment_id
  instance_name    = var.instance_name
  instance_flavor  = data.vayucloud_documentdb_flavors.available.flavors[0].name   # e.g., "DB.DocumentDB.D4(4-16)"
  version          = data.vayucloud_documentdb_versions.available.versions[0].name # e.g., "2.5.0"
  username         = "docdb_admin"
  password         = var.documentdb_password # 8-50 chars: uppercase, lowercase, digit, special char
  replicas         = "1"
  storage_capacity = 20
}
```

### DocumentDB Instance with External S3 Backup and Tags

```hcl
resource "vayucloud_documentdb" "with_backup" {
  business_unit_id = var.business_unit_id
  environment_id   = var.environment_id
  instance_name    = var.instance_name
  instance_flavor  = "DB.DocumentDB.D4(4-16)"
  version          = "2.5.0"
  username         = "docdb_admin"
  password         = var.documentdb_password
  replicas         = "1"
  storage_capacity = 50

  enable_documentdb_backup = {
    backup_access_id         = var.s3_backup_access_key
    backup_access_secret_key = var.s3_backup_secret_key
    backup_url               = "https://documentdb-backup.ipstorage.tatacommunications.com"
    bucket_name              = "documentdb-backup"
    retention_days           = "7"
  }

  disable_s3_backup = false

  tags = var.tags
}
```

## Schema / Argument Reference

### Required

- `business_unit_id` (Number) Business unit identifier within the authenticated engagement. Use `vayucloud_business_unit_per_engagement` to list valid IDs. Changing forces replacement.
- `environment_id` (Number) Environment identifier within the business unit. Use `vayucloud_environments_per_engagement` to list valid IDs. Changing forces replacement.
- `instance_flavor` (String) Compute flavor SKU code for the DocumentDB instance (for example, `DB.DocumentDB.D4(4-16)`). Use `vayucloud_documentdb_flavors` to list supported values. Can be updated in place.
- `instance_name` (String) Unique deployment name for the DocumentDB instance within the PaaS namespace. Changing forces replacement.
- `password` (String, Sensitive) Administrator password for the managed DocumentDB database (8–50 characters; must include uppercase, lowercase, digit, and special character). Write-only; sent at create and not returned by the API on read.
- `replicas` (String) Number of DocumentDB replicas as a string (for example, `"1"`).
- `storage_capacity` (Number) Persistent volume size in GB. Can be updated in place to resize storage.
- `username` (String) Administrator username for the managed DocumentDB database.
- `version` (String) DocumentDB software version to deploy (for example, `"2.5.0"`). Use `vayucloud_documentdb_versions` to list supported versions. Changing forces replacement.

### Optional

- `disable_s3_backup` (Boolean) Computed from the platform object-store backup flag on read (`true` when S3 backup is disabled, `false` when enabled). Set to `true` on update to disable external S3 backup (on a `false` -> `true` transition). While `true`, changes to `enable_documentdb_backup` do not re-enable S3 backup until `disable_s3_backup` is set back to `false`.
- `enable_documentdb_backup` (Attributes) External S3-compatible object-store backup configuration for DocumentDB. When configured, enables automated backups to the specified bucket. See [Nested Schema for `enable_documentdb_backup`](#nestedatt--enable_documentdb_backup).
- `tags` (Attributes List) Engagement tags to associate with the DocumentDB instance. Tags must already exist on the engagement (discover with `vayucloud_tags`). Can be updated in place. See [Nested Schema for `tags`](#nestedatt--tags).

### Read-Only

- `audit_id` (String) Platform audit identifier from the create operation. Preserved in state and not updated on subsequent reads or updates.
- `id` (String) Unique platform identifier of the DocumentDB instance (`ciMasterId`).
- `s3_backup_status` (String) Read-only status of external object-store (S3-compatible) backup on the instance: `Enabled` or `Disabled`. Cannot be set in configuration.

<a id="nestedatt--enable_documentdb_backup"></a>
### Nested Schema for `enable_documentdb_backup`

Required:

- `backup_access_id` (String) Access key ID for the S3-compatible backup object store.
- `backup_access_secret_key` (String, Sensitive) Secret access key for the S3-compatible backup object store. If omitted by the API on read, Terraform retains the prior state value.
- `backup_url` (String) Base endpoint URL of the S3-compatible backup object store.
- `bucket_name` (String) Name of the existing object-store bucket used to store DocumentDB backups.
- `retention_days` (String) Number of days to retain backup objects as a string (for example, `"7"`).

<a id="nestedatt--tags"></a>
### Nested Schema for `tags`

Required:

- `description` (String) Tag description or value.
- `id` (Number) Platform tag identifier from the engagement tag catalog.
- `name` (String) Tag name matching the specified `id` in the engagement tag catalog.

## Attribute Details

- **Connection endpoints**: The `vayucloud_documentdb` resource does not expose `ingress_url` or port attributes directly on the resource schema; use the `vayucloud_documentdb` data source to inspect instance details including `ingress_url`, `ports`, `read_write_port`, and `read_port`.
- **Flavor normalization**: Catalog flavors such as `DB.DocumentDB.D4(4-16)` and API-shortened SKUs such as `DB.DocumentDB.D4` compare equal so state remains clean after refresh.
- **`s3_backup_status`**: Populated from the platform after the instance exists. Values are `Enabled` when external object-store backup is active, otherwise `Disabled`.
- **External S3 backup management**: External S3-compatible backups are managed through `enable_documentdb_backup` and `disable_s3_backup`.
- **Write-only credentials**: `password` is sent only at create and is never returned on read. Pass it through a sensitive Terraform variable and keep it configured after import.
- **Tag validation**: Every entry in `tags` is validated against the engagement tag catalog (`id` and matching `name`) before create or update.

## Import

Existing DocumentDB instances can be imported using their platform `ci_master_id` (the same value as `id`):

```shell
terraform import vayucloud_documentdb.example 500456
```

Import sets `id` and refreshes readable attributes from the platform API. Because `password` is write-only, you must provide `password` in your Terraform configuration after importing.

## Additional Notes

- Ensure the target object-store bucket exists before enabling `enable_documentdb_backup`.
- Only the numeric `ci_master_id` string is accepted for import (no commas or slashes).
