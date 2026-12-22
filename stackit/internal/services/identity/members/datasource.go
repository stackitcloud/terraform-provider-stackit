package members

import (
	"context"
	"fmt"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/core"
	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/utils"
	"github.com/stackitcloud/terraform-provider-stackit/stackit/internal/validate"

	identity "github.com/stackitcloud/stackit-sdk-go/services/identity/v1api"
)

var (
	_ datasource.DataSource = &memberDataSource{}
)

type MemberItem struct {
	Id   types.String `tfsdk:"id"`
	Type types.String `tfsdk:"type"`
}

type Model struct {
	Id             types.String `tfsdk:"id"`
	OrganizationId types.String `tfsdk:"organization_id"`
	GroupId        types.String `tfsdk:"group_id"`
	Members        []MemberItem `tfsdk:"members"`
}

func NewGroupMemberDataSource() datasource.DataSource {
	return &memberDataSource{}
}

type memberDataSource struct {
	client identity.DefaultAPI
}

func (r *memberDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	_, clients, ok := core.ParseProviderData(ctx, req.ProviderData, &resp.Diagnostics)
	if !ok {
		return
	}
	r.client = clients.IdentityV1Client
	tflog.Info(ctx, "Identity Group Member data source client configured")
}

func (r *memberDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_identity_group_members"
}

func (r *memberDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	descriptions := map[string]string{
		"id":              "Terraform's internal resource ID, structured as \"`organization_id`,`group_id`\".",
		"organization_id": "STACKIT Organization ID.",
		"group_id":        "The internal UUID of the group.",
		"members":         "List of members associated with the group.",
		"member_id":       "The ID of the member (user, service account, or group).",
		"member_type":     "The type of the member. Valid values are `user`, `service_account`, `group`.",
	}

	resp.Schema = schema.Schema{
		MarkdownDescription: "Gets the list of members for a STACKIT Identity group.",
		Description:         "Gets the list of members for a STACKIT Identity group.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: descriptions["id"],
				Computed:    true,
			},
			"organization_id": schema.StringAttribute{
				Description: descriptions["organization_id"],
				Required:    true,
				Validators: []validator.String{
					validate.UUID(),
					validate.NoSeparator(),
				},
			},
			"group_id": schema.StringAttribute{
				Description: descriptions["group_id"],
				Required:    true,
				Validators: []validator.String{
					validate.UUID(),
					validate.NoSeparator(),
				},
			},
			"members": schema.ListNestedAttribute{
				Description: descriptions["members"],
				Computed:    true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Description: descriptions["member_id"],
							Computed:    true,
						},
						"type": schema.StringAttribute{
							Description: descriptions["member_type"],
							Computed:    true,
						},
					},
				},
			},
		},
	}
}

func (r *memberDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model Model
	diags := req.Config.Get(ctx, &model)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx = core.InitProviderContext(ctx)
	orgId := model.OrganizationId.ValueString()
	groupId := model.GroupId.ValueString()

	const pageSize = 30
	var pageToken string
	var allMembers []identity.Member
	for {
		listReq := r.client.ListGroupMembers(ctx, orgId, groupId).PageSize(pageSize)

		if pageToken != "" {
			listReq = listReq.PageToken(pageToken)
		}

		listMembersResp, err := listReq.Execute()
		if err != nil {
			utils.LogError(
				ctx,
				&resp.Diagnostics,
				err,
				"Reading identity group members",
				fmt.Sprintf("Failed to read members for group %q in organization %q.", groupId, orgId),
				map[int]string{
					http.StatusNotFound: "Group not found or forbidden access.",
				},
			)
			resp.State.RemoveResource(ctx)

			return
		}

		ctx = core.LogResponse(ctx)

		if listMembersResp != nil {
			allMembers = append(allMembers, listMembersResp.Members...)
		}

		if listMembersResp == nil || !listMembersResp.HasNextPageToken() || listMembersResp.GetNextPageToken() == "" {
			break
		}

		pageToken = listMembersResp.GetNextPageToken()
	}

	err := mapMembersDataSourceFields(allMembers, &model)
	if err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error reading identity group members", fmt.Sprintf("Error processing API response: %v", err))
		return
	}

	diags = resp.State.Set(ctx, &model)
	resp.Diagnostics.Append(diags...)
}

func mapMembersDataSourceFields(apiItems []identity.Member, model *Model) error {
	if model == nil {
		return fmt.Errorf("model input is nil")
	}

	members := make([]MemberItem, len(apiItems))
	for i := range apiItems {
		members[i] = MemberItem{
			Id:   types.StringPointerValue(apiItems[i].Id),
			Type: types.StringPointerValue((*string)(apiItems[i].Type)),
		}
	}

	orgId := model.OrganizationId.ValueString()
	groupId := model.GroupId.ValueString()

	model.Id = types.StringValue(fmt.Sprintf("%s%s%s", orgId, core.Separator, groupId))
	model.Members = members

	return nil
}
