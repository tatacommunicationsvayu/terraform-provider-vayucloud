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

# Required: engagement_id
# Computed: flavors { name }

data "vayucloud_documentdb_flavors" "example" {
}

output "flavors" {
  value = data.vayucloud_documentdb_flavors.example.flavors
}
