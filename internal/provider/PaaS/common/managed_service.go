// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package common

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/client"
)

// ErrManagedServiceNotFound is returned by FindManagedService when the list API has no matching instance.
var ErrManagedServiceNotFound = errors.New("managed service not found")

// ManagedServiceRef identifies one managed-service instance within an engagement scope.
type ManagedServiceRef struct {
	ServiceType    string
	DeploymentName string
	EngagementID   int64
	BusinessUnitID int64
	EnvironmentID  int64
}

// Namespace returns the tenant namespace "{engagement}-{businessUnit}-{environment}".
func (r ManagedServiceRef) Namespace() string {
	return BuildNamespace(r.EngagementID, r.BusinessUnitID, r.EnvironmentID)
}

// NewManagedServiceRef builds a ManagedServiceRef from Terraform scope attributes.
func NewManagedServiceRef(serviceType string, engagementID int64, businessUnitID, environmentID types.Int64, instanceName types.String) ManagedServiceRef {
	return ManagedServiceRef{
		ServiceType:    serviceType,
		DeploymentName: instanceName.ValueString(),
		EngagementID:   engagementID,
		BusinessUnitID: businessUnitID.ValueInt64(),
		EnvironmentID:  environmentID.ValueInt64(),
	}
}

// ListManagedServices posts body to listManagedServices/{serviceType} and decodes {"data":[...]}.
func ListManagedServices[T any](ctx context.Context, c *client.Client, serviceType string, body map[string]any) ([]T, error) {
	raw, err := c.DoRequest(ctx, http.MethodPost, PathListManagedServicesPrefix+serviceType, body)
	if err != nil {
		return nil, err
	}
	items, err := decodeManagedServiceDataArray[T](raw)
	if err != nil {
		return nil, fmt.Errorf("parse %s list response: %w", serviceType, err)
	}
	return items, nil
}

// FindManagedService returns the instance matching ref. It wraps ErrManagedServiceNotFound when no instance exists.
func FindManagedService[T any](ctx context.Context, c *client.Client, ref ManagedServiceRef) (T, error) {
	var zero T
	items, err := ListManagedServices[T](ctx, c, ref.ServiceType, map[string]any{
		"deploymentName": ref.DeploymentName,
		"namespace":      ref.Namespace(),
		"serviceType":    ref.ServiceType,
	})
	if err != nil {
		return zero, err
	}
	if len(items) == 0 {
		return zero, fmt.Errorf("%w: %s %q in namespace %s", ErrManagedServiceNotFound, ref.ServiceType, ref.DeploymentName, ref.Namespace())
	}
	return items[0], nil
}

// ManagedServicePath returns the VKS v2 path for a managed service type (POST/PATCH/DELETE).
func ManagedServicePath(serviceType string) string {
	return PathManagedServiceCreation + serviceType
}

// managedServicePathWithAudit appends the optional auditId query parameter per the OpenAPI contract.
func managedServicePathWithAudit(serviceType, auditID string) string {
	path := ManagedServicePath(serviceType)
	if auditID == "" {
		return path
	}
	return path + "?auditId=" + url.QueryEscape(auditID)
}

func submitManagedService(ctx context.Context, c *client.Client, method, serviceType string, body map[string]any, auditID string) (string, error) {
	path := managedServicePathWithAudit(serviceType, auditID)
	tflog.Debug(ctx, "Submitting managed service request", map[string]any{
		"method":       method,
		"service_type": serviceType,
	})
	result, err := c.DoRequestWithResponseHeaders(ctx, method, path, body)
	if err != nil {
		tflog.Error(ctx, "Managed service request failed", map[string]any{
			"method":       method,
			"service_type": serviceType,
			"error":        err.Error(),
		})
		return "", err
	}
	parsedAuditID, err := client.ParseManagedServiceAuditID(result.Body, result.Header)
	if err != nil {
		tflog.Error(ctx, "Failed to parse managed service audit ID", map[string]any{
			"method":       method,
			"service_type": serviceType,
			"error":        err.Error(),
		})
		return "", err
	}
	tflog.Debug(ctx, "Managed service request accepted", map[string]any{
		"method":       method,
		"service_type": serviceType,
		"audit_id":     parsedAuditID,
	})
	return parsedAuditID, nil
}

