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

# Required: zone_id, k8s_version
# Computed: add_ons { name, ... }

data "vayucloud_kubernetes_add_ons" "example" {
  zone_id          = var.zone_id
  k8s_version      = var.k8s_version
}

output "addons" {
  value = data.vayucloud_kubernetes_add_ons.example.add_ons
}
