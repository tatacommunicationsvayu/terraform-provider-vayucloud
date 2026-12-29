---
page_title: "vayucloud_vayu_container_registry Resource - terraform-provider-vayucloud"
subcategory: ""
description: |-
  Manages a shared multi-tenant Vayu Container Registry (VCR) project on VayuCloud PaaS, including storage class, quota scaling, engagement tags, and optional internet-facing firewall rules.
---

# vayucloud_vayu_container_registry

## Overview

Manages a shared **Vayu Container Registry (VCR)** project on VayuCloud PaaS. Built on Harbor and compliant with Docker Registry V2 and OCI standards, Vayu Container Registry provides secure storage, distribution, RBAC, vulnerability management, and quota control for Docker/OCI container images and Helm charts within a target data center (`endpoint_code`).

> **Note:** VayuCloud provides two container registry resources:
> - `vayucloud_vayu_container_registry` — provisions a shared multi-tenant VCR project scoped to a data center (`endpoint_code`) with selectable `storage_class` and optional `internet_facing` access.
> - `vayucloud_container_registry` — provisions a dedicated Harbor instance inside a business unit and environment.

Provisioning, updates, and deletion are asynchronous; the provider polls VayuCloud PaaS audit logs until each operation completes.

In-place updates are supported for:

- `storage_capacity` (expanding registry storage quota in GB)
- `tags` (engagement tag association updates)
- `internet_facing` (enabling/disabling public HTTPS ingress and firewall rules — **update-only**, must be omitted on initial create)

Changing `endpoint_code`, `deployment_name`, or `storage_class` forces resource replacement.

## Example Usage

### Step 1: Create Shared Vayu Container Registry (Private Access)

Omit `internet_facing` during initial creation.

```hcl
data "vayucloud_paas_datacenter_per_engagement" "endpoints" {}

resource "vayucloud_vayu_container_registry" "example" {
  # Use endpoint_code from vayucloud_paas_datacenter_per_engagement (e.g., "EP_V2_CHN_AMB", "EP_V2_BL")
  endpoint_code    = "EP_V2_CHN_AMB"
  deployment_name  = "team-app-registry"
  storage_class    = "IOPS 1" # Storage class for registry volumes (create-only)
  storage_capacity = 20       # Storage quota in GB (must be > 0)

  tags = var.tags
}
```

### Step 2: Enable Internet-Facing Access with Source CIDRs (Subsequent Apply)

After the initial create succeeds, add `internet_facing` and run `terraform apply` again to provision public HTTPS ingress (`100Mbps`, `HTTPS`) with scheduled CIDR allow-listing:

```hcl
resource "vayucloud_vayu_container_registry" "example" {
  endpoint_code    = "EP_V2_CHN_AMB"
  deployment_name  = "team-app-registry"
  storage_class    = "IOPS 1"
  storage_capacity = 20

  internet_facing = {
    enable = "true"
    ingress_access_rules = {
      source_addresses    = ["192.168.101.1/32"]
      schedule_start_date = "2026-11-15T00:00:00.000Z" # Required when source_addresses is set (RFC3339)
      schedule_end_date   = "2026-11-20T23:59:59.999Z" # Required when source_addresses is set (RFC3339)
    }
  }
}
```

### Step 2 (Alternative): Enable Internet-Facing Access with a Service Request ID

When opening internet-facing access via an approved Service Request instead of explicit source CIDRs:

```hcl
resource "vayucloud_vayu_container_registry" "example" {
  endpoint_code    = "EP_V2_CHN_AMB"
  deployment_name  = "team-app-registry"
  storage_class    = "IOPS 1"
  storage_capacity = 20

  internet_facing = {
    enable = "true"
    ingress_access_rules = {
      service_request_id  = "REQTCL12345678"           # Mutually exclusive with source_addresses
      schedule_start_date = "2026-11-15T00:00:00.000Z" # Optional; if set, schedule_end_date must also be set
      schedule_end_date   = "2026-11-20T23:59:59.999Z"
    }
  }
}
```

## Schema / Argument Reference

### Required

- `deployment_name` (String) Unique name for the Vayu Container Registry project. Changing forces replacement.
- `endpoint_code` (String) Data center endpoint code on the engagement (for example, `EP_V2_BL` or `EP_V2_CHN_AMB`). Discover valid codes with `vayucloud_paas_datacenter_per_engagement` (`datacenters[].endpoint_code`). Changing forces replacement.
- `storage_capacity` (Number) Storage quota in GB for the registry project. Must be greater than `0`. Can be updated in place.
- `storage_class` (String) Storage class for registry volumes (for example, `IOPS 1` or `IOPS 5`). Discover available storage classes with `vayucloud_vcr_flavors`. Create-only; preserved from state on read. Changing forces replacement.

### Optional

