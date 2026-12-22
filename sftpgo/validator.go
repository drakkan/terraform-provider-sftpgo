// Copyright (C) 2023 Nicola Murino
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package sftpgo

import (
	"context"
	"fmt"
	"net"
	stdpath "path"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

type sftpEndPointValidator struct{}

// Description describes the validation in plain text formatting.
func (sftpEndPointValidator) Description(_ context.Context) string {
	return "string must be in the format host:port"
}

// MarkdownDescription describes the validation in Markdown formatting.
func (v sftpEndPointValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

// Validate performs the validation.
func (v sftpEndPointValidator) ValidateString(ctx context.Context, request validator.StringRequest, response *validator.StringResponse) {
	if request.ConfigValue.IsNull() || request.ConfigValue.IsUnknown() {
		return
	}

	value := request.ConfigValue.ValueString()

	_, _, err := net.SplitHostPort(value)
	if err != nil {
		response.Diagnostics.Append(invalidAttributeSFTPEndPointDiagnostic(
			request.Path,
			v.Description(ctx),
			fmt.Sprintf("%v", err),
		))
		return
	}
}

func invalidAttributeSFTPEndPointDiagnostic(path path.Path, description string, value string) diag.Diagnostic {
	return diag.NewAttributeErrorDiagnostic(
		path,
		"Invalid Attribute Value SFTP Endpoint",
		fmt.Sprintf("Attribute %s %s, got: %s", path, description, value),
	)
}

// nonEmptyObjectValidator requires a declared block to set at least one
// attribute: the API reads an empty object as an absent one and the provider
// maps it back to null
type nonEmptyObjectValidator struct{}

// Description describes the validation in plain text formatting.
func (nonEmptyObjectValidator) Description(_ context.Context) string {
	return "must set at least one attribute, omit the block to leave it unset"
}

// MarkdownDescription describes the validation in Markdown formatting.
func (v nonEmptyObjectValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

// ValidateObject performs the validation.
func (v nonEmptyObjectValidator) ValidateObject(ctx context.Context, request validator.ObjectRequest,
	response *validator.ObjectResponse,
) {
	if request.ConfigValue.IsNull() || request.ConfigValue.IsUnknown() {
		return
	}

	for _, value := range request.ConfigValue.Attributes() {
		if !value.IsNull() {
			return
		}
	}
	response.Diagnostics.Append(diag.NewAttributeErrorDiagnostic(
		request.Path,
		"Invalid Empty Block",
		fmt.Sprintf("Attribute %s %s", request.Path, v.Description(ctx)),
	))
}

// filePatternValidator accepts the file name patterns that the server saves as written
type filePatternValidator struct{}

// Description describes the validation in plain text formatting.
func (filePatternValidator) Description(_ context.Context) string {
	return "must be a valid file name pattern without slashes, commas, leading and trailing spaces"
}

// MarkdownDescription describes the validation in Markdown formatting.
func (v filePatternValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

// ValidateString performs the validation.
func (v filePatternValidator) ValidateString(ctx context.Context, request validator.StringRequest, response *validator.StringResponse) {
	if request.ConfigValue.IsNull() || request.ConfigValue.IsUnknown() {
		return
	}

	value := request.ConfigValue.ValueString()

	_, err := stdpath.Match(value, "abc")
	if err != nil || value == "" || value != strings.TrimSpace(value) || strings.ContainsAny(value, "/,") {
		response.Diagnostics.Append(diag.NewAttributeErrorDiagnostic(
			request.Path,
			"Invalid File Pattern",
			fmt.Sprintf("Attribute %s %s, got: %q", request.Path, v.Description(ctx), value),
		))
	}
}
