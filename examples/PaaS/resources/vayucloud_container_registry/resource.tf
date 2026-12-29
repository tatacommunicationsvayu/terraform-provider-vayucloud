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

variable "business_unit_id" {
  type = number
}

variable "environment_id" {
  type = number
}

variable "instance_name" {
  type = string
}

variable "instance_password" {
  type      = string
  sensitive = true
}

variable "tags" {
  type = list(object({
    id          = number
    name        = string
    description = string
  }))
  default = []
}

variable "registry_version" {
  type        = string
  description = "Harbor registry version. See data source vayucloud_harbor_versions."
  default     = "2.13.1"
}

variable "storage_capacity" {
  type        = number
  description = "Storage capacity."
  default     = 15
}

# vayucloud_container_registry (IKSContainerRegistry on cluster)
#
# Required: engagement_id, business_unit_id, environment_id, instance_name, registry_version, password
# Optional: storage_capacity, container_registry_backup, tags
# Computed: id, audit_id, container_registry_backup, storage_capacity

resource "vayucloud_container_registry" "example" {
  business_unit_id = var.business_unit_id
  environment_id   = var.environment_id
  instance_name    = var.instance_name
  registry_version  = var.registry_version
  password         = var.instance_password
  storage_capacity  = var.storage_capacity
  container_registry_backup = "true"

  tags = var.tags
}

output "container_registry" {
  value     = vayucloud_container_registry.example
  sensitive = true
}
