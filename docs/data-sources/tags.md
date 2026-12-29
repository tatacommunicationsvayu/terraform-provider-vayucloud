---
page_title: "vayucloud_tags Data Source - terraform-provider-vayucloud"
subcategory: ""
description: |-
  Lists portal tags defined on the authenticated VayuCloud PaaS engagement.
---

# vayucloud_tags

## Overview

Lists the portal **tags** defined on the authenticated VayuCloud PaaS engagement.

Tags are used across VayuCloud PaaS resources (`vayucloud_postgres`, `vayucloud_mysql`, `vayucloud_documentdb`, `vayucloud_redis`, `vayucloud_kafka`, `vayucloud_rabbitmq`, `vayucloud_opensearch`, `vayucloud_gitlab`, `vayucloud_jenkins`, `vayucloud_container_registry`, `vayucloud_vayu_container_registry`, `vayucloud_kubernetes_cluster`) for categorization, governance, search, and cost tracking.

## Example Usage

```hcl
data "vayucloud_tags" "all" {}

output "engagement_tags" {
  value = [
    for t in data.vayucloud_tags.all.tags : {
      id          = t.id
      name        = t.name
      description = t.description
    }
  ]
}
```

## Schema / Argument Reference

This data source takes no arguments. The engagement is resolved automatically from the configured provider credentials.

### Read-Only

- `tags` (Attributes List) Tags defined on the engagement. See [Nested Schema for `tags`](#nestedatt--tags).

<a id="nestedatt--tags"></a>
### Nested Schema for `tags`

Read-Only:

- `description` (String) Description of the tag. Pass as `tags[].description` on PaaS resources.
- `id` (Number) Numeric portal tag ID. Pass as `tags[].id` on PaaS resources.
- `name` (String) Tag name. Pass as `tags[].name` on PaaS resources.
