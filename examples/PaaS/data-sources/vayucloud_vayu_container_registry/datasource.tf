# Copyright (c) TATA Communications
# SPDX-License-Identifier: Apache-2.0

terraform {
  required_providers {
    vayucloud = {
      source = "tatacommunicationsvayu/vayucloud"
    }
  }
}

provider "vayucloud" {
  username = var.vayucloud_username
  password = var.vayucloud_password
}

variable "vayucloud_username" {
  type = string
}

variable "vayucloud_password" {
  type      = string
  sensitive = true
}

variable "endpoint_ids" {
  type        = list(number)
  description = "Datacenter endpoint IDs to filter by. See data source vayucloud_paas_datacenter_per_engagement."
  default     = [4, 10, 11, 12, 13, 29, 30, 162, 197, 204]
}

# Shared Vayu Container Registry (Harbor) projects — not IKS managed vayucloud_container_registry.
#
# Required: engagement_id
# Optional: filters.endpoint_ids (portal datacenter IDs from vayucloud_paas_datacenter_per_engagement).
# Omit filters to query all endpoints for the engagement.

data "vayucloud_vayu_container_registry" "all_endpoints" {
}

data "vayucloud_vayu_container_registry" "filtered" {

  filters = {
    endpoint_ids = var.endpoint_ids
  }
}

output "vayu_container_registry_all" {
  value = data.vayucloud_vayu_container_registry.all_endpoints.vayu_container_registry_data
}

output "vayu_container_registry_filtered" {
  value = data.vayucloud_vayu_container_registry.filtered.vayu_container_registry_data
}
