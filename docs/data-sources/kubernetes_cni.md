---
page_title: "vayucloud_kubernetes_cni Data Source - terraform-provider-vayucloud"
subcategory: ""
description: |-
  Lists supported Container Network Interface (CNI) plugins for Vayu Kubernetes Service (VKS) clusters at a given data center endpoint and Kubernetes version.
---

# vayucloud_kubernetes_cni

## Overview

Lists the supported **Container Network Interface (CNI)** networking plugins available for **Vayu Kubernetes Service (VKS)** application clusters (`vayucloud_kubernetes_cluster`) at a specified `endpoint_id` and `k8s_version`.

Per the Vayu Kubernetes Service documentation, VKS supports industry-standard CNI providers such as **Calico** (network policies and scalable routing), **Flannel** (lightweight overlay networking), and **Cilium** (eBPF-based networking, observability, and security).

## Example Usage

```hcl
data "vayucloud_kubernetes_cni" "available" {
  endpoint_id = var.endpoint_id
  k8s_version = var.k8s_version
}

output "supported_cnis" {
  value = [for c in data.vayucloud_kubernetes_cni.available.cni_data : c.cni_name]
}
```

## Schema / Argument Reference

### Required

- `endpoint_id` (Number) Portal endpoint / data center identifier. Discover valid IDs with `vayucloud_paas_datacenter_per_engagement` (`datacenters[].id`).
- `k8s_version` (String) Kubernetes version string (for example, `v1.34.6`). Discover eligible versions with `vayucloud_kubernetes_versions`.

### Read-Only

- `cni_data` (Attributes List) Supported CNI plugins for the endpoint and Kubernetes version. See [Nested Schema for `cni_data`](#nestedatt--cni_data).

<a id="nestedatt--cni_data"></a>
### Nested Schema for `cni_data`

Read-Only:

- `cni_name` (String) CNI plugin name (for example, `calico`, `flannel`, `cilium`). Pass this value to `vayucloud_kubernetes_cluster.networking_driver[].name`.
