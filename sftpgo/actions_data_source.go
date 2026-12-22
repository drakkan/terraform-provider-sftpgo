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

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/drakkan/terraform-provider-sftpgo/sftpgo/client"
)

// Ensure the implementation satisfies the expected interfaces.
var (
	_ datasource.DataSource              = &actionsDataSource{}
	_ datasource.DataSourceWithConfigure = &actionsDataSource{}
)

// NewActionsDataSource is a helper function to simplify the provider implementation.
func NewActionsDataSource() datasource.DataSource {
	return &actionsDataSource{}
}

// actionsDataSource is the data source implementation.
type actionsDataSource struct {
	client *client.Client
}

// Metadata returns the data source type name.
func (d *actionsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_actions"
}

// Schema defines the schema for the data source.
func (d *actionsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetches the list of event actions.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "Placeholder identifier: the data source returns a list and has no identifier of its own.",
			},
			"actions": schema.ListNestedAttribute{
				Computed:    true,
				Description: "List of event actions.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Computed:    true,
							Description: "Matches the `name` attribute.",
						},
						"name": schema.StringAttribute{
							Computed:    true,
							Description: "Unique name.",
						},
						"description": schema.StringAttribute{
							Computed:    true,
							Description: "Optional description.",
						},
						"type": schema.Int64Attribute{
							Computed:    true,
							Description: "Action type. 1 = HTTP, 2 = Command, 3 = Email, 4 = Backup, 5 = User quota reset, 6 = Folder quota reset, 7 = Transfer quota reset, 8 = Data retention check, 9 = Filesystem, 11 = Password expiration check, 12 = User expiration check, 13 = Identity Provider account check, 14 = User inactivity check, 15 = Rotate log file, 16 = IMAP, 17 = ICAP, 18 = Share expiration check, 19 = Event report, 20 = Quota usage check.",
						},
						"options": schema.SingleNestedAttribute{
							Computed:    true,
							Description: "Configuration options specific for the action type.",
							Attributes: map[string]schema.Attribute{
								"http_config": schema.SingleNestedAttribute{
									Computed:    true,
									Description: "HTTP action configurations.",
									Attributes: map[string]schema.Attribute{
										"endpoint": schema.StringAttribute{
											Computed:    true,
											Description: "HTTP endpoint to invoke.",
										},
										"username": schema.StringAttribute{
											Computed:    true,
											Description: "Username for HTTP basic authentication.",
										},
										"password": schema.StringAttribute{
											Computed:    true,
											Description: computedSecretDescription,
										},
										"password_wo": schema.StringAttribute{
											Computed:    true,
											Description: "Write-only attribute placeholder. Always null in data source reads.",
										},
										"password_wo_version": schema.StringAttribute{
											Computed:    true,
											Description: "Write-only trigger attribute placeholder. Always null in data source reads.",
										},
										"headers": schema.ListNestedAttribute{
											Computed:    true,
											Description: `Headers to add to the HTTP request.`,
											NestedObject: schema.NestedAttributeObject{
												Attributes: map[string]schema.Attribute{
													"key": schema.StringAttribute{
														Computed:    true,
														Description: "Header name.",
													},
													"value": schema.StringAttribute{
														Computed:    true,
														Description: "Header value.",
													},
												},
											},
										},
										"timeout": schema.Int64Attribute{
											Computed:    true,
											Description: "Time limit for the request in seconds. Ignored for multipart requests with files as attachments.",
										},
										"skip_tls_verify": schema.BoolAttribute{
											Computed:    true,
											Description: "If enabled any certificate presented by the server and any host name in that certificate are accepted. In this mode, TLS is susceptible to machine-in-the-middle attacks.",
										},
										"method": schema.StringAttribute{
											Computed:    true,
											Description: "HTTP method: GET, POST, PUT, DELETE.",
										},
										"query_parameters": schema.ListNestedAttribute{
											Computed:    true,
											Description: `Query parameters to add to the HTTP request.`,
											NestedObject: schema.NestedAttributeObject{
												Attributes: map[string]schema.Attribute{
													"key": schema.StringAttribute{
														Computed:    true,
														Description: "Query parameter name.",
													},
													"value": schema.StringAttribute{
														Computed:    true,
														Description: "Query parameter value.",
													},
												},
											},
										},
										"body": schema.StringAttribute{
											Computed:    true,
											Description: "Request body for POST/PUT.",
										},
										"parts": schema.ListNestedAttribute{
											Computed:    true,
											Description: `Multipart requests allow to combine one or more sets of data into a single body. For each part, you can set a file path or a body as text. Placeholders are supported in file path, body, header values.`,
											NestedObject: schema.NestedAttributeObject{
												Attributes: map[string]schema.Attribute{
													"name": schema.StringAttribute{
														Computed:    true,
														Description: "Name of the multipart form field.",
													},
													"headers": schema.ListNestedAttribute{
														Computed:    true,
														Description: "Additional headers for this part.",
														NestedObject: schema.NestedAttributeObject{
															Attributes: map[string]schema.Attribute{
																"key": schema.StringAttribute{
																	Computed:    true,
																	Description: "Header name.",
																},
																"value": schema.StringAttribute{
																	Computed:    true,
																	Description: "Header value.",
																},
															},
														},
													},
													"filepath": schema.StringAttribute{
														Computed:    true,
														Description: `Path to the file to be sent as an attachment.`,
													},
													"body": schema.StringAttribute{
														Computed:    true,
														Description: "Body content as text for this multipart part.",
													},
												},
											},
										},
									},
								},
								"cmd_config": schema.SingleNestedAttribute{
									Computed:    true,
									Description: "External command action configurations.",
									Attributes: map[string]schema.Attribute{
										"cmd": schema.StringAttribute{
											Computed:    true,
											Description: "Absolute path to the command to execute.",
										},
										"args": schema.ListAttribute{
											ElementType: types.StringType,
											Computed:    true,
											Description: "Command line arguments.",
										},
										"timeout": schema.Int64Attribute{
											Computed:    true,
											Description: "Time limit for the command in seconds.",
										},
										"env_vars": schema.ListNestedAttribute{
											Computed:    true,
											Description: "Environment variables to set for the external command.",
											NestedObject: schema.NestedAttributeObject{
												Attributes: map[string]schema.Attribute{
													"key": schema.StringAttribute{
														Computed:    true,
														Description: "Environment variable name.",
													},
													"value": schema.StringAttribute{
														Computed:    true,
														Description: "Environment variable value.",
													},
												},
											},
										},
									},
								},
								"email_config": schema.SingleNestedAttribute{
									Computed:    true,
									Description: "Email action configurations.",
									Attributes: map[string]schema.Attribute{
										"recipients": schema.ListAttribute{
											ElementType: types.StringType,
											Computed:    true,
											Description: "List of recipient email addresses.",
										},
										"bcc": schema.ListAttribute{
											ElementType: types.StringType,
											Computed:    true,
											Description: "List of BCC email addresses.",
										},
										"subject": schema.StringAttribute{
											Computed:    true,
											Description: "Subject of the email.",
										},
										"body": schema.StringAttribute{
											Computed:    true,
											Description: "Body of the email.",
										},
										"content_type": schema.Int64Attribute{
											Computed:    true,
											Description: "1 means text/html 0 or omitted means text/plain.",
										},
										"attachments": schema.ListAttribute{
											ElementType: types.StringType,
											Computed:    true,
											Description: "Paths to attach. The total size is limited to 10 MB.",
										},
										"attach_event_report": schema.BoolAttribute{
											Computed:    true,
											Description: "If enabled, the event report generated by a previous event report action is attached as a compressed CSV file. " + enterpriseFeatureNote + ".",
										},
									},
								},
								"retention_config": schema.SingleNestedAttribute{
									Computed:    true,
									Description: "Data retention action configurations.",
									Attributes: map[string]schema.Attribute{
										"source_folder": schema.StringAttribute{
											Computed:    true,
											Description: "Virtual folder name. When set, the retention check runs once as a system task on this folder. " + enterpriseFeatureNote + ".",
										},
										"folders": schema.ListNestedAttribute{
											Computed:    true,
											Description: "Folders to apply data retention rules to.",
											NestedObject: schema.NestedAttributeObject{
												Attributes: map[string]schema.Attribute{
													"path": schema.StringAttribute{
														Computed:    true,
														Description: "Path for which to apply the retention rules.",
													},
													"retention": schema.Int64Attribute{
														Computed:    true,
														Description: "Retention as hours. 0 as retention means excluding the specified path.",
													},
													"file_patterns": schema.ListAttribute{
														ElementType: types.StringType,
														Computed:    true,
														Description: "If set, the retention applies to the files whose name matches at least one of these shell like patterns, and the other files are kept. It requires a `retention` greater than 0. Omit it to apply the retention to all the files. Patterns are matched as written, letter case included; on local storage on Windows the case of ASCII letters is ignored. Use `?` to match a comma. " + enterpriseFeatureNote + ".",
													},
													"delete_empty_dirs": schema.BoolAttribute{
														Computed:    true,
														Description: "If enabled, empty directories will be deleted.",
													},
												},
											},
										},
										"archive_folder": schema.StringAttribute{
											Computed:    true,
											Description: `Virtual folder name. If set, files will be moved there instead of being deleted. ` + enterpriseFeatureNote + ".",
										},
										"archive_path": schema.StringAttribute{
											Computed:    true,
											Description: `The base path where archived files will be stored. Placeholders are supported. ` + enterpriseFeatureNote + ".",
										},
										"split_reports": schema.BoolAttribute{
											Computed:    true,
											Description: "Generate individual retention reports per user, allowing one notification per user. " + enterpriseFeatureNote + ".",
										},
										"dry_run": schema.BoolAttribute{
											Computed:    true,
											Description: "Produce the retention report without deleting files or creating archive copies. " + enterpriseFeatureNote + ".",
										},
									},
								},
								"fs_config": schema.SingleNestedAttribute{
									Computed:    true,
									Description: "Filesystem action configurations.",
									Attributes: map[string]schema.Attribute{
										"type": schema.Int64Attribute{
											Computed:    true,
											Description: `1 = Rename, 2 = Delete, 3 = Mkdir, 4 = Exist, 5 = Compress, 6 = Copy, 7 = PGP (` + enterpriseFeatureNote + `), ` + `8 Metadata Check (` + enterpriseFeatureNote + `).`,
										},
										"renames": schema.ListNestedAttribute{
											Computed:    true,
											Description: "Paths to rename. The key is the source path, the value is the target.",
											NestedObject: schema.NestedAttributeObject{
												Attributes: map[string]schema.Attribute{
													"key": schema.StringAttribute{
														Computed:    true,
														Description: "Source path.",
													},
													"value": schema.StringAttribute{
														Computed:    true,
														Description: "Target path.",
													},
													"update_modtime": schema.BoolAttribute{
														Computed:    true,
														Description: "Update modification time. This setting is not recursive and only applies to storage providers that support changing modification times.",
													},
												},
											},
										},
										"mkdirs": schema.ListAttribute{
											ElementType: types.StringType,
											Computed:    true,
											Description: "Directories paths to create.",
										},
										"deletes": schema.ListAttribute{
											ElementType: types.StringType,
											Computed:    true,
											Description: "Paths to delete.",
										},
										"exist": schema.ListAttribute{
											ElementType: types.StringType,
											Computed:    true,
											Description: "Paths to check for existence.",
										},
										"copy": schema.ListNestedAttribute{
											Computed:    true,
											Description: "Paths to copy. The key is the source path, the value is the target.",
											NestedObject: schema.NestedAttributeObject{
												Attributes: map[string]schema.Attribute{
													"key": schema.StringAttribute{
														Computed:    true,
														Description: "Source path.",
													},
													"value": schema.StringAttribute{
														Computed:    true,
														Description: "Target path.",
													},
													"on_source_copied": schema.Int64Attribute{
														Computed:    true,
														Description: "Source disposition after successful copy. 0 = none (default), 1 = delete source, 2 = move source to on_source_copied_move_path. " + enterpriseFeatureNote + ".",
													},
													"on_source_copied_move_path": schema.StringAttribute{
														Computed:    true,
														Description: "Destination directory for moved sources. Required when on_source_copied is 2. " + enterpriseFeatureNote + ".",
													},
													"max_retries": schema.Int64Attribute{
														Computed:    true,
														Description: "Number of retry attempts per file. 0 means no retry. " + enterpriseFeatureNote + ".",
													},
												},
											},
										},
										"continue_on_error": schema.BoolAttribute{
											Computed:    true,
											Description: "Continue processing remaining files after a failure instead of stopping at the first error. Currently supported for copy actions only. " + enterpriseFeatureNote + ".",
										},
										"compress": schema.SingleNestedAttribute{
											Computed:    true,
											Description: "Configuration for paths to compress as zip.",
											Attributes: map[string]schema.Attribute{
												"name": schema.StringAttribute{
													Computed:    true,
													Description: `Full path to the zip file.`,
												},
												"paths": schema.ListAttribute{
													ElementType: types.StringType,
													Computed:    true,
													Description: "Paths to include in the compressed archive.",
												},
											},
										},
										"decompress": schema.SingleNestedAttribute{
											Computed:    true,
											Description: "Configuration for archive to extract. " + enterpriseFeatureNote,
											Attributes: map[string]schema.Attribute{
												"name": schema.StringAttribute{
													Computed:    true,
													Description: `Full path to the zip file.`,
												},
												"extract_dir": schema.StringAttribute{
													Computed:    true,
													Description: `Directory to extract the archive into.`,
												},
											},
										},
										"pgp": schema.SingleNestedAttribute{
											Computed:    true,
											Description: "Configuration for PGP actions. " + enterpriseFeatureNote + ".",
											Attributes: map[string]schema.Attribute{
												"mode": schema.Int64Attribute{
													Computed:    true,
													Description: `1 = Encrypt, 2 = Decrypt.`,
												},
												"profile": schema.Int64Attribute{
													Computed:    true,
													Description: `0 = Default, 1 = RFC 4880, 2 = RFC 9580. Don't set to use the default.`,
												},
												"paths": schema.ListNestedAttribute{
													Computed:    true,
													Description: "Paths to encrypt or decrypt. Each entry has its own source disposition.",
													NestedObject: schema.NestedAttributeObject{
														Attributes: map[string]schema.Attribute{
															"key": schema.StringAttribute{
																Computed:    true,
																Description: "Source path. May contain a glob pattern in the last path component (e.g. /inbox/*.csv); in that case the target must end with /.",
															},
															"value": schema.StringAttribute{
																Computed:    true,
																Description: "Target path. When ending with / it is treated as a destination directory and the output filename is derived from the source.",
															},
															"on_source_processed": schema.Int64Attribute{
																Computed:    true,
																Description: "Source disposition after a successful encrypt/decrypt. 0 = none (default), 1 = delete source, 2 = move source to on_source_processed_move_path.",
															},
															"on_source_processed_move_path": schema.StringAttribute{
																Computed:    true,
																Description: "Destination directory for moved sources. Required when on_source_processed is 2.",
															},
														},
													},
												},
												"password": schema.StringAttribute{
													Computed:    true,
													Description: computedSecretDescription,
												},
												"password_wo": schema.StringAttribute{
													Computed:    true,
													Description: "Write-only attribute placeholder. Always null in data source reads.",
												},
												"password_wo_version": schema.StringAttribute{
													Computed:    true,
													Description: "Write-only trigger attribute placeholder. Always null in data source reads.",
												},
												"private_key": schema.StringAttribute{
													Computed:    true,
													Description: computedSecretDescription,
												},
												"private_key_wo": schema.StringAttribute{
													Computed:    true,
													Description: "Write-only attribute placeholder. Always null in data source reads.",
												},
												"private_key_wo_version": schema.StringAttribute{
													Computed:    true,
													Description: "Write-only trigger attribute placeholder. Always null in data source reads.",
												},
												"passphrase": schema.StringAttribute{
													Computed:    true,
													Description: computedSecretDescription,
												},
												"passphrase_wo": schema.StringAttribute{
													Computed:    true,
													Description: "Write-only attribute placeholder. Always null in data source reads.",
												},
												"passphrase_wo_version": schema.StringAttribute{
													Computed:    true,
													Description: "Write-only trigger attribute placeholder. Always null in data source reads.",
												},
												"public_key": schema.StringAttribute{
													Computed:    true,
													Description: "PGP public key in ASCII-armored format.",
												},
											},
										},
										"metadata_check": schema.SingleNestedAttribute{
											Computed:    true,
											Description: "Configuration for Metadata Check actions. " + enterpriseFeatureNote + ".",
											Attributes: map[string]schema.Attribute{
												"path": schema.StringAttribute{
													Computed:    true,
													Description: "Virtual path to check.",
												},
												"metadata": schema.SingleNestedAttribute{
													Computed:    true,
													Description: "Metadata key/value pair to verify.",
													Attributes: map[string]schema.Attribute{
														"key": schema.StringAttribute{
															Computed:    true,
															Description: "Metadata key name.",
														},
														"value": schema.StringAttribute{
															Computed:    true,
															Description: "Expected metadata value. If empty, the key is expected to be absent.",
														},
													},
												},
												"timeout": schema.Int64Attribute{
													Computed:    true,
													Description: "Timeout in seconds for periodic retry.",
												},
											},
										},
										"folder": schema.StringAttribute{
											Computed:    true,
											Description: enterpriseFeatureNote + ".",
										},
										"target_folder": schema.StringAttribute{
											Computed:    true,
											Description: enterpriseFeatureNote + ".",
										},
									},
								},
								"pwd_expiration_config": schema.SingleNestedAttribute{
									Computed:    true,
									Description: "Password expiration action configurations.",
									Attributes: map[string]schema.Attribute{
										"threshold": schema.Int64Attribute{
											Computed:    true,
											Description: `An email notification will be generated for users whose password expires in a number of days less than or equal to this threshold.`,
										},
									},
								},
								"user_inactivity_config": schema.SingleNestedAttribute{
									Computed:    true,
									Description: "User inactivity check configurations.",
									Attributes: map[string]schema.Attribute{
										"disable_threshold": schema.Int64Attribute{
											Computed:    true,
											Description: `Inactivity in days, since the last login before disabling the account.`,
										},
										"delete_threshold": schema.Int64Attribute{
											Computed:    true,
											Description: `Inactivity in days, since the last login before deleting the account. With a disable threshold, it counts from the deactivation.`,
										},
										"advance_notice": schema.Int64Attribute{
											Computed:    true,
											Description: "Users reaching the next threshold within this number of days are reported to the subsequent actions. Must be lower than the thresholds. " + enterpriseFeatureNote + ".",
										},
										"split_events": schema.BoolAttribute{
											Computed:    true,
											Description: "Generates an event for each user disabled or deleted and, with an advance notice, for each user within it who can log in, enabled and not expired, so that subsequent actions, such as Email, notify each user separately. " + enterpriseFeatureNote + ".",
										},
									},
								},
								"idp_config": schema.SingleNestedAttribute{
									Computed:    true,
									Description: "Identity Provider account check action configurations.",
									Attributes: map[string]schema.Attribute{
										"mode": schema.Int64Attribute{
											Computed:    true,
											Description: `0 means create or update the account, 1 means create the account if it doesn't exist.`,
										},
										"template_user": schema.StringAttribute{
											Computed:    true,
											Description: `SFTPGo user template in JSON format.`,
										},
										"template_admin": schema.StringAttribute{
											Computed:    true,
											Description: `SFTPGo admin template in JSON format.`,
										},
									},
								},
								"imap_config": schema.SingleNestedAttribute{
									Computed:    true,
									Description: "Enables automatic retrieval of email attachments from IMAP mailboxes. " + enterpriseFeatureNote,
									Attributes: map[string]schema.Attribute{
										"endpoint": schema.StringAttribute{
											Computed:    true,
											Description: "IMAP endpoint in the format `schema://host:port`. Supported schemas: `imap`, `imaps`.",
										},
										"username": schema.StringAttribute{
											Computed:    true,
											Description: "IMAP username.",
										},
										"password": schema.StringAttribute{
											Computed:    true,
											Sensitive:   true,
											Description: computedSecretDescription,
										},
										"password_wo": schema.StringAttribute{
											Computed:    true,
											Description: "Write-only attribute placeholder. Always null in data source reads.",
										},
										"password_wo_version": schema.StringAttribute{
											Computed:    true,
											Description: "Write-only trigger attribute placeholder. Always null in data source reads.",
										},
										"auth_type": schema.Int64Attribute{
											Computed: true,
											MarkdownDescription: "Authentication type.\n\n" +
												"Supported values:\n" +
												"* `0`: Login\n" +
												"* `1`: Plain",
										},
										"oauth2": schema.SingleNestedAttribute{
											Computed: true,
											Attributes: map[string]schema.Attribute{
												"provider": schema.Int64Attribute{
													Computed: true,
													MarkdownDescription: "OAuth2 Provider.\n\n" +
														"Supported values:\n" +
														"* `0`: Google\n" +
														"* `1`: Microsoft",
												},
												"grant_type": schema.Int64Attribute{
													Computed: true,
													MarkdownDescription: "OAuth2 Grant type.\n\n" +
														"Supported values:\n" +
														"* `0`: Authorization code. Access tokens are obtained using the configured refresh token\n" +
														"* `1`: Client credentials. Access tokens are obtained using the application credentials, supported with the Microsoft provider, a tenant identifier is required",
												},
												"tenant": schema.StringAttribute{
													Computed:    true,
													Description: "OAuth2 Tenant.",
												},
												"client_id": schema.StringAttribute{
													Computed:    true,
													Description: "OAuth2 Client ID.",
												},
												"client_secret": schema.StringAttribute{
													Computed:    true,
													Sensitive:   true,
													Description: computedSecretDescription,
												},
												"client_secret_wo": schema.StringAttribute{
													Computed:    true,
													Description: "Write-only attribute placeholder. Always null in data source reads.",
												},
												"client_secret_wo_version": schema.StringAttribute{
													Computed:    true,
													Description: "Write-only trigger attribute placeholder. Always null in data source reads.",
												},
												"refresh_token": schema.StringAttribute{
													Computed:    true,
													Sensitive:   true,
													Description: computedSecretDescription,
												},
												"refresh_token_wo": schema.StringAttribute{
													Computed:    true,
													Description: "Write-only attribute placeholder. Always null in data source reads.",
												},
												"refresh_token_wo_version": schema.StringAttribute{
													Computed:    true,
													Description: "Write-only trigger attribute placeholder. Always null in data source reads.",
												},
											},
										},
										"mailbox": schema.StringAttribute{
											Computed:    true,
											Description: "Mailbox to check, e.g. `INBOX`.",
										},
										"path": schema.StringAttribute{
											Computed:    true,
											Description: "Directory path where downloaded attachments will be stored.",
										},
										"post_process_action": schema.Int64Attribute{
											Computed: true,
											MarkdownDescription: "Action to perform on the email after processing.\n\n" +
												"Supported values:\n" +
												"* `0`: Mark messages as read\n" +
												"* `1`: Delete messages",
										},
										"target_folder": schema.StringAttribute{
											Computed: true,
											MarkdownDescription: "If specified, attachments are stored directly in this target virtual folder. " +
												"If not specified, attachments are downloaded to the user account associated with the action.\n\n" +
												"**Note:** IMAP actions are executed for a single user only, so a target folder or an appropriate filter in the related rule is recommended.",
										},
									},
								},
								"icap_config": schema.SingleNestedAttribute{
									Computed:    true,
									Description: "Enables integration with ICAP servers to perform antivirus scanning and DLP checks. " + enterpriseFeatureNote,
									Attributes: map[string]schema.Attribute{
										"endpoint": schema.StringAttribute{
											Computed: true,
											Description: "ICAP endpoint in the format `schema://host:port`. Supported schemas: `icap`, `icaps`. " +
												"If the port is omitted, port `1344` is used.",
										},
										"timeout": schema.Int64Attribute{
											Computed:    true,
											Description: "Timeout in seconds for ICAP requests.",
										},
										"skip_tls_verify": schema.BoolAttribute{
											Computed: true,
											MarkdownDescription: "If enabled, any certificate presented by the server and any host name in that certificate are accepted. " +
												"**Warning:** In this mode, TLS is susceptible to machine-in-the-middle attacks.",
										},
										"paths": schema.ListAttribute{
											ElementType: types.StringType,
											Computed:    true,
											Description: "List of virtual paths to scan. Placeholders are supported, e.g. `{{.VirtualPath}}`.",
										},
										"method": schema.StringAttribute{
											Computed:    true,
											Description: "ICAP method.",
										},
										"headers": schema.ListNestedAttribute{
											Computed:    true,
											Description: "Headers to add to the ICAP request.",
											NestedObject: schema.NestedAttributeObject{
												Attributes: map[string]schema.Attribute{
													"key": schema.StringAttribute{
														Computed:    true,
														Description: "Header name.",
													},
													"value": schema.StringAttribute{
														Computed:    true,
														Description: "Header value.",
													},
												},
											},
										},
										"block_action": schema.Int64Attribute{
											Computed: true,
											MarkdownDescription: "Action executed when the ICAP server detects an infected file.\n\n" +
												"Supported values:\n" +
												"* `1`: Ignore (allow file)\n" +
												"* `2`: Delete (reject file)\n" +
												"* `3`: Quarantine",
										},
										"adapt_action": schema.Int64Attribute{
											Computed: true,
											MarkdownDescription: "Action executed when the ICAP server returns a modified file.\n\n" +
												"Supported values:\n" +
												"* `1`: Ignore (keep original)\n" +
												"* `2`: Delete (reject)\n" +
												"* `3`: Quarantine\n" +
												"* `4`: Overwrite (use modified file)",
										},
										"failure_policy": schema.Int64Attribute{
											Computed: true,
											MarkdownDescription: "Action executed when the ICAP scan fails (e.g. server unreachable).\n\n" +
												"Supported values:\n" +
												"* `1`: Ignore (allow file)\n" +
												"* `2`: Delete (reject file)\n" +
												"* `3`: Quarantine",
										},
										"quarantine_folder": schema.StringAttribute{
											Computed:    true,
											Description: "The name of the virtual folder where quarantined files will be stored.",
										},
										"quarantine_path": schema.StringAttribute{
											Computed:    true,
											Description: "The virtual path where quarantined files will be stored. Placeholders are supported.",
										},
									},
								},
								"share_expiration_config": schema.SingleNestedAttribute{
									Computed:    true,
									Description: "Automated lifecycle management for shares based on inactivity, expiration, or max tokens. " + enterpriseFeatureNote,
									Attributes: map[string]schema.Attribute{
										"advance_notice": schema.Int64Attribute{
											Computed:    true,
											Description: "Number of days before the share expiration (real or calculated) to trigger the expiration event. Set to 0 to disable.",
										},
										"grace_period": schema.Int64Attribute{
											Computed:    true,
											Description: "Number of days a share is kept in the database after it has expired. Set to 0 to disable share deletion.",
										},
										"inactivity_threshold": schema.Int64Attribute{
											Computed:    true,
											Description: "Validity period (in days) for shares without an explicit expiration date. Checks last use or creation time. Set to 0 to disable.",
										},
										"split_events": schema.BoolAttribute{
											Computed: true,
											Description: "If true, events are split. " +
												"For example, email actions will send a separate notification for each share instead of a cumulative report.",
										},
									},
								},
								"event_report_config": schema.SingleNestedAttribute{
									Computed:    true,
									Description: "Event report action configurations. " + enterpriseFeatureNote + ".",
									Attributes: map[string]schema.Attribute{
										"time_window": schema.Int64Attribute{
											Computed:    true,
											Description: "Time window in minutes. The query range is [now - time_window, now].",
										},
										"fs_actions": schema.ListAttribute{
											ElementType: types.StringType,
											Computed:    true,
											Description: "Filter events by filesystem action. If empty, all actions are included.",
										},
										"statuses": schema.ListAttribute{
											ElementType: types.Int64Type,
											Computed:    true,
											Description: "Filter events by status: 1=OK, 2=error, 3=quota exceeded. If empty, all statuses are included.",
										},
										"split_reports": schema.BoolAttribute{
											Computed:    true,
											Description: "If enabled, separate events are generated for each user, allowing subsequent actions to be executed individually per user.",
										},
									},
								},
								"user_expiration_config": schema.SingleNestedAttribute{
									Computed:    true,
									Description: "User expiration check configuration. " + enterpriseFeatureNote + ".",
									Attributes: map[string]schema.Attribute{
										"advance_notice": schema.Int64Attribute{
											Computed:    true,
											Description: "Users whose account expires within this number of days are reported to the subsequent actions.",
										},
										"split_events": schema.BoolAttribute{
											Computed:    true,
											Description: "Generates an event for each reported user, so that subsequent actions, such as Email, notify each user separately.",
										},
									},
								},
								"quota_usage_config": schema.SingleNestedAttribute{
									Computed:    true,
									Description: "Quota usage check configuration. " + enterpriseFeatureNote + ".",
									Attributes: map[string]schema.Attribute{
										"threshold": schema.Int64Attribute{
											Computed:    true,
											Description: "Users whose used disk space or number of files reaches this percentage of their quota are reported to the subsequent actions.",
										},
										"split_events": schema.BoolAttribute{
											Computed:    true,
											Description: "Generates an event for each reported user, so that subsequent actions, such as Email, notify each user separately.",
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}
}

// Configure adds the provider configured client to the data source.
func (d *actionsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, _ *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	d.client = req.ProviderData.(*client.Client)
}

// Read refreshes the Terraform state with the latest data.
func (d *actionsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var state actionsDataSourceModel

	actions, err := d.client.GetActions()
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to Read SFTPGo Actions",
			err.Error(),
		)
		return
	}

	// Map response body to model
	for _, action := range actions {
		var actionState eventActionResourceModel
		diags := actionState.fromSFTPGo(ctx, &action)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}

		state.Actions = append(state.Actions, actionState)
	}

	state.ID = types.StringValue(placeholderID)

	// Set state
	diags := resp.State.Set(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
}

// actionsDataSourceModel maps the data source schema data.
type actionsDataSourceModel struct {
	ID      types.String               `tfsdk:"id"`
	Actions []eventActionResourceModel `tfsdk:"actions"`
}
