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

# Required: engagement_id, endpoint_id
# Optional: node_type
data "vayucloud_kubernetes_flavors" "example" {
  endpoint_id = var.endpoint_id

  # optional
 # node_type = "generalPurpose"
}

output "kubernetes_flavors" {
  value = data.vayucloud_kubernetes_flavors.example.flavors
}