// CreateManagedService submits a managed-service create request (POST /services/{serviceType}).
func CreateManagedService(ctx context.Context, c *client.Client, serviceType string, body map[string]any, auditID string) (string, error) {
	return submitManagedService(ctx, c, http.MethodPost, serviceType, body, auditID)
}

// PatchManagedService submits a managed-service update request (PATCH /services/{serviceType}).
func PatchManagedService(ctx context.Context, c *client.Client, serviceType string, body map[string]any, auditID string) (string, error) {
	return submitManagedService(ctx, c, http.MethodPatch, serviceType, body, auditID)
}

// DeleteManagedService submits a managed-service delete request (DELETE /services/{serviceType}).
func DeleteManagedService(ctx context.Context, c *client.Client, serviceType string, body map[string]any, auditID string) (string, error) {
	return submitManagedService(ctx, c, http.MethodDelete, serviceType, body, auditID)
}

// ProvisionManagedService submits a create request and blocks until the audit workflow completes.
func ProvisionManagedService(ctx context.Context, c *client.Client, serviceType, auditModule string, body map[string]any) (*client.AuditLogResponse, error) {
	auditID, err := CreateManagedService(ctx, c, serviceType, body, "")
	if err != nil {
		return nil, err
	}
	auditLog, err := c.PaasAudit(ctx, auditID, "create", auditModule, nil)
	if err != nil {
		tflog.Error(ctx, "Managed service create audit failed", map[string]any{
			"service_type": serviceType,
			"module":       auditModule,
			"audit_id":     auditID,
			"error":        err.Error(),
		})
		return nil, fmt.Errorf("waiting for audit %s to complete: %w", auditID, err)
	}
	return auditLog, nil
}

// PatchManagedServiceAndWait submits PATCH /services/{serviceType} and polls until the audit completes.
func PatchManagedServiceAndWait(ctx context.Context, c *client.Client, serviceType, auditModule string, body map[string]any) error {
	auditID, err := PatchManagedService(ctx, c, serviceType, body, "")
	if err != nil {
		return err
	}
	if _, err := c.PaasAudit(ctx, auditID, "update", auditModule, body); err != nil {
		tflog.Error(ctx, "Managed service update audit failed", map[string]any{
			"service_type": serviceType,
			"module":       auditModule,
			"audit_id":     auditID,
			"error":        err.Error(),
		})
		return fmt.Errorf("waiting for audit %s to complete: %w", auditID, err)
	}
	return nil
}

// DeleteManagedServiceAndWait submits DELETE /services/{serviceType} and polls until the audit completes.
func DeleteManagedServiceAndWait(ctx context.Context, c *client.Client, serviceType, auditModule string, body map[string]any) error {
	auditID, err := DeleteManagedService(ctx, c, serviceType, body, "")
	if err != nil {
		return err
	}
	if _, err := c.PaasAudit(ctx, auditID, "delete", auditModule, body); err != nil {
		tflog.Error(ctx, "Managed service delete audit failed", map[string]any{
			"service_type": serviceType,
			"module":       auditModule,
			"audit_id":     auditID,
			"error":        err.Error(),
		})
		return fmt.Errorf("waiting for audit %s to complete: %w", auditID, err)
	}
	return nil
}

// CommvaultBackupAction builds backupAction for IKSKafka, IKSJenkins, IKSGitlab, IKSRedis, IKSContainerRegistry.
func CommvaultBackupAction(enable, instanceNamespace string, clusterID int64) map[string]any {
	return map[string]any{
		"enable":            enable,
		"instanceNamespace": instanceNamespace,
		"clusterId":         clusterID,
	}
}

