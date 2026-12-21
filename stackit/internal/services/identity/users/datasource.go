package users

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	identity "github.com/stackitcloud/stackit-sdk-go/services/identity/v1api"

	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/core"
	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/utils"
	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/validate"
)

var (
	_ datasource.DataSource = &usersDataSource{}
)

type UserItem struct {
	UserId      types.String `tfsdk:"user_id"`
	Email       types.String `tfsdk:"email"`
	DisplayName types.String `tfsdk:"display_name"`
}

type Model struct {
	Id             types.String `tfsdk:"id"`
	OrganizationId types.String `tfsdk:"organization_id"`
	DisplayName    types.String `tfsdk:"display_name"`
	SortAscending  types.Bool   `tfsdk:"sort_ascending"`
	Items          []UserItem   `tfsdk:"items"`
}

func NewUsersDataSource() datasource.DataSource {
	return &usersDataSource{}
}

type usersDataSource struct {
	client identity.DefaultAPI
}

func (r *usersDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	_, clients, ok := core.ParseProviderData(ctx, req.ProviderData, &resp.Diagnostics)
	if !ok {
		return
	}
	r.client = clients.IdentityV1Client
	tflog.Info(ctx, "Identity Users (plural) client configured")
}

func (r *usersDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_identity_users"
}

func (r *usersDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Lists STACKIT Identity users in an organization, optionally filtered by display name.",
		Description:         "Lists STACKIT Identity users in an organization, optionally filtered by display name.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Terraform's internal resource ID, structured as \"`organization_id`\".",
				Computed:    true,
			},
			"organization_id": schema.StringAttribute{
				Description: "STACKIT Organization ID.",
				Required:    true,
				Validators: []validator.String{
					validate.UUID(),
					validate.NoSeparator(),
				},
			},
			"display_name": schema.StringAttribute{
				Description: "Optional filter to list users by display name.",
				Optional:    true,
			},
			"sort_ascending": schema.BoolAttribute{
				Description: "If set to `true`, users are sorted in ascending lexicographical order by display name. Defaults to `false` (descending).",
				Optional:    true,
			},
			"items": schema.ListNestedAttribute{
				Description: "The list of identity users matching the provided filters.",
				Computed:    true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"user_id": schema.StringAttribute{
							Description: "The internal UUID of the user.",
							Computed:    true,
						},
						"email": schema.StringAttribute{
							Description: "Email of the user.",
							Computed:    true,
						},
						"display_name": schema.StringAttribute{
							Description: "Display name of the user.",
							Computed:    true,
						},
					},
				},
			},
		},
	}
}

func (r *usersDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model Model
	diags := req.Config.Get(ctx, &model)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx = core.InitProviderContext(ctx)
	orgId := model.OrganizationId.ValueString()

	const pageSize = 100
	var pageToken string
	var allUsers []identity.User
	for {
		listReq := r.client.ListUsers(ctx, orgId).PageSize(pageSize)

		if !model.DisplayName.IsNull() && !model.DisplayName.IsUnknown() && model.DisplayName.ValueString() != "" {
			listReq = listReq.DisplayName(model.DisplayName.ValueString())
		}

		if !model.SortAscending.IsNull() && !model.SortAscending.IsUnknown() && model.SortAscending.ValueBool() {
			listReq = listReq.OrderBy("display_name asc")
		} else {
			listReq = listReq.OrderBy("display_name desc")
		}

		if pageToken != "" {
			listReq = listReq.PageToken(pageToken)
		}

		listUsersResp, err := listReq.Execute()
		if err != nil {
			utils.LogError(
				ctx,
				&resp.Diagnostics,
				err,
				"Reading identity users",
				fmt.Sprintf("Failed to read users in organization %q.", orgId),
				map[int]string{},
			)
			resp.State.RemoveResource(ctx)

			return
		}

		ctx = core.LogResponse(ctx)

		if listUsersResp != nil {
			allUsers = append(allUsers, listUsersResp.Users...)
		}

		if listUsersResp == nil || !listUsersResp.HasNextPageToken() || listUsersResp.GetNextPageToken() == "" {
			break
		}

		pageToken = listUsersResp.GetNextPageToken()
	}

	err := mapUsersDataSourceFields(allUsers, &model)
	if err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error reading identity users", fmt.Sprintf("Error processing API response: %v", err))
		return
	}

	diags = resp.State.Set(ctx, &model)
	resp.Diagnostics.Append(diags...)
}

func mapUsersDataSourceFields(apiItems []identity.User, model *Model) error {
	if model == nil {
		return fmt.Errorf("model input is nil")
	}

	items := make([]UserItem, len(apiItems))
	for i := range apiItems {
		item := UserItem{
			UserId:      types.StringValue(apiItems[i].Id),
			Email:       types.StringValue(apiItems[i].Email),
			DisplayName: types.StringValue(apiItems[i].DisplayName),
		}

		items[i] = item
	}

	model.Id = model.OrganizationId
	model.Items = items

	return nil
}
