// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package kubernetes_cluster

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/client"
	"github.com/tatacommunications/terraform-provider-vayucloud/internal/provider/PaaS/common"
)

var (
	_ resource.Resource                   = &ResourceKubernetesCluster{}
	_ resource.ResourceWithConfigure      = &ResourceKubernetesCluster{}
	_ resource.ResourceWithImportState    = &ResourceKubernetesCluster{}
	_ resource.ResourceWithModifyPlan     = &ResourceKubernetesCluster{}
	_ resource.ResourceWithValidateConfig = &ResourceKubernetesCluster{}
)

// NewResourceKubernetesCluster constructs a Terraform plugin framework resource for VKS clusters.
func NewResourceKubernetesCluster() resource.Resource {
	return &ResourceKubernetesCluster{}
}

// ResourceKubernetesCluster implements the Terraform resource for Vayu Kubernetes Service (VKS).
type ResourceKubernetesCluster struct {
	client *client.Client
}

func (r *ResourceKubernetesCluster) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_kubernetes_cluster"
}

func (r *ResourceKubernetesCluster) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	common.ConfigureResourceClient(req, resp, &r.client)
}

func (r *ResourceKubernetesCluster) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data ResourceKubernetesClusterModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(r.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, r.client, &resp.Diagnostics)
	if !ok {
		return
	}

	tflog.Debug(ctx, "Creating Kubernetes cluster resource", map[string]any{
		"cluster_name": data.ClusterName.ValueString(),
		"zone_id":      data.ZoneID.ValueInt64(),
	})
	createReq, err := buildCreateClusterRequest(ctx, r.client, engagementID, &data)
	if err != nil {
		resp.Diagnostics.AddError("Error Building Create Request", err.Error())
		return
	}

	result, err := doVKSRequest(ctx, r.client, http.MethodPost, "clusters", createReq)
	if err != nil {
		tflog.Error(ctx, "Kubernetes cluster create request failed", map[string]any{
			"cluster_name": data.ClusterName.ValueString(),
			"error":        err.Error(),
		})
		resp.Diagnostics.AddError("Error Creating Cluster", err.Error())
		return
	}
	if result.StatusCode != http.StatusAccepted {
		resp.Diagnostics.AddError("Unexpected Create Response", fmt.Sprintf("expected HTTP 202, got %d: %s", result.StatusCode, string(result.Body)))
		return
	}

	_, err = parseClusterProvisioningResponse(result.Body)
	if err != nil {
		resp.Diagnostics.AddError("Error Parsing Create Response", err.Error())
		return
	}
	auditID, err := auditIDFromVKSResult(result)
	if err != nil {
		resp.Diagnostics.AddError("Error Parsing Create Response", err.Error())
		return
	}
	auditLog, err := r.client.PaasAudit(ctx, auditID, "create", "kubernetes_cluster", nil)
	if err != nil {
		resp.Diagnostics.AddError("Error Waiting for Audit Completion", err.Error())
		return
	}

	ciMasterID := strings.TrimSpace(auditLog.ResourceID.String())
	if ciMasterID == "" {
		ciMasterID, err = auditLog.ProvisioningResourceID()
		if err != nil {
			resp.Diagnostics.AddError("Error Reading Cluster After Create", "audit completed but resourceId (ciMasterId) was not returned")
			return
		}
	}
	detail, err := r.getClusterByResourceInfo(ctx, ciMasterID)
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Cluster After Create", err.Error())
		return
	}

	if err := r.applyClusterDetailToState(ctx, &data, detail, true); err != nil {
		resp.Diagnostics.AddError("Error Mapping Cluster State", err.Error())
		return
	}
	data.ID = types.StringValue(ciMasterID)
	data.AuditID = types.StringValue(auditLog.AuditID)

	tflog.Info(ctx, "Cluster resource created", map[string]any{
		"audit_id":     auditLog.AuditID,
		"namespace":    detail.Namespace,
		"cluster_name": detail.ClusterName,
	})
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ResourceKubernetesCluster) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data ResourceKubernetesClusterModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(r.client, &resp.Diagnostics) {
		return
	}
	if _, ok := common.RequirePaasEngagementID(ctx, r.client, &resp.Diagnostics); !ok {
		return
	}

	if data.ID.IsNull() || data.ID.IsUnknown() || data.ID.ValueString() == "" {
		resp.Diagnostics.AddError(
			"Error Reading Cluster",
			common.ErrResourceIDRequired.Error()+". Import using "+common.CIMasterImportIDFormat+" only (for example terraform import ... 434471).",
		)
		return
	}
	priorID, priorAuditID := data.ID, data.AuditID
	detail, err := r.getClusterByResourceInfo(ctx, data.ID.ValueString())
	if err != nil {
		if isVKSNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error Reading Cluster", err.Error())
		return
	}

	if err := r.applyClusterDetailToState(ctx, &data, detail, false); err != nil {
		resp.Diagnostics.AddError("Error Mapping Cluster State", err.Error())
		return
	}
	data.ID = priorID
	data.AuditID = priorAuditID
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ResourceKubernetesCluster) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state ResourceKubernetesClusterModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(r.client, &resp.Diagnostics) {
		return
	}
	engagementID, ok := common.RequirePaasEngagementID(ctx, r.client, &resp.Diagnostics)
	if !ok {
		return
	}

	updateReq, err := buildUpdateClusterRequest(ctx, r.client, engagementID, &plan, &state)
	if err != nil {
		resp.Diagnostics.AddError("Error Building Update Request", err.Error())
		return
	}
	if updateReq == nil {
		normalizePVCListState(&plan)
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
		return
	}

	path := fmt.Sprintf("clusters/%s/%s", plan.Namespace.ValueString(), plan.ClusterName.ValueString())
	tflog.Debug(ctx, "Updating Kubernetes cluster resource", map[string]any{
		"namespace":    plan.Namespace.ValueString(),
		"cluster_name": plan.ClusterName.ValueString(),
		"ci_master_id": state.ID.ValueString(),
	})
	result, err := doVKSRequest(ctx, r.client, http.MethodPatch, path, updateReq)
	if err != nil {
		tflog.Error(ctx, "Kubernetes cluster update request failed", map[string]any{
			"namespace":    plan.Namespace.ValueString(),
			"cluster_name": plan.ClusterName.ValueString(),
			"error":        err.Error(),
		})
		resp.Diagnostics.AddError("Error Updating Cluster", err.Error())
		return
	}
	if result.StatusCode != http.StatusAccepted {
		resp.Diagnostics.AddError("Unexpected Update Response", fmt.Sprintf("expected HTTP 202, got %d: %s", result.StatusCode, string(result.Body)))
		return
	}

	auditID, err := auditIDFromVKSResult(result)
	if err != nil {
		resp.Diagnostics.AddError("Error Parsing Update Response", err.Error())
		return
	}
	auditLog, err := r.client.PaasAudit(ctx, auditID, "update", "kubernetes_cluster", nil)
	if err != nil {
		resp.Diagnostics.AddError("Error Waiting for Audit Completion", err.Error())
		return
	}

	ciMasterID := strings.TrimSpace(state.ID.ValueString())
	if ciMasterID == "" {
		resp.Diagnostics.AddError("Error Reading Cluster After Update", common.ErrResourceIDRequired.Error())
		return
	}
	detail, err := r.getClusterByResourceInfo(ctx, ciMasterID)
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Cluster After Update", err.Error())
		return
	}
	if err := r.applyClusterDetailToState(ctx, &plan, detail, false); err != nil {
		resp.Diagnostics.AddError("Error Mapping Cluster State", err.Error())
		return
	}
	plan.ID = state.ID
	if plan.AuditID.IsUnknown() || plan.AuditID.IsNull() {
		plan.AuditID = state.AuditID
	}

	tflog.Info(ctx, "Cluster resource updated", map[string]any{
		"audit_id":     auditLog.AuditID,
		"namespace":    plan.Namespace.ValueString(),
		"cluster_name": plan.ClusterName.ValueString(),
	})

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *ResourceKubernetesCluster) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data ResourceKubernetesClusterModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || !common.RequireClient(r.client, &resp.Diagnostics) {
		return
	}
	if _, ok := common.RequirePaasEngagementID(ctx, r.client, &resp.Diagnostics); !ok {
		return
	}

	path := fmt.Sprintf("clusters/%s/%s", data.Namespace.ValueString(), data.ClusterName.ValueString())
	tflog.Debug(ctx, "Deleting Kubernetes cluster resource", map[string]any{
		"namespace":    data.Namespace.ValueString(),
		"cluster_name": data.ClusterName.ValueString(),
		"ci_master_id": data.ID.ValueString(),
	})

	result, err := doVKSRequest(ctx, r.client, http.MethodDelete, path, nil)
	if err != nil {
		if isVKSNotFound(err) {
			tflog.Debug(ctx, "Kubernetes cluster already absent on delete", map[string]any{
				"namespace":    data.Namespace.ValueString(),
				"cluster_name": data.ClusterName.ValueString(),
			})
			return
		}
		tflog.Error(ctx, "Kubernetes cluster delete request failed", map[string]any{
			"namespace":    data.Namespace.ValueString(),
			"cluster_name": data.ClusterName.ValueString(),
			"error":        err.Error(),
		})
		resp.Diagnostics.AddError("Error Deleting Cluster", err.Error())
		return
	}
	if result.StatusCode != http.StatusNoContent && result.StatusCode != http.StatusAccepted {
		resp.Diagnostics.AddError("Unexpected Delete Response", fmt.Sprintf("expected HTTP 204, got %d: %s", result.StatusCode, string(result.Body)))
		return
	}
	auditID, err := auditIDFromVKSHeader(result)
	if err != nil {
		resp.Diagnostics.AddError("Error Parsing Delete Response", err.Error())
		return
	}
	auditLog, err := r.client.PaasAudit(ctx, auditID, "delete", "kubernetes_cluster", nil)
	if err != nil {
		resp.Diagnostics.AddError("Error Waiting for Audit Completion", err.Error())
		return
	}
	tflog.Info(ctx, "Cluster resource deleted", map[string]any{
		"audit_id":     auditLog.AuditID,
		"namespace":    data.Namespace.ValueString(),
		"cluster_name": data.ClusterName.ValueString(),
	})
}