// CommvaultDeleteBody builds the DELETE body for Commvault-backed services (Kafka, Jenkins, GitLab, Redis).
func CommvaultDeleteBody(ref ManagedServiceRef, instanceNamespace, backup string, clusterID int64) map[string]any {
	return map[string]any{
		"deploymentName":    ref.DeploymentName,
		"namespace":         ref.Namespace(),
		"instanceNamespace": instanceNamespace,
		"clusterId":         clusterID,
		"backup":            backup,
	}
}

// S3ResizeBackup builds resizeBackup for IKSPostgres, IKSMySql, IKSDocumentDB.
func S3ResizeBackup(enable string, bucketName, accessKeyID, accessSecretKey, endpointURL, retentionDays string) map[string]any {
	out := map[string]any{
		"enable": enable,
	}
	if enable != "true" {
		return out
	}
	out["bucketName"] = bucketName
	out["accessKeyId"] = accessKeyID
	out["accessSecretKey"] = accessSecretKey
	out["url"] = endpointURL
	if retentionDays != "" {
		out["retentionDays"] = retentionDays
	}
	return out
}

// ManagedServiceMinimalDeleteBody is the minimal DELETE body accepted by VKS v2 (deploymentName + namespace).
func ManagedServiceMinimalDeleteBody(ref ManagedServiceRef) map[string]any {
	return map[string]any{
		"deploymentName": ref.DeploymentName,
		"namespace":      ref.Namespace(),
	}
}

// PatchBase returns deployment identity fields required on every PATCH body.
func PatchBase(deploymentName, namespace string, departmentID int64) map[string]any {
	return map[string]any{
		"deploymentName": deploymentName,
		"namespace":      namespace,
		"departmentId":   departmentID,
	}
}

// CreateBase returns the engagement scope fields shared by every managed-service create body.
func CreateBase(ref ManagedServiceRef) map[string]any {
	return map[string]any{
		"deploymentName":   ref.DeploymentName,
		"namespace":        ref.Namespace(),
		"paasEngagementId": ref.EngagementID,
		"departmentId":     ref.BusinessUnitID,
		"environmentId":    ref.EnvironmentID,
	}
}

// BackupFlagOrDefault returns v when it is known and set, otherwise the string "false".
func BackupFlagOrDefault(v types.String) types.String {
	if v.IsNull() || v.IsUnknown() {
		return types.StringValue("false")
	}
	return v
}

func S3BackupStatusFromAPI(value string) types.String {
	if NormalizeBooleanStringFlag(value) == "true" {
		return types.StringValue("Enabled")
	}
	return types.StringValue("Disabled")
}

// NormalizeBooleanStringFlag maps API backup flags such as "False" / "True" to "false" / "true".
func NormalizeBooleanStringFlag(value string) string {
	normalized := strings.ToLower(strings.TrimSpace(value))
	switch normalized {
	case "true", "1", "yes":
		return "true"
	case "false", "0", "no", "":
		return "false"
	default:
		return normalized
	}
}

// S3ObjectBackupEnabled reports whether the API object-store flag (postgresBackup, mysqlBackup, documentdbBackup) is on.
func S3ObjectBackupEnabled(apiFlag string) bool {
	return NormalizeBooleanStringFlag(apiFlag) == "true"
}

// DisableS3BackupFromAPI computes disable_s3_backup from the object-store API flag (inverted).
func DisableS3BackupFromAPI(s3APIFlag string) types.Bool {
	return types.BoolValue(!S3ObjectBackupEnabled(s3APIFlag))
}

// S3BackupDisableTransition is true when disable_s3_backup goes from false to true between state and plan.
func S3BackupDisableTransition(plan, state types.Bool) bool {
	if !plan.Equal(types.BoolValue(true)) {
		return false
	}
	if state.IsNull() || state.IsUnknown() {
		return false
	}
	return !state.ValueBool()
}

