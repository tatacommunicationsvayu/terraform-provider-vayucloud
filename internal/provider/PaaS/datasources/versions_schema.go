// Copyright (c) TATA Communications
// SPDX-License-Identifier: Apache-2.0

package datasources

import (
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
)

func paasVersionsListSchema(description, markdown string) schema.ListNestedAttribute {
	return schema.ListNestedAttribute{
		Description:         description,
		MarkdownDescription: markdown,
		Computed:            true,
		NestedObject: schema.NestedAttributeObject{
			Attributes: map[string]schema.Attribute{
				"name": schema.StringAttribute{
					Description:         "Supported version name.",
					MarkdownDescription: "Supported version name.",
					Computed:            true,
				},
			},
		},
	}
}
