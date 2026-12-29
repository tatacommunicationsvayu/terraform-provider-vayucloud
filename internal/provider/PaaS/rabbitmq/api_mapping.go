// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package rabbitmq

import (
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func (e *ResourceRabbitMQAPIEntity) resolvedCIMasterID() string {
	if e.CiMasterID != "" {
		return e.CiMasterID
	}
	return e.CiMasterId
}

func apiStringMeaningful(value string) bool {
	value = strings.TrimSpace(value)
	return value != "" && !strings.EqualFold(value, "null")
}

func terraformStringFromAPI(value string) types.String {
	if !apiStringMeaningful(value) {
		return types.StringNull()
	}
	return types.StringValue(strings.TrimSpace(value))
}

func rabbitmqDeploymentTypeFromAPI(mode string, replicas int64) string {
	mode = strings.TrimSpace(mode)
	switch {
	case strings.EqualFold(mode, rabbitmqTypeHA):
		return rabbitmqTypeHA
	case strings.EqualFold(mode, rabbitmqTypeStandalone):
		return rabbitmqTypeStandalone
	case apiStringMeaningful(mode):
		return mode
	case replicas == 3 || replicas == 5:
		return rabbitmqTypeHA
	default:
		return rabbitmqTypeStandalone
	}
}
