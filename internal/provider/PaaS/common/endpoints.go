// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package common

// Shared PaaS API endpoint paths.
//
// Purpose: Provide a single source of truth for PaaS API paths that are otherwise
// repeated verbatim across multiple resource and data source files.
// Description: Fixed paths are full endpoints used as-is; the *Prefix values are
// concatenated with a managed-service type (for example "IKSPostgres") to form a
// complete endpoint. Centralizing these avoids drift if the API base path changes.
// Assumptions: Values must match the upstream PaaS API exactly; they are reproduced
// byte-for-byte from the previous inline literals to preserve behavior.
const (
	// PathManagedServiceCreation is completed with a service type for VKS v2 POST/PATCH/DELETE
	// /services/{serviceType} requests.
	PathManagedServiceCreation = "services/"

	// PathResourceInfo is VKS v2 POST /resources/info (lookup by ciMasterId and serviceType).
	PathResourceInfo = "resources/info"

	// VKSResourceInfoServiceTypeCluster is the serviceType value for kubernetes clusters.
	VKSResourceInfoServiceTypeCluster = "Cluster"

	// PathListManagedServicesPrefix is completed with a service type to list
	// managed services of that type (e.g. PathListManagedServicesPrefix+"IKSPostgres").
	PathListManagedServicesPrefix = "catalogs/listManagedServices/"

	// PathListVayuContainerRegistryEpPrefix is completed with engagementId for POST listVayuContainerRegistryEp.
	PathListVayuContainerRegistryEpPrefix = "paas/listVayuContainerRegistryEp/"

	// VKS v2 shared services (engagement-scoped; not /services/{serviceType} managed services).
	PathSharedVCR = "shared/vcr"
)
