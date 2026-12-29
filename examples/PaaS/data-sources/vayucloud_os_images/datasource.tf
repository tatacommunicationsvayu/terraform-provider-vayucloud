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

variable "zone_id" {
  type = number
}

variable "k8s_version" {
  type = string
}

# Required: zone_id
# Optional: filters.k8s_version
# Computed: images

data "vayucloud_paas_zone_os_lookup" "example" {
  zone_id          = var.zone_id

   filters = {
     k8s_version      = var.k8s_version
   }
}

output "os_images" {
  value = data.vayucloud_paas_zone_os_lookup.example.images
}