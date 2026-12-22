package user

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
	_ datasource.DataSource = &userDataSource{}
)

// Model maps the Terraform state to the datasource schema.
type Model struct {
	Id             types.String `tfsdk:"id"`
	OrganizationId types.String `tfsdk:"organization_id"`
	UserId         types.String `tfsdk:"user_id"`
	Email          types.String `tfsdk:"email"`
	DisplayName    types.String `tfsdk:"display_name"`
	Origin         types.String `tfsdk:"origin"`
	CreatedAt      types.String `tfsdk:"created_at"`
}

func NewUserDataSource() datasource.DataSource {
	return &userDataSource{}
}

type userDataSource struct {
	client identity.DefaultAPI
}

func (r *userDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	_, clients, ok := core.ParseProviderData(ctx, req.ProviderData, &resp.Diagnostics)
	if !ok {
		return
	}
	r.client = clients.IdentityV1Client
	tflog.Info(ctx, "Identity User client configured")
}

func (r *userDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_identity_user"
}

func (r *userDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	descriptions := map[string]string{
		"id":              "Terraform's internal resource ID, structured as \"`organization_id`,`user_id`\".",
		"organization_id": "STACKIT Organization ID to which the user belongs.",
		"user_id":         "The internal UUID of the user to look up.",
		"email":           "Email address of the user.",
		"display_name":    "Display name of the user.",
		"origin":          "The system of origin for the resource.",
		"created_at":      "Timestamp of the creation date.",
	}

	resp.Schema = schema.Schema{
		MarkdownDescription: "Gets details about a STACKIT Identity user in an organization.",
		Description:         "Gets details about a STACKIT Identity user in an organization.",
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
			"user_id": schema.StringAttribute{
				Description: descriptions["user_id"],
				Required:    true,
				Validators: []validator.String{
					validate.UUID(),
					validate.NoSeparator(),
				},
			},
			"email": schema.StringAttribute{
				Description: descriptions["email"],
				Computed:    true,
			},
			"display_name": schema.StringAttribute{
				Description: descriptions["display_name"],
				Computed:    true,
			},
			"origin": schema.StringAttribute{
				Description: descriptions["origin"],
				Computed:    true,
			},
			"created_at": schema.StringAttribute{
				Description: descriptions["created_at"],
				Computed:    true,
			},
		},
	}
}

func (r *userDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model Model
	diags := req.Config.Get(ctx, &model)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx = core.InitProviderContext(ctx)

	orgId := model.OrganizationId.ValueString()
	userId := model.UserId.ValueString()

	userResp, err := r.client.GetUser(ctx, orgId, userId).Execute()
	if err != nil {
		utils.LogError(
			ctx,
			&resp.Diagnostics,
			err,
			"Reading identity user",
			fmt.Sprintf("Failed to read user %q in organization %q.", userId, orgId),
			map[int]string{
				http.StatusNotFound: "User not found or forbidden access.",
			},
		)
		resp.State.RemoveResource(ctx)
		return
	}

	ctx = core.LogResponse(ctx)

	if err = mapUserDataSourceFields(userResp, &model); err != nil {
		core.LogAndAddError(ctx, &resp.Diagnostics, "Error reading identity user", fmt.Sprintf("Error processing API response: %v", err))
		return
	}

	diags = resp.State.Set(ctx, &model)
	resp.Diagnostics.Append(diags...)
}

func mapUserDataSourceFields(resp *identity.User, model *Model) error {
	if resp == nil {
		return fmt.Errorf("response input is nil")
	}
	if model == nil {
		return fmt.Errorf("model input is nil")
	}

	orgId := model.OrganizationId.ValueString()
	userId := model.UserId.ValueString()

	model.Id = types.StringValue(fmt.Sprintf("%s%s%s", orgId, core.Separator, userId))
	model.Email = types.StringValue(resp.Email)
	model.DisplayName = types.StringValue(resp.DisplayName)
	model.Origin = types.StringValue(string(resp.Origin))
	model.CreatedAt = types.StringValue(resp.CreatedAt)

	return nil
}
