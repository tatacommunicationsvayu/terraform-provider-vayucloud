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

variable "endpoint_code" {
  type = string
}

variable "tags" {
  type = list(object({
    id          = number
    name        = string
    description = string
  }))
  default = []
}

variable "deployment_name" {
  type        = string
  description = "Name of the registry deployment."
  default     = "example-vcr-5"
}

variable "storage_class" {
  type        = string
  description = "Storage class. See data source vayucloud_vcr_flavors."
  default     = "IOPS 1"
}

variable "storage_capacity" {
  type        = number
  description = "Storage capacity. Must be greater than 0."
  default     = 10
}

# vayucloud_vayu_container_registry (shared Harbor VCR — POST /shared/vcr)
#
# Required: engagement_id, endpoint_code, deployment_name, storage_class, storage_capacity
# Optional: tags. internet_facing is update-only (second apply after create).
# Computed: id, audit_id, ingress_ip, public_ingress_ip, firewall_ci

resource "vayucloud_vayu_container_registry" "example" {
  endpoint_code = var.endpoint_code
  deployment_name  = var.deployment_name
  storage_class    = var.storage_class
  storage_capacity = var.storage_capacity

  tags = var.tags

  # Step 2 — after create succeeds, add internet_facing and apply again:
  internet_facing = {
    enable = "true"
    ingress_access_rules = {
      # source_addresses    = ["192.168.101.1/32"]
      schedule_start_date = "2026-11-15T00:00:00.000Z"
      schedule_end_date   = "2026-11-20T23:59:59.999Z"
      service_request_id = "REQTCL12345678"
    }
  }
}

output "vayu_container_registry" {
  value = vayucloud_vayu_container_registry.example
}
