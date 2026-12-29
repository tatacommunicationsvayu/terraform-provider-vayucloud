---
page_title: "vayucloud_paas_zone_os_lookup Data Source - terraform-provider-vayucloud"
subcategory: ""
description: |-
  Lists container OS template images available in a PaaS zone, optionally filtered by Kubernetes version, for configuring vayucloud_kubernetes_cluster.image_details.
---

# vayucloud_paas_zone_os_lookup

## Overview

Lists the container operating system template images available in a given PaaS `zone_id` for provisioning **Vayu Kubernetes Service (VKS)** worker nodes.

Use `images[].os_make` and `images[].os_version` to populate `vayucloud_kubernetes_cluster.image_details`. Optionally supply `filters.k8s_version` to return only images whose template name matches a specific Kubernetes version.

## Example Usage

### List All Container OS Images in a Zone

```hcl
data "vayucloud_paas_zone_os_lookup" "all" {
  zone_id          = var.zone_id
}

output "zone_images" {
  value = [
    for img in data.vayucloud_paas_zone_os_lookup.all.images : {
      id         = img.id
      name       = img.name
      os_make    = img.os_make
      os_version = img.os_version
    }
  ]
}
```

### Filter Images by Kubernetes Version

```hcl
data "vayucloud_paas_zone_os_lookup" "by_k8s" {
  zone_id          = var.zone_id
  filters = {
    k8s_version      = var.k8s_version
  }
}

output "matching_image_id" {
  value = data.vayucloud_paas_zone_os_lookup.by_k8s.images[0].id
}
```

## Schema / Argument Reference

### Required

- `zone_id` (Number) Zone identifier to query container OS templates for. Discover valid zone IDs with `vayucloud_paas_zone_by_environment`.

### Optional

- `filters` (Attributes) Optional filters to narrow returned container images. See [Nested Schema for `filters`](#nestedatt--filters).

### Read-Only

- `images` (Attributes List) Container OS images available in the zone. See [Nested Schema for `images`](#nestedatt--images).

<a id="nestedatt--filters"></a>
### Nested Schema for `filters`

Optional:

- `k8s_version` (String) Kubernetes version filter (for example, `v1.34.6`). Returns only images whose parsed Kubernetes version in `name` matches the normalized version string.

<a id="nestedatt--images"></a>
### Nested Schema for `images`

Read-Only:

- `id` (Number) Numeric container image ID.
- `name` (String) Template image name (typically includes OS and Kubernetes version).
- `os_make` (String) Operating system vendor or distribution (for example, `Ubuntu`).
- `os_model` (String) Operating system model string.
- `os_type` (String) Operating system type (for example, `Linux`).
- `os_version` (String) Operating system version (trailing ` LTS` suffix is trimmed automatically).
