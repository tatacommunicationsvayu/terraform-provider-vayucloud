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

variable "kafka_version" {
  type        = string
  description = "Kafka version. See data source vayucloud_kafka_versions."
  default     = "4.0.0"
}

variable "kafka_flavor" {
  type        = string
  description = "Kafka flavor. See data source vayucloud_kafka_flavors."
  default     = "DP.Kafka.B4(4-8)"
}

variable "replicas" {
  type        = number
  description = "Number of replicas. Must be 3 or 5 when kafka_type is HA."
  default     = 3
}

variable "storage_capacity" {
  type        = number
  description = "Storage capacity."
  default     = 10
}

# vayucloud_kafka (IKSKafka) — kafka_version changes force replacement.
#
# Required: engagement_id, business_unit_id, environment_id, instance_name, kafka_version,
#   configuration_and_storage_capacity (kafka_type, kafka_flavor, password)
# Optional: enable_kafka_backup, tags; replicas, storage_capacity in nested block
# Computed: id, audit_id, ingress_url, ports, enable_kafka_backup, replicas, storage_capacity

resource "vayucloud_kafka" "example" {
  business_unit_id = var.business_unit_id
  environment_id   = var.environment_id
  instance_name    = var.instance_name
  kafka_version    = var.kafka_version

  configuration_and_storage_capacity = {
    kafka_type       = "HA"
    kafka_flavor     = var.kafka_flavor
    password         = var.instance_password
    replicas         = var.replicas
    storage_capacity = var.storage_capacity
  }

  enable_kafka_backup = "true"

  tags = var.tags
}

output "kafka" {
  value     = vayucloud_kafka.example
  sensitive = true
}
