---
page_title: "vayucloud_kubernetes_versions Data Source - terraform-provider-vayucloud"
subcategory: ""
description: |-
  Lists eligible Kubernetes versions for Vayu Kubernetes Service (VKS) worker nodes at a data center endpoint (up to the six newest versions).
---

# vayucloud_kubernetes_versions

## Overview

Lists the eligible **Kubernetes** versions available for **Vayu Kubernetes Service (VKS)** clusters (`vayucloud_kubernetes_cluster`) at a specified data center `endpoint_id` within the authenticated VayuCloud PaaS engagement.

Versions are derived from VKS-enabled engagement template images using VKS filtering rules and returned **newest first**, capped at the **six most recent versions**.

## Example Usage

```hcl
data "vayucloud_kubernetes_versions" "available" {
  endpoint_id = var.endpoint_id
}

output "supported_k8s_versions" {
  value = data.vayucloud_kubernetes_versions.available.k8s_versions
}
```

## Schema / Argument Reference

### Required

- `endpoint_id` (Number) Portal endpoint / data center identifier. Discover valid IDs with `vayucloud_paas_datacenter_per_engagement` (`datacenters[].id`).

### Read-Only

- `k8s_versions` (List of String) Eligible Kubernetes version strings available at the endpoint (for example, `v1.34.6`), sorted newest first, containing at most six entries. Pass one of these values to `vayucloud_kubernetes_cluster.k8s_version`.
