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

variable "k8s_version" {
  type = string
}

# Required: endpoint_id, k8s_version
# Computed: cni_data { name, ... }

data "vayucloud_kubernetes_cni" "example" {
  endpoint_id = var.endpoint_id
  k8s_version      = var.k8s_version
}

output "cni_data" {
  value = data.vayucloud_kubernetes_cni.example.cni_data
}
