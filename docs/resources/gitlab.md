---
page_title: "vayucloud_gitlab Resource - terraform-provider-vayucloud"
subcategory: ""
description: |-
  Manages a Vayu GitLab Service instance on VayuCloud PaaS, providing managed Git repository hosting, CI/CD, compute/storage scaling, platform backups, and engagement tags.
---

# vayucloud_gitlab

## Overview

Manages a **Vayu GitLab Service** instance on VayuCloud PaaS within the authenticated engagement scope (`business_unit_id` and `environment_id`). Vayu GitLab provides a fully managed GitLab platform for Git version control, CI/CD automation, issue tracking, merge requests, role-based access control (RBAC), and observability through integrated Grafana dashboards.

Provisioning, updates, and deletion are asynchronous; the provider polls VayuCloud PaaS audit logs until each operation completes.

In-place updates are supported for:

- `instance_flavor` (compute flavor resize)
- `storage_capacity` (persistent storage expansion)
- `gitlab_backup` (platform-managed backup toggle for repositories, configurations, and user data)
- `tags` (engagement tag association updates)

Changing `business_unit_id`, `environment_id`, `instance_name`, `gitlab_version`, `pricing_model`, or `storage_flavor` forces resource replacement.

## Example Usage

### Managed GitLab Instance

```hcl
data "vayucloud_gitlab_versions" "available" {}

data "vayucloud_gitlab_flavors" "available" {
  endpoint_id = var.endpoint_id
}

resource "vayucloud_gitlab" "example" {
  business_unit_id = var.business_unit_id
  environment_id   = var.environment_id
  instance_name    = var.instance_name
  gitlab_version   = data.vayucloud_gitlab_versions.available.versions[0].name # e.g., "17.6.2"
  password         = var.gitlab_admin_password # 8-50 chars: uppercase, lowercase, digit, special char

  # Discover valid flavors, pricing models, and storage SKUs with vayucloud_gitlab_flavors
  instance_flavor  = data.vayucloud_gitlab_flavors.available.flavors[0].name # e.g., "VGS.B16(16-32)"
  pricing_model    = "hourly"                                                        # e.g., "hourly", "reserved_1"
  storage_flavor   = "VGS.ST"
  storage_capacity = 50 # Persistent volume size in GB

  # Enable or disable automated platform-managed backup for repositories and configurations
  gitlab_backup = "true"

  tags = var.tags
}
```

## Schema / Argument Reference

### Required

- `business_unit_id` (Number) Business unit identifier within the authenticated engagement. Use `vayucloud_business_unit_per_engagement` to list valid IDs. Changing forces replacement.
- `environment_id` (Number) Environment identifier within the business unit (for example, Dev, UAT, Prod). Use `vayucloud_environments_per_engagement` to list valid IDs. Changing forces replacement.
- `gitlab_version` (String) GitLab software version to deploy (for example, `17.6.2`). Use `vayucloud_gitlab_versions` to list supported versions. Changing forces replacement.
- `instance_name` (String) Unique deployment name for the GitLab instance within the PaaS namespace. Changing forces replacement.
- `password` (String, Sensitive) Initial administrator password for the GitLab instance (8–50 characters; must include uppercase, lowercase, digit, and special character). Write-only; sent at create and never returned by the API on read.
- `pricing_model` (String) Pricing model for compute and persistent storage (for example, `hourly` or `reserved_1`). Discover supported values from `vayucloud_gitlab_flavors` (`pricing_model[].name`). Create-only; applied to both compute and persistent storage. Changing forces replacement.
- `storage_flavor` (String) Storage SKU for the GitLab persistent volume (for example, `VGS.ST`). Discover supported values from `vayucloud_gitlab_flavors` (`storage_options[].name`). Create-only. Changing forces replacement.

### Optional

- `gitlab_backup` (String) Whether automated platform-managed backup is enabled (`"true"` or `"false"`) for repositories, configurations, and user data. Optional and computed; defaults to `"false"` at create when omitted. Can be toggled in place on update.
- `instance_flavor` (String) Compute flavor SKU code defining CPU and memory resources for the GitLab instance (for example, `VGS.B16(16-32)`). Use `vayucloud_gitlab_flavors` to list supported values. Can be updated in place.
- `storage_capacity` (Number) Persistent volume size in GB for storing Git repositories, artifacts, and instance data. Optional and computed. Can be updated in place.
- `tags` (Attributes List) Engagement tags to associate with the GitLab instance. Tags must already exist on the engagement (discover with `vayucloud_tags`). Can be updated in place. See [Nested Schema for `tags`](#nestedatt--tags).

### Read-Only

- `audit_id` (String) Platform audit identifier from the create operation. Preserved in state and not updated on subsequent reads or updates.
- `id` (String) Unique platform identifier of the GitLab instance (`ciMasterId`).
- `ingress_url` (String) Ingress VIP / URL exposed to access the GitLab web UI and Git HTTP/SSH endpoints over the network.

<a id="nestedatt--tags"></a>
### Nested Schema for `tags`

Required:

- `description` (String) Tag description or value.
- `id` (Number) Platform tag identifier from the engagement tag catalog.
- `name` (String) Tag name matching the specified `id` in the engagement tag catalog.

## Attribute Details

- **Single-replica deployment**: On create, the provider always provisions GitLab with `replicas = 1`.
- **Pricing and storage SKU discovery**: Query `vayucloud_gitlab_flavors` for your target `endpoint_id` to retrieve valid `instance_flavor` (`name`), `pricing_model` (`pricing_model[].name`), and `storage_flavor` (`storage_options[].name`) combinations. Both `pricing_model` and `storage_flavor` are create-only and force replacement if modified.
- **Flavor state format**: After refresh, if the API returns a flavor that does not match the configured string (ignoring parenthetical suffixes), the provider formats it as `<skucode>(<cpu>-<memory>)`.
- **Backup cleanup on delete**: When deleting a GitLab instance, associated platform-managed backup resources are automatically cleaned up alongside the service.
- **Write-only credentials**: `password` is sent only at create and is not read back by the API. Supply it via a sensitive variable and retain it in configuration after `terraform import`.

## Import

Existing GitLab instances can be imported using their platform `ci_master_id` (the same value as `id`):

```shell
terraform import vayucloud_gitlab.example 500456
```

Import sets `id` and refreshes readable attributes from the platform API. Because `password` is write-only, you must provide `password` in your Terraform configuration after importing.

## Additional Notes

- After provisioning, use the computed `ingress_url` to access the GitLab web interface or clone/push repositories over Git CLI.
- Instance metrics and CI/CD activity can be monitored from the Vayu Cloud portal under the GitLab instance **Observability** tab (Grafana dashboard).
- Tags must already exist in the engagement tag catalog before associating them with a GitLab instance.
- Only the numeric `ci_master_id` string is accepted for import (no commas or slashes).
