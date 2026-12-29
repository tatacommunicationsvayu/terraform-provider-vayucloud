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

variable "endpoint_id" {
  type = number
}

# Required: engagement_id
# Optional: filters (business_unit_ids, endpoint_ids, environment_ids)
data "vayucloud_container_registry" "example" {

  # filters = {
  #   endpoint_ids      = [var.endpoint_id]
  # }
}

output "container_registry_data" {
  value = data.vayucloud_container_registry.example.container_registry_data
}
