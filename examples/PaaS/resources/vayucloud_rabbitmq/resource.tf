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

variable "rabbitmq_version" {
  type        = string
  description = "RabbitMQ version. See data source vayucloud_rabbitmq_versions."
  default     = "3.13.1"
}

variable "instance_flavor" {
  type        = string
  description = "RabbitMQ flavor. See data source vayucloud_rabbitmq_flavors."
  default     = "VJS.A8(8-8)"
}

variable "instance_username" {
  type        = string
  description = "RabbitMQ admin username."
  default     = "admin"
}

variable "storage_capacity" {
  type        = number
  description = "Storage capacity."
  default     = 23
}

# vayucloud_rabbitmq (IKSRabbitMQ)
#
# Required: engagement_id, business_unit_id, environment_id, instance_name, deployment_type,
#   rabbitmq_version, instance_flavor, storage_capacity, username, password
# Optional: replicas (HA: 3 or 5), tags
# Computed: id, audit_id, ingress_url, url, ports, replicas

resource "vayucloud_rabbitmq" "example" {
  business_unit_id = var.business_unit_id
  environment_id   = var.environment_id
  instance_name    = var.instance_name
  deployment_type  = "Standalone"
  rabbitmq_version = var.rabbitmq_version
  instance_flavor  = var.instance_flavor
  storage_capacity = var.storage_capacity
  username         = var.instance_username
  password         = var.instance_password

  # deployment_type = "HA"
  # replicas        = 3

  tags = var.tags
}

output "rabbitmq" {
  value     = vayucloud_rabbitmq.example
  sensitive = true
}
