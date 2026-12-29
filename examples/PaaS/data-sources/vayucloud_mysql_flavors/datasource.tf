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
# Optional: endpoint_id (sent as endpointId to getFlavorsForMsService)
# Computed: flavors { name }

data "vayucloud_mysql_flavors" "example" {
  endpoint_id = var.endpoint_id
}

output "flavors" {
  value = data.vayucloud_mysql_flavors.example.flavors
}