func (r *ResourceKubernetesCluster) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	common.ImportEngagementScopedInstance(ctx, req, resp)
}

// ModifyPlan validates PaaS engagement scope during terraform plan.
func (r *ResourceKubernetesCluster) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if r.client == nil || req.Plan.Raw.IsNull() {
		return
	}

	var plan ResourceKubernetesClusterModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(workerNodeConfigurationValidateDiagnostics(plan.WorkerNodeConfiguration)...)
	resp.Diagnostics.Append(pvcValidateDiagnostics(plan.PVCs)...)

	if req.State.Raw.IsNull() {
		if err := validateDisableBackupOnCreate(plan.DisableBackup); err != nil {
			resp.Diagnostics.AddError("Invalid disable_backup", err.Error())
		}
		if !plan.BackupManagement.IsNull() && !plan.BackupManagement.IsUnknown() {
			if _, err := backupDetailsFromStateObject(ctx, plan.BackupManagement); err != nil {
				resp.Diagnostics.AddError("Invalid backup_management", err.Error())
			}
		}
		if !resp.Diagnostics.HasError() {
			plan.PVCs = applyPVCPlanComputedUnknowns(normalizePVCList(plan.PVCs), nil)
			normalizePVCListState(&plan)
			resp.Diagnostics.Append(resp.Plan.Set(ctx, &plan)...)
		}
		return
	}

	var state ResourceKubernetesClusterModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if _, _, err := backupPayloadOnUpdate(&plan, &state); err != nil {
		resp.Diagnostics.AddError("Invalid backup change", err.Error())
	}

	if err := validateBackupS3TargetImmutable(ctx, plan.BackupManagement, state.BackupManagement); err != nil {
		resp.Diagnostics.AddError("Invalid backup_management", err.Error())
	}

	if err := validateBackupReEnablePlan(&plan, &state); err != nil {
		resp.Diagnostics.AddError("Invalid disable_backup", err.Error())
	}

	if err := validateManagedServicesUpdate(plan.ManagedServices, state.ManagedServices); err != nil {
		resp.Diagnostics.AddError("Invalid managed_services", err.Error())
	}

	if !plan.BackupManagement.IsNull() && !plan.BackupManagement.IsUnknown() {
		if _, err := backupDetailsFromStateObject(ctx, plan.BackupManagement); err != nil {
			resp.Diagnostics.AddError("Invalid backup_management", err.Error())
		}
	}

	if plan.BusinessUnitID.IsUnknown() || plan.EnvironmentID.IsUnknown() {
		return
	}

	if !resp.Diagnostics.HasError() {
		plan.PVCs = applyPVCPlanComputedUnknowns(normalizePVCList(plan.PVCs), normalizePVCList(state.PVCs))
		normalizePVCListState(&plan)
		resp.Diagnostics.Append(resp.Plan.Set(ctx, &plan)...)
	}
}