- `internet_facing` (Attributes) Public internet-facing ingress and firewall access configuration. **Must be omitted on initial create** (enforced at both plan and apply time); add in a subsequent `terraform apply` to enable or modify via PATCH. See [Nested Schema for `internet_facing`](#nestedatt--internet_facing).
- `tags` (Attributes List) Engagement tags to associate with the VCR project. Tags must already exist on the engagement (discover with `vayucloud_tags`). Can be updated in place. See [Nested Schema for `tags`](#nestedatt--tags).

### Read-Only

- `audit_id` (String) Platform audit identifier from the create operation. Preserved in state and not updated on subsequent reads or updates.
- `firewall_ci` (String) Platform firewall configuration identifier (`firewallci`) associated with internet-facing rules. Null/empty when internet-facing access is not provisioned.
- `id` (String) Unique platform identifier (`ciMasterId`) assigned to the VCR project.
- `ingress_ip` (String) Private Istio ingress IP address assigned to the VCR project.
- `public_ingress_ip` (String) Public Istio ingress IP address assigned when internet-facing access is enabled. Null/empty when private-only.

<a id="nestedatt--internet_facing"></a>
### Nested Schema for `internet_facing`

Required:

- `enable` (String) Whether internet-facing access is enabled. Supported values: `"true"` or `"false"`. On refresh, synced from `public_ingress_ip` and `firewall_ci` (resolves to `"true"` only when both are populated).

Optional:

- `ingress_access_rules` (Attributes) Firewall access rules required when `internet_facing.enable` is `"true"`. See [Nested Schema for `internet_facing.ingress_access_rules`](#nestedatt--internet_facing--ingress_access_rules).

<a id="nestedatt--internet_facing--ingress_access_rules"></a>
### Nested Schema for `internet_facing.ingress_access_rules`

Optional:

- `schedule_end_date` (String) RFC3339 timestamp for the end of the scheduled internet-facing access window (for example, `2026-11-20T23:59:59.999Z`). Must not be before `schedule_start_date`. Required when `source_addresses` is set; if either schedule date is set, both `schedule_start_date` and `schedule_end_date` must be provided.
- `schedule_start_date` (String) RFC3339 timestamp for the start of the scheduled internet-facing access window (for example, `2026-11-15T00:00:00.000Z`). Required when `source_addresses` is set; if either schedule date is set, both `schedule_start_date` and `schedule_end_date` must be provided.
- `service_request_id` (String) Approved Service Request identifier (for example, `REQTCL12345678`) authorizing internet-facing access when `source_addresses` is omitted. Mutually exclusive with `source_addresses`.
- `source_addresses` (List of String) List of allowed source IP CIDR blocks (for example, `["192.168.101.1/32"]`). Mutually exclusive with `service_request_id`. When set, `schedule_start_date` and `schedule_end_date` are both required.

<a id="nestedatt--tags"></a>
### Nested Schema for `tags`

Required:

- `description` (String) Tag description or value.
- `id` (Number) Platform tag identifier from the engagement tag catalog.
- `name` (String) Tag name matching the specified `id` in the engagement tag catalog.

## Attribute Details

- **Two-step internet-facing workflow**: `internet_facing` is strictly a PATCH-only operation. Including `internet_facing` in the initial create configuration fails plan validation (`internet_facing not supported on create`). Create the registry first, then add `internet_facing` and run `terraform apply`.
- **Firewall rule constraints**: When `internet_facing.enable = "true"`, `ingress_access_rules` is required and must specify **either** `source_addresses` **or** `service_request_id` (never both, never neither). The provider sends `Bandwidth_Size = "100Mbps"` and `services = ["HTTPS"]` automatically, and calculates `numberOfDaysScheduled` inclusively from `schedule_start_date` to `schedule_end_date` when schedule dates are set.
- **Storage class preservation**: Because the platform does not return `storage_class` on read, the provider preserves `storage_class` from Terraform state. After `terraform import`, ensure your configuration specifies the original `storage_class`.
- **Storage quota parsing**: Storage quotas returned by Harbor (such as `"10Gi"`) are automatically parsed into integer gigabytes in `storage_capacity`.

## Import

Existing Vayu Container Registry projects can be imported using their platform `ci_master_id` (the same value as `id`):

```shell
terraform import vayucloud_vayu_container_registry.example 500456
```

Import sets `id` and refreshes readable attributes from the platform API. Ensure `endpoint_code` and `storage_class` are set in your Terraform configuration to match the existing project, as those create-only fields are not returned by `/resources/info`.

## Additional Notes

- After provisioning, access the VCR project from the Vayu Cloud portal to manage repositories, RBAC user roles, tag retention/immutability policies, webhooks, and Grafana observability dashboards.
- Tags must already exist in the engagement tag catalog before associating them with a VCR project.
- Only the numeric `ci_master_id` string is accepted for import (no commas or slashes).