// ApplyS3BackupResizePatch sets resizeBackup on PATCH when S3 backup should be disabled, enabled, or reconfigured.
func ApplyS3BackupResizePatch(
	payload map[string]any,
	planDisable, stateDisable types.Bool,
	blockChanged, blockConfigured bool,
	resizeFromBlock func() map[string]any,
) bool {
	if S3BackupDisableTransition(planDisable, stateDisable) {
		payload["resizeBackup"] = S3ResizeBackup("false", "", "", "", "", "")
		return true
	}
	if planDisable.Equal(types.BoolValue(true)) {
		return false
	}
	if blockChanged {
		payload["resizeBackup"] = resizeFromBlock()
		return true
	}
	if stateDisable.Equal(types.BoolValue(true)) && planDisable.Equal(types.BoolValue(false)) && blockConfigured {
		payload["resizeBackup"] = resizeFromBlock()
		return true
	}
	return false
}

// NormalizeFlavorSKU strips a trailing parenthetical suffix from catalog skucode strings.
// For example DB.DocumentDB.D4(4-16) and DB.DocumentDB.D4 compare equal after normalization.
func NormalizeFlavorSKU(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return s
	}
	open := strings.LastIndex(s, "(")
	if open > 0 && strings.HasSuffix(s, ")") {
		return strings.TrimSpace(s[:open])
	}
	return s
}

// FlavorSKUEquivalent reports whether two flavor strings refer to the same skucode (ignoring a trailing "(…)" suffix).
func FlavorSKUEquivalent(a, b string) bool {
	return NormalizeFlavorSKU(a) == NormalizeFlavorSKU(b)
}

// ManagedServiceFlavorChanged is true when plan and state flavors differ beyond an ignorable "(…)" suffix.
func ManagedServiceFlavorChanged(plan, state types.String) bool {
	if plan.Equal(state) {
		return false
	}
	if plan.IsNull() || plan.IsUnknown() || state.IsNull() || state.IsUnknown() {
		return !plan.Equal(state)
	}
	return !FlavorSKUEquivalent(plan.ValueString(), state.ValueString())
}

// InstanceFlavorFromAPI returns the Terraform flavor value after read.
// The API often returns a shortened skucode (for example MySQL.B4) while create used MySQL.B4(4-8).
func InstanceFlavorFromAPI(configured types.String, apiFlavor string) types.String {
	if apiFlavor == "" {
		return configured
	}
	if configured.IsNull() || configured.IsUnknown() {
		return types.StringValue(apiFlavor)
	}
	cfg := configured.ValueString()
	if FlavorSKUEquivalent(cfg, apiFlavor) {
		return configured
	}
	return types.StringValue(apiFlavor)
}

// ParseStorageQuotaGB parses Harbor storageQuota values such as "3Gi" into a whole number of GB.
func ParseStorageQuotaGB(value string) (int64, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, nil
	}
	lower := strings.ToLower(value)
	for _, suffix := range []string{"gi", "g"} {
		if strings.HasSuffix(lower, suffix) {
			value = strings.TrimSpace(value[:len(value)-len(suffix)])
			break
		}
	}
	return ParseAPIInt64("storageQuota", value)
}

// ParseAPIInt64 parses a numeric string returned by the PaaS API. An empty value maps to 0.
func ParseAPIInt64(field, value string) (int64, error) {
	if value == "" {
		return 0, nil
	}
	n, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("API returned non-numeric %s %q: %w", field, value, err)
	}
	return n, nil
}

// ChangedToKnown reports whether plan differs from state and holds a concrete (non-null, known) value.
func ChangedToKnown(plan, state attr.Value) bool {
	return !plan.IsNull() && !plan.IsUnknown() && !plan.Equal(state)
}

// AddTagsPatch sets payload["tags"] when the planned tags differ from state and reports whether it did.
func AddTagsPatch(ctx context.Context, c *client.Client, engagementID int64, payload map[string]any, plan, state []TagModel) (bool, error) {
	if TagsEqual(plan, state) {
		return false, nil
	}
	apiTags, err := TagsPayload(ctx, c, engagementID, plan)
	if err != nil {
		return false, err
	}
	payload["tags"] = apiTags
	return true, nil
}

// TagsPayload converts Terraform tag models into OpenAPI tagSpec objects for PATCH (including empty slice to clear tags).
func TagsPayload(ctx context.Context, c *client.Client, engagementID int64, tags []TagModel) ([]ApiClusterTag, error) {
	if len(tags) == 0 {
		return []ApiClusterTag{}, nil
	}
	return PrepareTagsForAPI(ctx, c, engagementID, tags)
}

