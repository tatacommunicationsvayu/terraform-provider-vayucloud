---
page_title: "vayucloud_kubernetes_flavors Data Source - terraform-provider-vayucloud"
subcategory: ""
description: |-
  Lists supported Vayu Kubernetes Service (VKS) worker and master node flavors (CPU, memory, disk, SKU code, and category) for a data center endpoint in the authenticated VayuCloud PaaS engagement.
---

# vayucloud_kubernetes_flavors

## Overview

Lists supported **Vayu Kubernetes Service (VKS)** container node flavors for a specified data center `endpoint_id` within the authenticated VayuCloud PaaS engagement. Optionally filter results by `node_type` (matching `flavor_category`, such as `worker` or `master`).

VKS node flavors span CPU-based categories (Compute Optimized, General Purpose, Memory Optimized) as well as GPU-based flavors (Virtualized GPU and Bare Metal GPU) where available in the data center. Pass `flavor_code` to `vayucloud_kubernetes_cluster.worker_node_configuration[].flavor`.

## Example Usage

### List All Worker Node Flavors in a Data Center

```hcl
data "vayucloud_kubernetes_flavors" "worker_flavors" {
  endpoint_id = var.endpoint_id
  node_type   = "worker"
}

output "vks_worker_flavors" {
  value = [
    for f in data.vayucloud_kubernetes_flavors.worker_flavors.flavors : {
      code     = f.flavor_code
      name     = f.flavor_name
      category = f.flavor_category
      cpu      = f.cpu
      memory   = f.memory
      storage  = f.storage
    }
  ]
}
```

## Schema / Argument Reference

### Required

- `endpoint_id` (Number) Portal endpoint / data center identifier. Discover valid IDs with `vayucloud_paas_datacenter_per_engagement` (`datacenters[].id`).

### Optional

- `node_type` (String) Optional exact-match filter against `flavor_category` (for example, `worker` or `master`). When omitted, flavors across all categories are returned.

### Read-Only

- `flavors` (Attributes List) VKS node flavors available at the specified endpoint. See [Nested Schema for `flavors`](#nestedatt--flavors).

<a id="nestedatt--flavors"></a>
### Nested Schema for `flavors`

Read-Only:

- `cpu` (Number) Number of vCPUs allocated to nodes using this flavor.
- `flavor_category` (String) Node flavor category (for example, `worker` or `master`).
- `flavor_code` (String) Flavor SKU code (for example, `VKS.WN.D2.OLU`). Pass this value to `vayucloud_kubernetes_cluster.worker_node_configuration[].flavor`.
- `flavor_name` (String) Human-readable display name for the flavor.
- `memory` (String) Allocated memory formatted in GB (for example, `8GB`).
- `storage` (String) Default root disk size formatted in GB (for example, `100GB`).
