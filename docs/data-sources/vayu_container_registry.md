---
page_title: "vayucloud_vayu_container_registry Data Source - terraform-provider-vayucloud"
subcategory: ""
description: |-
  Lists shared Vayu Container Registry (VCR / Harbor) projects in the authenticated VayuCloud PaaS engagement, with optional filtering by data center endpoint IDs.
---

# vayucloud_vayu_container_registry

## Overview

Lists shared multi-tenant **Vayu Container Registry (VCR)** Harbor projects for the authenticated VayuCloud PaaS engagement. Optionally filter results by portal data center `endpoint_ids`; when omitted, all endpoints on the engagement are queried.

> **Note:** To list dedicated cluster-hosted Harbor instances, use the `vayucloud_container_registry` data source.

## Example Usage

### List All Shared VCR Projects

```hcl
data "vayucloud_vayu_container_registry" "all" {}

output "vcr_projects" {
  value = [
    for p in data.vayucloud_vayu_container_registry.all.vayu_container_registry_data : {
      id            = p.id
      name          = p.name
      region        = p.region
      status        = p.status
      storage_quota = p.storage_quota
      ingress_vip   = p.ingress_vip
    }
  ]
}
```

### Filter VCR Projects by Endpoint IDs

```hcl
data "vayucloud_vayu_container_registry" "by_endpoint" {
  filters = {
    endpoint_ids      = [var.endpoint_id]
  }
}
```

## Schema / Argument Reference

### Optional

- `filters` (Attributes) Optional endpoint filter (`endpoint_ids` only). When omitted or empty, all endpoints on the engagement are queried. See [Nested Schema for `filters`](#nestedatt--filters).

### Read-Only

- `vayu_container_registry_data` (Attributes List) Shared VCR Harbor projects returned for the engagement and endpoint filter. See [Nested Schema for `vayu_container_registry_data`](#nestedatt--vayu_container_registry_data).

<a id="nestedatt--filters"></a>
### Nested Schema for `filters`

Optional:

- `endpoint_ids` (List of Number) Portal data center endpoint IDs to query (same numeric IDs as `vayucloud_paas_datacenter_per_engagement` nested `id`).

<a id="nestedatt--vayu_container_registry_data"></a>
### Nested Schema for `vayu_container_registry_data`

Read-Only:

- `id` (String) Unique platform identifier (`ciMasterId`) of the VCR project.
- `ingress_vip` (String) Ingress VIP address exposed for the VCR project (when present).
- `last_apply_time` (String) Timestamp of the most recent apply/reconciliation reported by Harbor.
- `memberships` (Attributes List) RBAC project members and roles (sourced from `status.memberships` when present, otherwise `spec.memberships`). See [Nested Schema for `vayu_container_registry_data.memberships`](#nestedatt--vayu_container_registry_data--memberships).
- `name` (String) Harbor project / deployment name.
- `reason` (String) Additional status message or failure reason reported by the platform.
- `region` (String) Portal region / data center display label.
- `status` (String) Project provisioning status (for example, `Success` or `Fail`).
- `storage_quota` (String) Configured storage quota string (for example, `10Gi`).

<a id="nestedatt--vayu_container_registry_data--memberships"></a>
### Nested Schema for `vayu_container_registry_data.memberships`

Read-Only:

- `name` (String) Member username or group name.
- `role` (String) Assigned Harbor project RBAC role (for example, `projectAdmin`, `developer`, `guest`, `maintainer`).
- `type` (String) Member principal type (for example, user or group).

## Attribute Details

- **Endpoint-only filtering**: Shared VCR projects are scoped to data centers rather than business units or environments, so `filters` supports `endpoint_ids` only.
