package client

import "github.com/hashicorp/terraform-plugin-framework/types"

// ListResponse is the standard envelope for platform list API responses.
type ListResponse struct {
	Data   []ResponseData `json:"data"`
	Status string         `json:"status"`
}

// ObjectResponse is the standard envelope for platform single-object API responses.
type ObjectResponse struct {
	Data   ResponseData `json:"data"`
	Status string       `json:"status"`
}

// ResponseData is a polymorphic list entry returned by multiple VayuCloud config and PaaS APIs.
// Only the fields relevant to a given endpoint are populated.
type ResponseData struct {
	ID          int64  `json:"id"`
	TagID       int64  `json:"tagId"`
	Name        string `json:"name"`
	Description string `json:"description"`
	TagName     string `json:"tagName"`
	CimasterId  int64  `json:"ciMasterId"`

	EngagementID   int64  `json:"engagementId"`
	EngagementName string `json:"engagementName"`

	DepartmentId   int64                `json:"departmentId"`
	DepartmentName string               `json:"departmentName"`
	BusinessUnit   string               `json:"business_unit"`
	DepartmentList []BusinessUnitDetail `json:"departmentList"`

	EnvironmentId   int64               `json:"environmentId"`
	EnvironmentName string              `json:"environmentName"`
	Environment     string              `json:"environment"`
	Environments    []EnvironmentDetail `json:"environments"`

	EndpointId          int64  `json:"endpointId"`
	EndpointName        string `json:"endpointName"`
	EndpointDisplayName string `json:"endpointDisplayName"`
	Endpoint            string `json:"endpoint"`

	ZoneView struct {
		Hypervisor []string `json:"hypervisors"`
	} `json:"zoneView"`
	Image       []ImageOption `json:"image"`
	ClusterId   int64         `json:"clusterId"`
	ClusterName string        `json:"clusterName"`

	VKSFlavors       []VKSFlavor       `json:"flavor"`
	PaaSFlavors      []PaaSFlavor      `json:"flavors"`
	StorageOptions   []StorageOption   `json:"storageOptions"`
	FormControls     []FormControl     `json:"formControls"`
	ServiceTemplates []ServiceTemplate `json:"coffArrayList"`
	AllImages        []ImageReference  `json:"all-images"`
	AccessType       string            `json:"accessType"`
	FirewallID       string            `json:"firewallCi"`
	CiMaster         int64             `json:"cimaster"`
	FipIP            string            `json:"fipIp"`
	LogsURL          string            `json:"logsUrl"`
	DeployStatus     string            `json:"status"`
	// network-rules
	RuleName          string   `json:"rulename"`
	SrcAddr           []string `json:"source_addresses"`
	ScheduleEndDate   string   `json:"schedule_end_date"`
	ScheduleStartDate string   `json:"schedule_start_date"`
}

// ImageOption describes an OS image choice within a container template.
type ImageOption struct {
	Purpose   string `json:"purpose"`
	ImageName string `json:"name"`
	OsVersion string `json:"osVersion"`
	OsMake    string `json:"osMake"`
	OsModel   string `json:"osModel"`
	OsType    string `json:"osType"`
	Id        int64  `json:"id"`
}

// AssociatedTagID returns the platform tag identifier for tag list and association API rows.
func (item ResponseData) AssociatedTagID() int64 {
	if item.ID != 0 {
		return item.ID
	}
	return item.TagID
}

type PaaSFlavor struct {
	PricingModel []PricingModel `json:"pricingModel"`
	ItemName     string         `json:"itemName"`
	Name         string         `json:"name"`
	ID           int64          `json:"id"`
}

type StorageOption struct {
	Name         string         `json:"name"`
	IOPS         string         `json:"iops"`
	ID           int            `json:"id"`
	SKU          string         `json:"sku"`
	PricingModel []PricingModel `json:"pricingModel"`
}

type PricingModel struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

// VKSFlavor describes a compute SKU returned by PaaS flavor APIs.
type VKSFlavor struct {
	VCpu           int    `json:"vCpu"`
	VRam           int    `json:"vRam"`
	SkuCode        string `json:"skuCode"`
	FlavorName     string `json:"FlavorName"`
	FlavorCategory string `json:"flavorCategory"`
	VDisk          int    `json:"vDisk"`
}

// FormControl represents a dynamic form field from a PaaS cluster template API.
type FormControl struct {
	Name    string `json:"name"`
	Options []struct {
		ItemName string `json:"itemName"`
	} `json:"options,omitempty"`
}

// ServiceTemplate links a zone template to a platform service identifier.
type ServiceTemplate struct {
	ServiceID string `json:"serviceId"`
}

// BusinessUnitDetail is a business unit (department) with nested environments from engagement scope APIs.
type BusinessUnitDetail struct {
	DepartmentId   int64               `json:"departmentId"`
	DepartmentName string              `json:"departmentName"`
	EndpointName   string              `json:"endpointName"`
	Environments   []EnvironmentDetail `json:"environmentList"`
}

// ImageReference identifies an image available at an endpoint.
type ImageReference struct {
	ID           int64  `json:"id"`
	EndpointName string `json:"endpointName"`
}

// EnvironmentDetail is an environment within a business unit, optionally including zones.
type EnvironmentDetail struct {
	ItemName        string `json:"itemName"`
	EnvironmentName string `json:"environmentName"`
	EnvironmentId   int64  `json:"environmentId"`
	Name            string `json:"name"`
	Department      string `json:"department"`
	ID              int64  `json:"id"`
	ZoneList        []Zone `json:"zoneList"`
}

// Zone identifies a network or PaaS zone within an environment.
type Zone struct {
	ZoneName string `json:"zoneName"`
	ZoneID   int64  `json:"zoneId"`
}

// ManagedServiceFilters holds optional ID-list filters for PaaS managed-service data sources.
type ManagedServiceFilters struct {
	BusinessUnitIDs types.List `tfsdk:"business_unit_ids"`
	EndpointIDs     types.List `tfsdk:"endpoint_ids"`
	EnvironmentIDs  types.List `tfsdk:"environment_ids"`
}

type BusinessUnitFilters struct {
	BusinessUnitIDs types.List `tfsdk:"business_unit_ids"`
	EndpointListFilters
}

// EndpointListFilters holds optional endpoint ID filters for PaaS list APIs that only support endpoints.
type EndpointListFilters struct {
	EndpointIDs types.List `tfsdk:"endpoint_ids"`
}

// KubernetesClusterFilters extends ManagedServiceFilters with zone filters for VKS list data sources.
type KubernetesClusterFilters struct {
	ManagedServiceFilters
	ZoneIDs types.List `tfsdk:"zone_ids"`
}