// AppendTagsToMap adds OpenAPI tags to a create/update map when present.
func AppendTagsToMap(ctx context.Context, c *client.Client, engagementID int64, payload map[string]any, tags []TagModel) error {
	if len(tags) == 0 {
		return nil
	}
	apiTags, err := PrepareTagsForAPI(ctx, c, engagementID, tags)
	if err != nil {
		return err
	}
	payload["tags"] = apiTags
	return nil
}

// ErrEnvironmentFilterNeedsBusinessUnit is returned when environment filters are set without business units.
var ErrEnvironmentFilterNeedsBusinessUnit = errors.New("`filters.business_unit_ids` must be provided when `filters.environment_ids` is specified")

// ValidateManagedServiceFilters enforces that environment filters are always paired with business-unit filters.
func ValidateManagedServiceFilters(filters *client.ManagedServiceFilters) error {
	if filters == nil {
		return nil
	}
	hasEnvironment := len(client.FrameworkIntListToSlice(filters.EnvironmentIDs.Elements())) > 0
	hasBusinessUnit := len(client.FrameworkIntListToSlice(filters.BusinessUnitIDs.Elements())) > 0
	if hasEnvironment && !hasBusinessUnit {
		return ErrEnvironmentFilterNeedsBusinessUnit
	}
	return nil
}

// ManagedServiceListBody validates data-source filters and builds the engagement-wide listManagedServices body.
func ManagedServiceListBody(serviceType string, engagementID int64, filters *client.ManagedServiceFilters, endpoints []client.ResponseData) (map[string]any, error) {
	if err := ValidateManagedServiceFilters(filters); err != nil {
		return nil, err
	}
	body := map[string]any{
		"serviceType":  serviceType,
		"engagementId": engagementID,
	}
	var endpointIDs []int64
	if filters != nil {
		endpointIDs = client.FrameworkIntListToSlice(filters.EndpointIDs.Elements())
		if ids := client.FrameworkIntListToSlice(filters.EnvironmentIDs.Elements()); len(ids) > 0 {
			body["environments"] = ids
		}
		if ids := client.FrameworkIntListToSlice(filters.BusinessUnitIDs.Elements()); len(ids) > 0 {
			body["businessunits"] = ids
		}
	}
	body["endpoints"] = FilterEndpointIDs(endpoints, endpointIDs)
	return body, nil
}

// FilterEndpointIDs returns endpoint IDs, restricted to endpointIDs when that slice is non-empty.
func FilterEndpointIDs(endpoints []client.ResponseData, endpointIDs []int64) []int64 {
	allowed := make(map[int64]struct{}, len(endpointIDs))
	for _, id := range endpointIDs {
		allowed[id] = struct{}{}
	}
	out := make([]int64, 0, len(endpoints))
	for _, endpoint := range endpoints {
		if len(allowed) > 0 {
			if _, ok := allowed[endpoint.EndpointId]; !ok {
				continue
			}
		}
		out = append(out, endpoint.EndpointId)
	}
	return out
}

// ListEngagementManagedServices lists all instances of serviceType for an engagement, honouring data-source filters.
func ListEngagementManagedServices[T any](ctx context.Context, c *client.Client, serviceType string, engagementID int64, filters *client.ManagedServiceFilters) ([]T, error) {
	endpoints, err := c.GetEndpointsByEngagement(ctx, engagementID)
	if err != nil {
		return nil, err
	}
	body, err := ManagedServiceListBody(serviceType, engagementID, filters, endpoints)
	if err != nil {
		return nil, err
	}
	if v, marshalErr := json.Marshal(body); marshalErr == nil {
		tflog.Debug(ctx, "Listing engagement managed services", map[string]any{
			"service_type":  serviceType,
			"engagement_id": engagementID,
			"body":          string(v),
		})
	}
	return ListManagedServices[T](ctx, c, serviceType, body)
}
