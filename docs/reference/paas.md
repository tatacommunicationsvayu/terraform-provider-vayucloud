---
page_title: "PaaS and Managed Services"
description: |-
  VayuCloud PaaS managed databases, messaging, DevOps services, Vayu Kubernetes Service (VKS), container registries, and engagement-scoped catalog data sources.
---

# PaaS and Managed Services

Platform-as-a-service resources run in the **authenticated PaaS engagement** scope (`business_unit_id`, `environment_id`, and often `endpoint_id` or `zone_id`). They are separate from the IaaS path (firewall → business unit → environment → network zone → VM).

Long-running create, update, and delete operations **poll PaaS audit logs** until completion (same pattern as many IaaS resources).

Example configurations: [`examples/PaaS/`](../../examples/PaaS/).

## Prerequisites

- Valid `VAYU_USERNAME` / `VAYU_PASSWORD` (or provider arguments) for an account with PaaS access.
- Numeric identifiers from the scope data sources below (use `var.*` in modules; see individual resource docs).

## Engagement scope and discovery

- [PaaS datacenter per engagement](../data-sources/paas_datacenter_per_engagement.md) — portal endpoints (`endpoint_id`)
- [Business unit per engagement](../data-sources/business_unit_per_engagement.md)
- [Environments per engagement](../data-sources/paas_environment_per_engagement.md)
- [PaaS zone by environment](../data-sources/paas_zone_by_environment.md) — `zone_id` for VKS and zone lookups
- [PaaS zone OS lookup](../data-sources/paas_zone_os_lookup.md) — worker OS images per zone
- [Tags](../data-sources/tags.md) — engagement tags for managed resources

## Vayu Kubernetes Service (VKS)

- [Kubernetes cluster resource](../resources/kubernetes_cluster.md)
- [Kubernetes cluster data source](../data-sources/kubernetes_cluster.md) — list clusters with optional filters
- [Kubernetes versions](../data-sources/kubernetes_versions.md) — eligible `k8s_version` per `endpoint_id`
- [Kubernetes flavors](../data-sources/kubernetes_flavors.md) — worker/master SKUs per `endpoint_id`
- [Kubernetes CNI](../data-sources/kubernetes_cni.md) — networking drivers per `endpoint_id` and `k8s_version`
- [Kubernetes add-ons](../data-sources/kubernetes_add_ons.md) — observability add-on catalog per `zone_id` and `k8s_version`

## Managed data services (resources and list data sources)

| Service | Resource | List data source |
|---------|----------|------------------|
| PostgreSQL | [postgres](../resources/postgres.md) | [postgres](../data-sources/postgres.md) |
| MySQL | [mysql](../resources/mysql.md) | [mysql](../data-sources/mysql.md) |
| DocumentDB | [documentdb](../resources/documentdb.md) | [documentdb](../data-sources/documentdb.md) |
| Kafka | [kafka](../resources/kafka.md) | [kafka](../data-sources/kafka.md) |
| Redis | [redis](../resources/redis.md) | [redis](../data-sources/redis.md) |
| RabbitMQ | [rabbitmq](../resources/rabbitmq.md) | [rabbitmq](../data-sources/rabbitmq.md) |
| OpenSearch | [opensearch](../resources/opensearch.md) | [opensearch](../data-sources/opensearch.md) |

## DevOps and registries

| Service | Resource | List data source |
|---------|----------|------------------|
| GitLab | [gitlab](../resources/gitlab.md) | [gitlab](../data-sources/gitlab.md) |
| Jenkins | [jenkins](../resources/jenkins.md) | [jenkins](../data-sources/jenkins.md) |
| Managed container registry (Harbor) | [container_registry](../resources/container_registry.md) | [container_registry](../data-sources/container_registry.md) |
| Vayu container registry (VCR) | [vayu_container_registry](../resources/vayu_container_registry.md) | [vayu_container_registry](../data-sources/vayu_container_registry.md) |

## Per-service catalogs (flavors, versions, plugins)

Use these before create or resize. There is no single aggregate PaaS flavor data source; each service exposes its own catalog.

| Data source | Documentation |
|-------------|---------------|
| `vayucloud_postgres_flavors` / `vayucloud_postgres_versions` | [postgres_flavors](../data-sources/postgres_flavors.md), [postgres_versions](../data-sources/postgres_versions.md) |
| `vayucloud_mysql_flavors` / `vayucloud_mysql_versions` | [mysql_flavors](../data-sources/mysql_flavors.md), [mysql_versions](../data-sources/mysql_versions.md) |
| `vayucloud_documentdb_flavors` / `vayucloud_documentdb_versions` | [documentdb_flavors](../data-sources/documentdb_flavors.md), [documentdb_versions](../data-sources/documentdb_versions.md) |
| `vayucloud_kafka_flavors` / `vayucloud_kafka_versions` | [kafka_flavors](../data-sources/kafka_flavors.md), [kafka_versions](../data-sources/kafka_versions.md) |
| `vayucloud_redis_flavors` / `vayucloud_redis_versions` | [redis_flavors](../data-sources/redis_flavors.md), [redis_versions](../data-sources/redis_versions.md) |
| `vayucloud_rabbitmq_flavors` / `vayucloud_rabbitmq_versions` | [rabbitmq_flavors](../data-sources/rabbitmq_flavors.md), [rabbitmq_versions](../data-sources/rabbitmq_versions.md) |
| `vayucloud_opensearch_flavors` / `vayucloud_opensearch_versions` | [opensearch_flavors](../data-sources/opensearch_flavors.md), [opensearch_versions](../data-sources/opensearch_versions.md) |
| `vayucloud_gitlab_flavors` / `vayucloud_gitlab_versions` | [gitlab_flavors](../data-sources/gitlab_flavors.md), [gitlab_versions](../data-sources/gitlab_versions.md) |
| `vayucloud_jenkins_flavors` / `vayucloud_jenkins_versions` | [jenkins_flavors](../data-sources/jenkins_flavors.md), [jenkins_versions](../data-sources/jenkins_versions.md) |
| `vayucloud_jenkins_plugins` | [jenkins_plugins](../data-sources/jenkins_plugins.md) |
| `vayucloud_vcr_flavors` / `vayucloud_harbor_versions` | [vcr_flavors](../data-sources/vcr_flavors.md), [harbor_versions](../data-sources/harbor_versions.md) |

## Suggested dependency order

1. Scope: datacenter → business unit → environment (and zone for VKS).
2. Catalog: flavors/versions (and for VKS: `kubernetes_versions`, `kubernetes_flavors`, `kubernetes_cni`, `kubernetes_add_ons`, `paas_zone_os_lookup`).
3. Resource: managed service or `kubernetes_cluster`.

List data sources accept optional `filters` (`endpoint_ids`, `business_unit_ids`, `environment_ids`); when filtering by `environment_ids`, `business_unit_ids` is required.

## See also

- [VayuCloud provider](../index.md) — authentication and quick start.
- [Resources and data sources overview](../resourcesAndDatasource.md) — IaaS dependency order and async tables.