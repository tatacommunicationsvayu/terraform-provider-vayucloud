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

variable "opensearch_version" {
  type        = string
  description = "OpenSearch version. See data source vayucloud_opensearch_versions."
  default     = "3.2.0"
}

variable "instance_flavor" {
  type        = string
  description = "OpenSearch flavor. See data source vayucloud_opensearch_flavors."
  default     = "VJS.A8"
}

variable "storage_capacity" {
  type        = number
  description = "Storage capacity."
  default     = 14
}

variable "replicas" {
  type        = number
  description = "Number of replicas."
  default     = 3
}

# vayucloud_opensearch (IKSOpenSearch)
#
# Required: engagement_id, business_unit_id, environment_id, instance_name,
#   opensearch_version, instance_flavor, storage_capacity, password
# Optional: replicas, tags
# Computed: id, audit_id, ingress_url, ports, replicas

resource "vayucloud_opensearch" "example" {
  business_unit_id = var.business_unit_id
  environment_id   = var.environment_id
  instance_name    = var.instance_name
  opensearch_version = var.opensearch_version
  instance_flavor    = var.instance_flavor
  storage_capacity   = var.storage_capacity
  password         = var.instance_password
  replicas           = var.replicas

  tags = var.tags
}

output "opensearch" {
  value     = vayucloud_opensearch.example
  sensitive = true
}
