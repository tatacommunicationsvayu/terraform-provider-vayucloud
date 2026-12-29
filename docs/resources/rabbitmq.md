---
page_title: "vayucloud_rabbitmq Resource - terraform-provider-vayucloud"
subcategory: ""
description: |-
  Manages a managed RabbitMQ message broker instance on VayuCloud PaaS, supporting Standalone and High Availability (HA) topologies, flavor and storage scaling, and engagement tags.
---

# vayucloud_rabbitmq

## Overview

Manages a managed RabbitMQ messaging service on VayuCloud PaaS within the authenticated engagement scope (`business_unit_id` and `environment_id`). Supports both `Standalone` and High Availability (`HA`) deployment topologies.

Provisioning, updates, and deletion are asynchronous; the provider polls VayuCloud PaaS audit logs until each operation completes.

In-place updates are supported for:

- `deployment_type` (topology update)
- `instance_flavor` (flavor resize)
- `storage_capacity` (persistent disk resize)
- `replicas` (replica count scaling)
- `tags` (engagement tag association updates)

Changing `business_unit_id`, `environment_id`, `instance_name`, or `rabbitmq_version` forces resource replacement.

## Example Usage

### Standalone RabbitMQ Instance

```hcl
data "vayucloud_rabbitmq_versions" "available" {}
data "vayucloud_rabbitmq_flavors" "available" {}

resource "vayucloud_rabbitmq" "standalone" {
  business_unit_id = var.business_unit_id
  environment_id   = var.environment_id
  instance_name    = var.instance_name
  deployment_type  = "Standalone" # Supported values: "Standalone" or "HA"
  rabbitmq_version = data.vayucloud_rabbitmq_versions.available.versions[0].name # e.g., "3.13.1"
  instance_flavor  = data.vayucloud_rabbitmq_flavors.available.flavors[0].name   # e.g., "VJS.A8(8-8)"
  storage_capacity = 20
  replicas         = 1 # Must be 1 for Standalone (default when omitted)
  username         = "admin"
  password         = var.rabbitmq_password # 8-50 chars: uppercase, lowercase, digit, special char
}
```

### High Availability (HA) RabbitMQ Cluster with Tags

```hcl
resource "vayucloud_rabbitmq" "ha" {
  business_unit_id = var.business_unit_id
  environment_id   = var.environment_id
  instance_name    = var.instance_name
  deployment_type  = "HA"
  rabbitmq_version = "3.13.1"
  instance_flavor  = "VJS.A8(8-8)"
  storage_capacity = 50
  replicas         = 3 # Must be 3 or 5 for HA (defaults to 3 when omitted)
  username         = "admin"
  password         = var.rabbitmq_password

  tags = var.tags
}
```

## Schema / Argument Reference

### Required

- `business_unit_id` (Number) Business unit identifier within the authenticated engagement. Use `vayucloud_business_unit_per_engagement` to list valid IDs. Changing forces replacement.
- `deployment_type` (String) Deployment topology for RabbitMQ. Supported values are `Standalone` and `HA` (case-sensitive). Can be updated in place.
- `environment_id` (Number) Environment identifier within the business unit. Use `vayucloud_environments_per_engagement` to list valid IDs. Changing forces replacement.
- `instance_flavor` (String) Compute flavor SKU code for the RabbitMQ instance (for example, `VJS.A8(8-8)`). Use `vayucloud_rabbitmq_flavors` to list supported values. Can be updated in place.
- `instance_name` (String) Unique deployment name for the RabbitMQ instance within the PaaS namespace. Changing forces replacement.
- `password` (String, Sensitive) Administrator password for the RabbitMQ instance (8–50 characters; must include uppercase, lowercase, digit, and special character). Write-only; sent at create and preserved in state across refreshes.
- `rabbitmq_version` (String) RabbitMQ software version to deploy (for example, `3.13.1`). Use `vayucloud_rabbitmq_versions` to list supported versions. Changing forces replacement.
- `storage_capacity` (Number) Persistent volume size in GB. Can be updated in place to resize storage.
- `username` (String) RabbitMQ administrator username.

### Optional

- `replicas` (Number) Number of RabbitMQ replicas. Optional and computed. Defaults and create-time validation rules:
  - When `deployment_type = "Standalone"`: defaults to `1` when omitted or `<= 0`; must be `1`.
  - When `deployment_type = "HA"`: defaults to `3` when omitted or `<= 0`; must be `3` or `5`.
- `tags` (Attributes List) Engagement tags to associate with the RabbitMQ instance. Tags must already exist on the engagement (discover with `vayucloud_tags`). Can be updated in place. See [Nested Schema for `tags`](#nestedatt--tags).

### Read-Only

- `audit_id` (String) Platform audit identifier from the create operation. Preserved in state and not updated on subsequent reads or updates.
- `id` (String) Unique platform identifier of the RabbitMQ instance (`ciMasterId`).
- `ingress_url` (String) Ingress IP address or URL exposed for RabbitMQ client connections.
- `ports` (List of String) Service port numbers exposed by the RabbitMQ instance.
- `url` (String) RabbitMQ management dashboard URL returned by the platform.

<a id="nestedatt--tags"></a>
### Nested Schema for `tags`

Required:

- `description` (String) Tag description or value.
- `id` (Number) Platform tag identifier from the engagement tag catalog.
- `name` (String) Tag name matching the specified `id` in the engagement tag catalog.

## Attribute Details

- **Topology and replica dependency**: `deployment_type` and `replicas` are validated together at create time. Use `Standalone` with `replicas = 1`, or `HA` with `replicas = 3` or `5`. Note that `Standalone` is capitalized, unlike `vayucloud_kafka` which uses lowercase `standalone`.
- **Platform backup**: Platform-managed backup is not configurable on `vayucloud_rabbitmq` and is disabled by default during creation.
- **Flavor normalization**: Catalog flavors with a parenthetical vCPU-RAM suffix (such as `VJS.A8(8-8)`) and API-shortened SKUs (`VJS.A8`) compare equal to prevent state drift.
- **Write-only credentials**: `password` is never returned by the read API. Store it in a sensitive Terraform variable and keep it configured after `terraform import`.

## Import

Existing RabbitMQ instances can be imported using their platform `ci_master_id` (the same value as `id`):

```shell
terraform import vayucloud_rabbitmq.standalone 500456
```

Import sets `id` and refreshes readable attributes from the platform API. Because `password` is write-only, you must provide `password` in your Terraform configuration after importing.

## Additional Notes

- Tags must already exist in the engagement tag catalog before associating them with a RabbitMQ instance.
- Only the numeric `ci_master_id` string is accepted for import (no commas or slashes).
