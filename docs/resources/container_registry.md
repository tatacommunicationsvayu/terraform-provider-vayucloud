---
page_title: "vayucloud_container_registry Resource - terraform-provider-vayucloud"
subcategory: ""
description: |-
  Manages a dedicated cluster-hosted Harbor Container Registry instance on VayuCloud PaaS, including version, persistent storage, platform backups, and engagement tags.
---

# vayucloud_container_registry

## Overview

Manages a dedicated, cluster-hosted **Container Registry** (powered by Harbor) on VayuCloud PaaS within the authenticated engagement scope (`business_unit_id` and `environment_id`). It stores and distributes OCI-compliant container images and Helm charts inside your engagement environment.

> **Note:** VayuCloud offers two container registry resources:
> - `vayucloud_container_registry` — provisions a dedicated Harbor registry instance inside a business unit and environment.
> - `vayucloud_vayu_container_registry` — provisions a shared multi-tenant Vayu Container Registry (VCR) project at a data center (`endpoint_code`) with configurable `storage_class` and `internet_facing` access.

Provisioning, updates, and deletion are asynchronous; the provider polls VayuCloud PaaS audit logs until each operation completes.

In-place updates are supported for:

- `storage_capacity` (persistent disk resize)
- `container_registry_backup` (platform-managed backup toggle)
- `tags` (engagement tag association updates)

Changing `business_unit_id`, `environment_id`, `instance_name`, or `registry_version` forces resource replacement.

## Example Usage

### Dedicated Cluster-Hosted Container Registry

```hcl
data "vayucloud_harbor_versions" "available" {}

resource "vayucloud_container_registry" "example" {
  business_unit_id = var.business_unit_id
  environment_id   = var.environment_id
  instance_name    = var.instance_name
  registry_version = data.vayucloud_harbor_versions.available.versions[0].name # e.g., "2.13.1"
  password         = var.registry_admin_password # 8-50 chars: uppercase, lowercase, digit, special char
  storage_capacity = 50                          # Persistent volume size in GB (defaults to 1 if omitted)

  # Enable automated platform-managed backup
  container_registry_backup = "true"

  tags = var.tags
}
```

## Schema / Argument Reference

### Required

- `business_unit_id` (Number) Business unit identifier within the authenticated engagement. Use `vayucloud_business_unit_per_engagement` to list valid IDs. Changing forces replacement.
- `environment_id` (Number) Environment identifier within the business unit. Use `vayucloud_environments_per_engagement` to list valid IDs. Changing forces replacement.
- `instance_name` (String) Unique deployment name for the container registry instance within the PaaS namespace. Changing forces replacement.
- `password` (String, Sensitive) Administrator password for the Harbor container registry (8–50 characters; must include uppercase, lowercase, digit, and special character). Write-only; sent at create and never returned by the API on read.
- `registry_version` (String) Harbor container registry version to deploy (for example, `2.13.1`). Use `vayucloud_harbor_versions` to list supported versions. Changing forces replacement.

### Optional

- `container_registry_backup` (String) Whether platform-managed backup is enabled (`"true"` or `"false"`). Optional and computed; defaults to `"false"` at create when omitted. Can be toggled in place on update.
- `storage_capacity` (Number) Persistent volume size in GB for storing container images and Helm charts. Optional and computed; defaults to `1` GB at create when omitted or `0`. Can be updated in place.
- `tags` (Attributes List) Engagement tags to associate with the container registry instance. Tags must already exist on the engagement (discover with `vayucloud_tags`). Can be updated in place. See [Nested Schema for `tags`](#nestedatt--tags).

### Read-Only

- `audit_id` (String) Platform audit identifier from the create operation. Preserved in state and not updated on subsequent reads or updates.
- `id` (String) Unique platform identifier of the container registry instance (`ciMasterId`).

<a id="nestedatt--tags"></a>
### Nested Schema for `tags`

Required:

- `description` (String) Tag description or value.
- `id` (Number) Platform tag identifier from the engagement tag catalog.
- `name` (String) Tag name matching the specified `id` in the engagement tag catalog.

## Attribute Details

- **Defaults at create**: On create, the provider always sets `replicas = "1"`. If `storage_capacity` is omitted or `0`, it defaults to `1` GB. If `container_registry_backup` is omitted, it defaults to `"false"`.
- **Backup cleanup on delete**: When deleting the registry, associated platform-managed backup resources are automatically cleaned up alongside the service.
- **Write-only credentials**: `password` is sent only at create and never returned on read. Store it in a sensitive variable and keep it configured after `terraform import`.

## Import

Existing container registry instances can be imported using their platform `ci_master_id` (the same value as `id`):

```shell
terraform import vayucloud_container_registry.example 500456
```

Import sets `id` and refreshes readable attributes from the platform API. Because `password` is write-only, you must provide `password` in your Terraform configuration after importing.

## Additional Notes

- Tags must already exist in the engagement tag catalog before associating them with a container registry instance.
- Only the numeric `ci_master_id` string is accepted for import (no commas or slashes).