// applyPVCPlanComputedUnknowns marks platform-assigned name/status as unknown when prior state has no PVC identity.
func applyPVCPlanComputedUnknowns(planPVCs, statePVCs []ResourceKubernetesClusterPVCModel) []ResourceKubernetesClusterPVCModel {
	planPVCs = normalizePVCList(planPVCs)
	statePVCs = normalizePVCList(statePVCs)
	if len(planPVCs) == 0 {
		return planPVCs
	}
	out := make([]ResourceKubernetesClusterPVCModel, len(planPVCs))
	copy(out, planPVCs)
	for i := range out {
		st := ResourceKubernetesClusterPVCModel{}
		if i < len(statePVCs) {
			st = statePVCs[i]
		}
		if !pvcPlanNeedsComputedUnknown(out[i], st) {
			continue
		}
		out[i].Name = types.StringUnknown()
		out[i].Status = types.StringUnknown()
	}
	return out
}

func pvcPlanNeedsComputedUnknown(plan, state ResourceKubernetesClusterPVCModel) bool {
	if plan.Name.IsUnknown() && plan.Status.IsUnknown() {
		return false
	}
	if !state.Name.IsNull() && !state.Name.IsUnknown() && state.Name.ValueString() != "" {
		return false
	}
	return plan.Name.IsNull() || plan.Status.IsNull()
}
